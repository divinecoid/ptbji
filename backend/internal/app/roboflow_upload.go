package app

import (
	"context"
	"errors"
	"hash/fnv"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"ptbji/internal/photos"
	"ptbji/internal/roboflow"
)

const (
	settingProject = "roboflow_project"
	uploadBatch    = "ptbji-aplikasi"
	// Give up when this many photos in a row fail.
	maxFailsInRow = 3
)

var projectRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

// rfUpload is the state of the one background upload to Roboflow.
type rfUpload struct {
	mu        sync.Mutex
	running   bool
	project   string
	total     int
	done      int
	duplicate int
	failed    int
	err       string
	cancel    context.CancelFunc
}

// splitFor assigns about 70% of the photos to training, 20% to validation and
// 10% to testing. It depends only on the name, so it stays the same on retries.
func splitFor(name string) string {
	h := fnv.New32a()
	h.Write([]byte(name))
	switch n := h.Sum32() % 10; {
	case n < 7:
		return "train"
	case n < 9:
		return "valid"
	}
	return "test"
}

// pendingUploads lists the training photos not yet sent to project, oldest
// first, and how many already were. Test photos are never uploaded.
func (a *App) pendingUploads(ctx context.Context, project string) (pending []photos.File, sent int, err error) {
	files, err := a.photos.List(photos.Training)
	if err != nil {
		return nil, 0, err
	}
	rows, err := a.db.Query(ctx, `SELECT file, size FROM roboflow_uploads WHERE project = $1`, project)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	type key struct {
		name string
		size int64
	}
	done := map[key]bool{}
	for rows.Next() {
		var k key
		if err := rows.Scan(&k.name, &k.size); err != nil {
			return nil, 0, err
		}
		done[k] = true
	}
	slices.Reverse(files)
	for _, f := range files {
		if done[key{f.Name, f.Size}] {
			sent++
		} else {
			pending = append(pending, f)
		}
	}
	return pending, sent, rows.Err()
}

func (a *App) sendUploadStatus(c *fiber.Ctx) error {
	var project string
	if err := a.db.QueryRow(c.Context(), `SELECT coalesce((SELECT value FROM settings WHERE key = $1), '')`,
		settingProject).Scan(&project); err != nil {
		return err
	}
	if q := c.Query("project"); projectRe.MatchString(q) {
		project = q
	}
	pending, sent, err := a.pendingUploads(c.Context(), project)
	if err != nil {
		return err
	}
	u := &a.rfUpload
	u.mu.Lock()
	defer u.mu.Unlock()
	return c.JSON(fiber.Map{
		"project": project, "pending": len(pending), "sent": sent,
		"job": fiber.Map{
			"running": u.running, "project": u.project, "total": u.total, "done": u.done,
			"duplicate": u.duplicate, "failed": u.failed, "error": u.err,
		},
	})
}

func (a *App) startRoboflowUpload(c *fiber.Ctx) error {
	var in struct {
		Project string `json:"project"`
		// The user states that the photos may leave this computer.
		Confirmed bool `json:"confirmed"`
	}
	if err := parse(c, &in); err != nil {
		return err
	}
	if !projectRe.MatchString(in.Project) {
		return fiber.NewError(400, "pilih project Roboflow")
	}
	if !in.Confirmed {
		return fiber.NewError(400, "centang konfirmasi privasi dulu")
	}
	settings, err := a.roboflowSettings(c.Context())
	if err != nil {
		return err
	}
	if settings.key == "" {
		return fiber.NewError(409, "isi API key Roboflow dulu")
	}
	pending, _, err := a.pendingUploads(c.Context(), in.Project)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		return fiber.NewError(409, "tidak ada foto training yang belum diupload")
	}
	if _, err := a.db.Exec(c.Context(), `INSERT INTO settings (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = now()`, settingProject, in.Project); err != nil {
		return err
	}

	u := &a.rfUpload
	u.mu.Lock()
	if u.running {
		u.mu.Unlock()
		return fiber.NewError(409, "upload masih berjalan")
	}
	ctx, cancel := context.WithCancel(context.Background())
	u.running, u.project, u.total, u.cancel = true, in.Project, len(pending), cancel
	u.done, u.duplicate, u.failed, u.err = 0, 0, 0, ""
	u.mu.Unlock()

	// fiber reuses request memory after the handler returns.
	project := string([]byte(in.Project))
	a.jobs.Add(1)
	go func() {
		defer a.jobs.Done()
		defer cancel()
		a.uploadToRoboflow(ctx, settings.key, project, pending)
	}()
	c.Status(202)
	return a.sendUploadStatus(c)
}

func (a *App) uploadToRoboflow(ctx context.Context, key, project string, pending []photos.File) {
	u := &a.rfUpload
	client := roboflow.New(a.cfg.RoboflowURL, key)
	defer func() {
		u.mu.Lock()
		u.running = false
		u.mu.Unlock()
	}()
	inRow := 0
	for _, f := range pending {
		if ctx.Err() != nil {
			return
		}
		data, err := os.ReadFile(filepath.Join(a.cfg.PhotoDir, photos.Training, f.Name))
		if errors.Is(err, os.ErrNotExist) {
			u.mu.Lock()
			u.total-- // removed while the upload was running
			u.mu.Unlock()
			continue
		}
		var duplicate bool
		if err == nil {
			one, stop := context.WithTimeout(ctx, 5*time.Minute)
			duplicate, err = client.Upload(one, project, f.Name, splitFor(f.Name), uploadBatch, data)
			stop()
		}
		if err == nil {
			// Remembered even if the user pressed stop meanwhile.
			_, err = a.db.Exec(context.Background(), `INSERT INTO roboflow_uploads (project, file, size, duplicate)
				VALUES ($1, $2, $3, $4) ON CONFLICT (project, file, size) DO NOTHING`, project, f.Name, f.Size, duplicate)
		}
		if ctx.Err() != nil && err != nil {
			return // stopped by the user, not a failure
		}
		u.mu.Lock()
		if err != nil {
			inRow++
			u.failed++
			u.err = err.Error()
			log.Printf("roboflow upload %s: %v", f.Name, err)
		} else {
			inRow = 0
			u.done++
			if duplicate {
				u.duplicate++
			}
		}
		u.mu.Unlock()
		// A wrong key or project fails every photo: stop at once.
		if errors.Is(err, roboflow.ErrKey) || errors.Is(err, roboflow.ErrProject) || inRow >= maxFailsInRow {
			return
		}
	}
}

func (a *App) stopRoboflowUpload(c *fiber.Ctx) error {
	a.cancelUpload()
	return a.sendUploadStatus(c)
}

func (a *App) cancelUpload() {
	a.rfUpload.mu.Lock()
	defer a.rfUpload.mu.Unlock()
	if a.rfUpload.cancel != nil {
		a.rfUpload.cancel()
	}
}
