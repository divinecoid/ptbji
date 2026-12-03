package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"ptbji/internal/verify"
	"ptbji/internal/vision"
)

func (a *App) verifyOrder(c *fiber.Ctx) error {
	orderNo := strings.Clone(c.Params("orderNo"))
	in := struct {
		StationID int64 `json:"station_id"`
	}{StationID: 1}
	if err := parse(c, &in); err != nil {
		return err
	}
	// Not tied to the client connection: once started, the outcome is recorded.
	id, err := a.runVerification(context.Background(), orderNo, in.StationID, a.cameraSource(in.StationID))
	if err != nil {
		return err
	}
	return a.sendVerification(c, id)
}

// source is where the detections of one verification come from.
type source struct {
	timeout    time.Duration
	thresholds verify.Thresholds
	// marksOrderOK says whether a MATCH from this source approves the order.
	marksOrderOK bool
	// prepare runs in the starting transaction. It names the model to use and
	// the SKUs it can recognise. An empty name means there is no model.
	prepare func(ctx context.Context, tx pgx.Tx) (model string, known map[string]bool, err error)
	// run produces the frames. reason, if set with an error, replaces the
	// general failure reason.
	run func(ctx context.Context, id int64, known map[string]bool) (resp vision.InferResponse, reason string, err error)
}

// cameraSource asks the vision service, using the active classifier.
func (a *App) cameraSource(stationID int64) source {
	var classifier string
	return source{
		timeout:      a.cfg.VerifyTimeout,
		thresholds:   a.cfg.Thresholds,
		marksOrderOK: true,
		prepare: func(ctx context.Context, tx pgx.Tx) (string, map[string]bool, error) {
			known := map[string]bool{}
			var codes []byte
			err := tx.QueryRow(ctx, `SELECT version, sku_codes FROM model_versions WHERE status = 'active'`).Scan(&classifier, &codes)
			if errors.Is(err, pgx.ErrNoRows) {
				return "", known, nil
			}
			if err != nil {
				return "", nil, err
			}
			var list []string
			if err := json.Unmarshal(codes, &list); err != nil {
				return "", nil, err
			}
			for _, k := range list {
				known[k] = true
			}
			return classifier, known, nil
		},
		run: func(ctx context.Context, id int64, _ map[string]bool) (vision.InferResponse, string, error) {
			var resp vision.InferResponse
			err := a.vision.Do(ctx, "POST", "/infer", vision.InferRequest{
				VerificationID: id, StationID: stationID, Frames: a.cfg.Frames, ClassifierVersion: classifier,
			}, &resp)
			// Refuse answers that belong to another request or model.
			if err == nil && (resp.VerificationID != id || resp.ClassifierVersion != classifier) {
				err = fmt.Errorf("answer for verification %d model %q, want %d %q",
					resp.VerificationID, resp.ClassifierVersion, id, classifier)
			}
			if err != nil {
				return vision.InferResponse{}, "", err
			}
			return resp, "", nil
		},
	}
}

