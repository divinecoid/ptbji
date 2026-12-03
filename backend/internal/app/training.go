package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"ptbji/internal/gate"
	"ptbji/internal/vision"
)

// actor fills the "who" columns: there are no user accounts yet.
const actor = "admin"

// summary counts accepted images per SKU; pending and rejected ones are never
// used for training.
const summarySQL = `
	SELECT s.code, s.name,
	  count(i.id) FILTER (WHERE cs.purpose = 'train' AND i.status = 'accepted') AS train,
	  count(i.id) FILTER (WHERE cs.purpose = 'test'  AND i.status = 'accepted') AS test,
	  count(DISTINCT cs.id) FILTER (WHERE cs.purpose = 'train' AND i.status = 'accepted') AS train_sessions,
	  count(i.id) FILTER (WHERE i.status = 'pending') AS pending,
	  coalesce(m.sku_codes ? s.code, false) AS in_model
	FROM skus s
	LEFT JOIN capture_sessions cs ON cs.sku_id = s.id
	LEFT JOIN training_images i ON i.session_id = cs.id
	LEFT JOIN model_versions m ON m.status = 'active'
	WHERE s.active
	GROUP BY s.id, m.sku_codes ORDER BY s.code`

func (a *App) trainingSummary(c *fiber.Ctx) error {
	out, err := a.rows(c.Context(), summarySQL)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (a *App) createSession(c *fiber.Ctx) error {
	var in struct {
		Purpose string `json:"purpose"`
	}
	if err := parse(c, &in); err != nil {
		return err
	}
	if in.Purpose != "train" && in.Purpose != "test" {
		return fiber.NewError(400, "tujuan harus train atau test")
	}
	var id int64
	err := a.db.QueryRow(c.Context(), `INSERT INTO capture_sessions (sku_id, purpose, created_by)
		SELECT id, $2, $3 FROM skus WHERE code = $1 AND active RETURNING id`,
		c.Params("code"), in.Purpose, actor).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.NewError(404, "SKU tidak ditemukan")
	}
	if err != nil {
		return err
	}
	return a.sendSession(c.Status(201), id)
}

func (a *App) sendSession(c *fiber.Ctx, id int64) error {
	found, err := a.rows(c.Context(), `SELECT cs.id, s.code AS sku, s.name, cs.purpose, cs.created_by, cs.created_at
		FROM capture_sessions cs JOIN skus s ON s.id = cs.sku_id WHERE cs.id = $1`, id)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return fiber.NewError(404, "sesi tidak ditemukan")
	}
	images, err := a.rows(c.Context(), `SELECT id, image_path, suspect_sku, status
		FROM training_images WHERE session_id = $1 ORDER BY id`, id)
	if err != nil {
		return err
	}
	found[0]["images"] = images
	return c.JSON(found[0])
}

func (a *App) getSession(c *fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	return a.sendSession(c, id)
}

func (a *App) capture(c *fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var sku string
	err = a.db.QueryRow(c.Context(), `SELECT s.code FROM capture_sessions cs JOIN skus s ON s.id = cs.sku_id WHERE cs.id = $1`, id).Scan(&sku)
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.NewError(404, "sesi tidak ditemukan")
	}
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var resp vision.CaptureResponse
	if err := a.vision.Do(ctx, "POST", "/capture", vision.CaptureRequest{SessionID: id, SKU: sku}, &resp); err != nil {
		return visionError(err)
	}
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		for _, crop := range resp.Crops {
			if _, err := tx.Exec(ctx, `INSERT INTO training_images (session_id, image_path, suspect_sku)
				VALUES ($1, $2, nullif($3, ''))`, id, crop.ImagePath, crop.SuspectSKU); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return a.sendSession(c, id)
}

func (a *App) reviewImage(c *fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in struct{ Status string }
	if err := parse(c, &in); err != nil {
		return err
	}
	if !slices.Contains([]string{"pending", "accepted", "rejected"}, in.Status) {
		return fiber.NewError(400, "status tidak valid")
	}
	tag, err := a.db.Exec(c.Context(), `UPDATE training_images SET status = $2 WHERE id = $1`, id, in.Status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fiber.NewError(404, "foto tidak ditemukan")
	}
	return c.JSON(fiber.Map{"id": id, "status": in.Status})
}

// acceptAll approves pending crops, except suspicious ones, which need an
// individual decision.
func (a *App) acceptAll(c *fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if _, err := a.db.Exec(c.Context(), `UPDATE training_images SET status = 'accepted'
		WHERE session_id = $1 AND status = 'pending' AND suspect_sku IS NULL`, id); err != nil {
		return err
	}
	return a.sendSession(c, id)
}

