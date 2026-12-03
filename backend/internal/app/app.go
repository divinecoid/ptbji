// Package app wires the HTTP API to the database and the vision service.
package app

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"ptbji/internal/config"
	"ptbji/internal/photos"
	"ptbji/internal/vision"
)

//go:embed schema.sql
var schema string

type App struct {
	cfg      config.Config
	db       *pgxpool.Pool
	vision   *vision.Client
	jobs     sync.WaitGroup // background training
	photos   *photos.Store
	upload   uploader // phone upload server
	rfUpload rfUpload
	limiter  loginLimiter
}

// Open connects to the database, applies the schema and cleans up work that a
// previous run left unfinished.
func Open(ctx context.Context, cfg config.Config) (*App, error) {
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{cfg: cfg, db: db, vision: vision.New(cfg.VisionURL), photos: &photos.Store{Dir: cfg.PhotoDir},
		limiter: loginLimiter{perIP: map[string][]time.Time{}}}
	if _, err := db.Exec(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	startup := []string{
		`INSERT INTO stations (id, name) VALUES (1, 'Station 1') ON CONFLICT DO NOTHING`,
		`UPDATE verifications SET status = 'ERROR', reason = 'interrupted' WHERE status = 'PENDING'`,
		`UPDATE model_versions SET status = 'failed', reasons = '["server berhenti saat training"]' WHERE status = 'training'`,
	}
	for _, q := range startup {
		if _, err := db.Exec(ctx, q); err != nil {
			db.Close()
			return nil, err
		}
	}
	if cfg.SeedDemo {
		if err := a.seedDemo(ctx); err != nil {
			db.Close()
			return nil, fmt.Errorf("seed demo: %w", err)
		}
	}
	return a, nil
}

// Close waits for background jobs and releases the database.
func (a *App) Close() {
	a.stopUploader("", "")
	a.cancelUpload()
	a.jobs.Wait()
	a.db.Close()
}

// seedDemo fills an empty database with placeholder products. Never use in
// production: the "demo" model does not exist.
func (a *App) seedDemo(ctx context.Context) error {
	return pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM skus`).Scan(&n); err != nil || n > 0 {
			return err
		}
		codes := []string{}
		for i := range 10 {
			code := fmt.Sprintf("SKU_%03d", i+1)
			codes = append(codes, code)
			if _, err := tx.Exec(ctx, `INSERT INTO skus (code, name) VALUES ($1, $2)`, code, fmt.Sprintf("Produk %c (contoh)", 'A'+i)); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO model_versions (version, status, sku_codes, activated_by, activated_at)
			VALUES ('cls-demo', 'active', $1, 'seed', now())`, jsonb(codes)); err != nil {
			return err
		}
		_, err := insertOrder(ctx, tx, "BJI-00182", []orderLine{{"SKU_001", 10}, {"SKU_002", 11}, {"SKU_003", 5}})
		return err
	})
}

// Router builds the HTTP server.
func (a *App) Router() *fiber.App {
	f := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		BodyLimit:             17 << 20, // a 15 MB photo
		ErrorHandler:          jsonError,
		// "/API/orders" must not slip past the prefixes that are protected.
		CaseSensitive: true,
	})
	f.Use(a.guard)

	api := f.Group("/api")
	// Public: everything above requireLogin.
	api.Get("/health", a.health)
	api.Get("/session", a.sessionStatus)
	api.Post("/login", a.login)
	api.Post("/logout", a.logout)
	api.Use(a.requireLogin)

	api.Get("/config", a.publicConfig)
	api.Get("/roboflow/status", a.roboflowStatus)
	api.Get("/roboflow/upload", a.sendUploadStatus)
	api.Post("/roboflow/upload", a.startRoboflowUpload)
	api.Post("/roboflow/upload/stop", a.stopRoboflowUpload)
	api.Get("/roboflow/settings", a.sendRoboflowSettings)
	api.Put("/roboflow/settings", a.saveRoboflowSettings)

	api.Get("/skus", a.listSKUs)
	api.Post("/skus", a.createSKU)

	api.Get("/orders", a.listOrders)
	api.Post("/orders", a.createOrder)
	api.Post("/orders/import", a.importOrders)
	api.Get("/orders/:orderNo", a.getOrder)
	api.Post("/orders/:orderNo/verify", a.verifyOrder)
	api.Post("/orders/:orderNo/verify-photo", a.verifyPhoto)
	api.Post("/count-photo", a.countPhoto)

	api.Get("/verifications", a.listVerifications)
	api.Get("/verifications/:id", a.getVerification)
	api.Post("/verifications/:id/override", a.supervisor, a.override)

	api.Get("/training/summary", a.trainingSummary)
	api.Post("/skus/:code/sessions", a.createSession)
	api.Get("/sessions/:id", a.getSession)
	api.Post("/sessions/:id/capture", a.capture)
	api.Patch("/training-images/:id", a.reviewImage)
	api.Post("/sessions/:id/accept-all", a.acceptAll)
	api.Get("/models", a.listModels)
	api.Post("/models", a.startTraining)
	api.Post("/models/:version/activate", a.activateModel)

	api.Get("/photos", a.listPhotos)
	api.Delete("/photos/:folder/:name", a.removePhoto)
	api.Get("/upload", a.getUpload)
	api.Post("/upload", a.setUpload)

	// Demo only: set what the mock camera sees.
	api.Get("/sim/scene", a.simScene)
	api.Post("/sim/scene", a.simScene)

	api.Use(func(c *fiber.Ctx) error { return fiber.NewError(404, "tidak ditemukan") })

	// Phone camera page, for use through the main address (login required).
	f.Use("/hp", a.requireLogin)
	f.Get("/hp", func(c *fiber.Ctx) error { c.Type("html", "utf-8"); return c.Send(mobilePage) })
	f.Get("/hp/status", a.phoneStatus)
	f.Post("/hp/photos", a.receivePhoto)
	f.Delete("/hp/photos/:folder/:name", a.removePhoto)

	// Photos need a login; model files are not served at all.
	f.Use("/files", a.requireLogin)
	for _, dir := range []string{"captures", "training"} {
		f.Static("/files/"+dir, filepath.Join(a.cfg.DataDir, dir))
	}
	for _, dir := range []string{photos.Training, photos.Test} {
		f.Static("/files/foto/"+dir, filepath.Join(a.cfg.PhotoDir, dir))
	}
	if _, err := os.Stat(a.cfg.WebDir); err == nil {
		f.Static("/", a.cfg.WebDir)
	}
	return f
}