func (a *App) runVerification(ctx context.Context, orderNo string, stationID int64, src source) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, src.timeout+10*time.Second)
	defer cancel()
	start := time.Now()

	var id, orderID int64
	var model string
	var known map[string]bool
	order := map[string]int{}

	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT id, status FROM orders WHERE order_no = $1 FOR UPDATE`, orderNo).Scan(&orderID, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(404, "order tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if status == "cancelled" {
			return fiber.NewError(409, "order sudah dibatalkan")
		}
		rows, err := tx.Query(ctx, `SELECT s.code, i.qty FROM order_items i JOIN skus s ON s.id = i.sku_id WHERE order_id = $1`, orderID)
		if err != nil {
			return err
		}
		var code string
		var qty int
		if _, err := pgx.ForEachRow(rows, []any{&code, &qty}, func() error {
			order[code] = qty
			return nil
		}); err != nil {
			return err
		}
		if model, known, err = src.prepare(ctx, tx); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO verifications (order_id, station_id, status, expected, classifier_ver, thresholds)
			VALUES ($1, $2, 'PENDING', $3, nullif($4, ''), $5) RETURNING id`,
			orderID, stationID, jsonb(order), model, jsonb(src.thresholds)).Scan(&id)
		if isUnique(err) {
			return fiber.NewError(409, "verifikasi lain masih berjalan di station ini")
		}
		if err != nil {
			return err
		}
		// A new check supersedes an earlier approval.
		_, err = tx.Exec(ctx, `UPDATE orders SET status = 'open' WHERE id = $1`, orderID)
		return err
	})
	if err != nil {
		return 0, err
	}

	var resp vision.InferResponse
	var runErr error
	failure := ""
	if model != "" {
		rctx, rcancel := context.WithTimeout(ctx, src.timeout)
		resp, failure, runErr = src.run(rctx, id, known)
		rcancel()
		if runErr != nil {
			log.Printf("verification %d: %v", id, runErr)
		}
	}

	res := verify.Evaluate(verify.Input{
		Order: order, Known: known, Frames: resp.Frames, Err: runErr, Thresholds: src.thresholds,
	})
	if runErr != nil && failure != "" {
		res.Reason = failure
	}

	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		// Lock the order before touching verifications, the same sequence as
		// when starting one. Any other sequence deadlocks.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM orders WHERE id = $1 FOR UPDATE`, orderID); err != nil {
			return err
		}
		var detected []byte
		if res.Detected != nil {
			detected = jsonb(res.Detected)
		}
		if _, err := tx.Exec(ctx, `UPDATE verifications SET status = $2, reason = $3, detected = $4, items = $5,
			detector_ver = nullif($6, ''), duration_ms = $7 WHERE id = $1`,
			id, string(res.Status), res.Reason, detected, jsonb(res.Items), resp.DetectorVersion,
			time.Since(start).Milliseconds()); err != nil {
			return err
		}
		for _, f := range resp.Frames {
			if f.Detections == nil {
				f.Detections = []vision.Detection{}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO verification_frames
				(verification_id, image_path, width, height, quality_ok, quality_note, detections)
				VALUES ($1, $2, $3, $4, $5, nullif($6, ''), $7)`,
				id, f.ImagePath, f.Width, f.Height, f.QualityOK, f.QualityNote, jsonb(f.Detections)); err != nil {
				return err
			}
		}
		if res.Status == verify.Match && src.marksOrderOK {
			// Not if a newer check of this order started at another station.
			_, err := tx.Exec(ctx, `UPDATE orders SET status = 'verified' WHERE id = $1 AND status = 'open'
				AND $2 = (SELECT max(id) FROM verifications WHERE order_id = $1)`, orderID, id)
			return err
		}
		return nil
	})
	if err != nil {
		// Do not leave the station blocked.
		_, _ = a.db.Exec(context.Background(),
			`UPDATE verifications SET status = 'ERROR', reason = 'save_failed' WHERE id = $1 AND status = 'PENDING'`, id)
		return 0, err
	}
	return id, nil
}

const verificationSelect = `
	SELECT v.id, o.order_no, v.station_id, v.status, v.reason, v.items, v.duration_ms,
	       v.detector_ver, v.classifier_ver, v.thresholds, v.created_at,
	       ov.supervisor AS override_by, ov.reason AS override_reason, ov.note AS override_note
	FROM verifications v
	JOIN orders o ON o.id = v.order_id
	LEFT JOIN overrides ov ON ov.verification_id = v.id`

func (a *App) sendVerification(c *fiber.Ctx, id int64) error {
	found, err := a.rows(c.Context(), verificationSelect+` WHERE v.id = $1`, id)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return fiber.NewError(404, "verifikasi tidak ditemukan")
	}
	frames, err := a.rows(c.Context(), `SELECT image_path, width, height, quality_ok, quality_note, detections
		FROM verification_frames WHERE verification_id = $1 ORDER BY id`, id)
	if err != nil {
		return err
	}
	found[0]["frames"] = frames
	return c.JSON(found[0])
}

func (a *App) getVerification(c *fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	return a.sendVerification(c, id)
}

func (a *App) listVerifications(c *fiber.Ctx) error {
	status, date := c.Query("status"), c.Query("date")
	if date != "" {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return fiber.NewError(400, "format tanggal: YYYY-MM-DD")
		}
	}
	out, err := a.rows(c.Context(), verificationSelect+`
		WHERE ($1 = '' OR v.status = $1) AND ($2 = '' OR v.created_at::date = nullif($2, '')::date)
		ORDER BY v.id DESC LIMIT 200`, status, date)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

var overrideReasons = []string{"salah_deteksi", "salah_order", "lainnya"}

// override records a supervisor's decision next to the AI status, which is
// never rewritten.
func (a *App) override(c *fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in struct{ Supervisor, Reason, Note string }
	if err := parse(c, &in); err != nil {
		return err
	}
	in.Supervisor, in.Note = strings.TrimSpace(in.Supervisor), strings.TrimSpace(in.Note)
	if in.Supervisor == "" || !slices.Contains(overrideReasons, in.Reason) {
		return fiber.NewError(400, "nama supervisor dan alasan wajib diisi")
	}
	if in.Reason == "lainnya" && in.Note == "" {
		return fiber.NewError(400, "alasan lainnya wajib disertai catatan")
	}
	err = pgx.BeginFunc(c.Context(), a.db, func(tx pgx.Tx) error {
		var orderID int64
		// Lock the order so no new verification can start underneath us.
		err := tx.QueryRow(c.Context(), `SELECT o.id FROM orders o JOIN verifications v ON v.order_id = o.id
			WHERE v.id = $1 FOR UPDATE OF o`, id).Scan(&orderID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(404, "verifikasi tidak ditemukan")
		}
		if err != nil {
			return err
		}
		var status, orderStatus string
		var latest int64
		if err := tx.QueryRow(c.Context(), `SELECT v.status, o.status,
			(SELECT max(id) FROM verifications WHERE order_id = o.id)
			FROM verifications v JOIN orders o ON o.id = v.order_id WHERE v.id = $1`, id).Scan(&status, &orderStatus, &latest); err != nil {
			return err
		}
		switch {
		case latest != id:
			return fiber.NewError(409, "hanya verifikasi terakhir yang bisa di-override")
		case status == string(verify.Match) || status == "PENDING":
			return fiber.NewError(409, "status ini tidak perlu atau belum bisa di-override")
		case orderStatus == "cancelled":
			return fiber.NewError(409, "order sudah dibatalkan")
		}
		_, err = tx.Exec(c.Context(), `INSERT INTO overrides (verification_id, supervisor, reason, note)
			VALUES ($1, $2, $3, nullif($4, ''))`, id, in.Supervisor, in.Reason, in.Note)
		if isUnique(err) {
			return fiber.NewError(409, "sudah di-override")
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(c.Context(), `UPDATE orders SET status = 'verified' WHERE id = $1`, orderID)
		return err
	})
	if err != nil {
		return err
	}
	return a.sendVerification(c, id)
}