func (a *App) listModels(c *fiber.Ctx) error {
	out, err := a.rows(c.Context(), `SELECT version, status, sku_codes, baseline_version, metrics, reasons,
		activated_by, activated_at, created_at FROM model_versions ORDER BY id DESC`)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

type skuData struct {
	Code          string
	Name          string
	Train         int
	Test          int
	TrainSessions int
	Pending       int
	InModel       bool
}

func (a *App) startTraining(c *fiber.Ctx) error {
	var in struct{ Simulate string }
	if err := parse(c, &in); err != nil {
		return err
	}
	ctx := c.Context()
	var req vision.TrainRequest
	req.Simulate = strings.Clone(in.Simulate)
	var id int64
	skipped := []string{}

	err := pgx.BeginTxFunc(ctx, a.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, summarySQL)
		if err != nil {
			return err
		}
		data, err := pgx.CollectRows(rows, pgx.RowToStructByPos[skuData])
		if err != nil {
			return err
		}
		var codes []byte
		err = tx.QueryRow(ctx, `SELECT version, sku_codes FROM model_versions WHERE status = 'active'`).Scan(&req.BaselineVersion, &codes)
		if err == nil {
			err = json.Unmarshal(codes, &req.BaselineSKUs)
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		short := []string{}
		for _, d := range data {
			enough := d.Train >= a.cfg.Gate.MinTrain && d.Test >= a.cfg.Gate.MinTest && d.TrainSessions >= a.cfg.Gate.MinTrainSessions
			switch {
			case enough:
				req.SKUs = append(req.SKUs, d.Code)
			case d.InModel:
				short = append(short, d.Code) // dropping a known SKU is not allowed
			default:
				skipped = append(skipped, d.Code)
			}
		}
		if len(short) > 0 {
			return fiber.NewError(409, "data belum cukup untuk SKU di model aktif: "+strings.Join(short, ", "))
		}
		if len(req.SKUs) < 2 {
			return fiber.NewError(409, "minimal 2 SKU dengan data cukup untuk melatih classifier")
		}
		rows, err = tx.Query(ctx, `SELECT i.id, s.code, i.image_path, cs.purpose
			FROM training_images i
			JOIN capture_sessions cs ON cs.id = i.session_id
			JOIN skus s ON s.id = cs.sku_id
			WHERE i.status = 'accepted' AND s.code = ANY($1) ORDER BY i.id`, req.SKUs)
		if err != nil {
			return err
		}
		var imageID int64
		var img vision.TrainImage
		var purpose string
		ids := []int64{}
		if _, err := pgx.ForEachRow(rows, []any{&imageID, &img.SKU, &img.Path, &purpose}, func() error {
			ids = append(ids, imageID)
			if purpose == "train" {
				req.Train = append(req.Train, img)
			} else {
				req.Test = append(req.Test, img)
			}
			return nil
		}); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `WITH n AS (SELECT nextval(pg_get_serial_sequence('model_versions', 'id')) AS id)
			INSERT INTO model_versions (id, version, status, sku_codes, baseline_version, image_ids)
			SELECT id, 'cls-v' || id, 'training', $1, nullif($2, ''), $3 FROM n RETURNING id, version`,
			jsonb(req.SKUs), req.BaselineVersion, jsonb(ids)).Scan(&id, &req.Version)
		if isUnique(err) {
			return fiber.NewError(409, "training lain masih berjalan")
		}
		return err
	})
	if err != nil {
		return err
	}

	a.jobs.Add(1)
	go func() {
		defer a.jobs.Done()
		a.train(id, req)
	}()
	return c.Status(202).JSON(fiber.Map{"version": req.Version, "skipped": skipped})
}

// train runs in the background. The active model stays in use meanwhile.
func (a *App) train(id int64, req vision.TrainRequest) {
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.TrainTimeout)
	defer cancel()
	var resp vision.TrainResponse
	err := a.vision.Do(ctx, "POST", "/train", req, &resp)
	save := context.Background()
	if err != nil {
		log.Printf("training %s: %v", req.Version, err)
		if _, err := a.db.Exec(save, `UPDATE model_versions SET status = 'failed', reasons = $2 WHERE id = $1`,
			id, jsonb([]string{"training gagal, lihat log server"})); err != nil {
			log.Printf("training %s: save: %v", req.Version, err)
		}
		return
	}
	reasons := gate.Check(a.cfg.Gate, req.SKUs, req.BaselineSKUs, resp.Candidate, resp.Baseline)
	status := "ready"
	if len(reasons) > 0 {
		status = "rejected"
	}
	if _, err := a.db.Exec(save, `UPDATE model_versions SET status = $2, metrics = $3, reasons = $4, file_path = $5 WHERE id = $1`,
		id, status, jsonb(fiber.Map{"candidate": resp.Candidate, "baseline": resp.Baseline}), jsonb(reasons), resp.FilePath); err != nil {
		log.Printf("training %s: save: %v", req.Version, err)
	}
}

// activateModel activates a model that passed the gate, or rolls back to one
// that was active before.
func (a *App) activateModel(c *fiber.Ctx) error {
	version := c.Params("version")
	ctx := c.Context()
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		// Serialises concurrent activations.
		if _, err := tx.Exec(ctx, `LOCK TABLE model_versions IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return err
		}
		var status, baseline, active string
		err := tx.QueryRow(ctx, `SELECT status, coalesce(baseline_version, ''),
			coalesce((SELECT version FROM model_versions WHERE status = 'active'), '')
			FROM model_versions WHERE version = $1`, version).Scan(&status, &baseline, &active)
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(404, "model tidak ditemukan")
		}
		if err != nil {
			return err
		}
		switch {
		case status != "ready" && status != "retired":
			return fiber.NewError(409, "model berstatus "+status+" tidak bisa diaktifkan")
		case status == "ready" && baseline != active:
			return fiber.NewError(409, "model ini diuji terhadap model aktif yang lama, latih ulang")
		}
		if _, err := tx.Exec(ctx, `UPDATE model_versions SET status = 'retired' WHERE status = 'active'`); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE model_versions SET status = 'active', activated_by = $2, activated_at = now()
			WHERE version = $1`, version, actor)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"active": version})
}