func jsonError(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}
	log.Printf("%s %s: %v", c.Method(), c.Route().Path, err) // route, not path: paths can hold the upload code
	return c.Status(500).JSON(fiber.Map{"error": "kesalahan server"})
}

// guard blocks requests that another website could send to this local server:
// unknown Host headers (DNS rebinding) and non-JSON writes (cross-site forms).
func (a *App) guard(c *fiber.Ctx) error {
	host := c.Hostname()
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if !slices.Contains(a.cfg.AllowedHosts, host) {
		return fiber.NewError(403, "host tidak diizinkan")
	}
	if m := c.Method(); m != fiber.MethodGet && m != fiber.MethodHead {
		if !sameOrigin(c) {
			return fiber.NewError(403, "origin tidak cocok")
		}
		// The phone page sends a photo as a form; everything else sends JSON.
		if c.Path() != "/hp/photos" && !strings.HasPrefix(c.Get(fiber.HeaderContentType), fiber.MIMEApplicationJSON) {
			return fiber.NewError(415, "gunakan Content-Type application/json")
		}
	}
	return c.Next()
}

func (a *App) supervisor(c *fiber.Ctx) error {
	want := a.cfg.SupervisorPIN
	if want == "" {
		return fiber.NewError(403, "PIN supervisor belum diatur di server")
	}
	if subtle.ConstantTimeCompare([]byte(c.Get("X-Supervisor-PIN")), []byte(want)) != 1 {
		time.Sleep(500 * time.Millisecond) // slow down guessing
		return fiber.NewError(401, "PIN salah")
	}
	return c.Next()
}

func (a *App) health(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out := fiber.Map{"database": a.db.Ping(ctx) == nil, "vision": false, "camera": false, "mode": ""}
	if a.authEnabled() && !a.hasSession(c) {
		return c.JSON(fiber.Map{"database": out["database"]}) // nothing more for strangers
	}
	var v struct {
		Camera bool   `json:"camera"`
		Mode   string `json:"mode"`
	}
	if err := a.vision.Do(ctx, "GET", "/health", nil, &v); err == nil {
		out["vision"], out["camera"], out["mode"] = true, v.Camera, v.Mode
	}
	return c.JSON(out)
}

func (a *App) publicConfig(c *fiber.Ctx) error {
	s, err := a.roboflowSettings(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"frames": a.cfg.Frames, "thresholds": a.cfg.Thresholds, "training_rules": a.cfg.Gate,
		"photo": fiber.Map{
			"ready": s.key != "" && s.model != "", "model_id": s.model,
			"cloud": a.inferenceIsCloud(), "min_confidence": a.cfg.RoboflowMinConf, "max_iou": a.cfg.RoboflowMaxIoU,
		},
	})
}

func (a *App) simScene(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var body any
	if c.Method() == fiber.MethodPost {
		body = json.RawMessage(slices.Clone(c.Body()))
	}
	var out json.RawMessage
	if err := a.vision.Do(ctx, c.Method(), "/sim/scene", body, &out); err != nil {
		return visionError(err)
	}
	c.Type("json")
	return c.Send(out)
}

// visionError passes the service's own 4xx messages to the user.
func visionError(err error) error {
	var ve *vision.Error
	if errors.As(err, &ve) && ve.Status >= 400 && ve.Status < 500 {
		return fiber.NewError(ve.Status, ve.Message)
	}
	log.Printf("vision: %v", err)
	return fiber.NewError(502, "vision service tidak tersedia")
}

func parse(c *fiber.Ctx, v any) error {
	if err := json.Unmarshal(c.Body(), v); err != nil {
		return fiber.NewError(400, "JSON tidak valid")
	}
	return nil
}

func idParam(c *fiber.Ctx) (int64, error) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return 0, fiber.NewError(400, "id tidak valid")
	}
	return int64(id), nil
}

func jsonb(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // only plain data types are passed here
	}
	return b
}

func isUnique(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// rows returns query results as a list of column-name maps, ready for JSON.
func (a *App) rows(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	r, err := a.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(r, pgx.RowToMap)
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}
