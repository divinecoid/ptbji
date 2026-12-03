package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // photo formats accepted for upload
	_ "image/png"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"ptbji/internal/roboflow"
	"ptbji/internal/verify"
	"ptbji/internal/vision"
)

const (
	settingKey   = "roboflow_api_key"
	settingModel = "roboflow_model_id"

	maxPhotoBytes = 8 << 20
	maxPhotoSide  = 8000
	// Doubtful detections down to this score are requested so that they lead to
	// NEED_REVIEW instead of silently disappearing from the count.
	detectFloor = 0.20
)

var (
	apiKeyRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)
	modelIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}/[A-Za-z0-9][A-Za-z0-9_.-]{0,99}$`)
)

type roboflowSettings struct{ key, model string }

func (a *App) roboflowSettings(ctx context.Context) (roboflowSettings, error) {
	var s roboflowSettings
	err := a.db.QueryRow(ctx, `SELECT
		coalesce((SELECT value FROM settings WHERE key = $1), ''),
		coalesce((SELECT value FROM settings WHERE key = $2), '')`, settingKey, settingModel).Scan(&s.key, &s.model)
	return s, err
}

// sendRoboflowSettings never returns the key itself, only its last characters.
func (a *App) sendRoboflowSettings(c *fiber.Ctx) error {
	s, err := a.roboflowSettings(c.Context())
	if err != nil {
		return err
	}
	hint := ""
	if len(s.key) >= 8 {
		hint = "••••" + s.key[len(s.key)-4:]
	}
	return c.JSON(fiber.Map{"api_key_set": s.key != "", "api_key_hint": hint, "model_id": s.model})
}

// saveRoboflowSettings changes only the fields that are present. An empty
// string removes the value.
func (a *App) saveRoboflowSettings(c *fiber.Ctx) error {
	var in struct {
		APIKey  *string `json:"api_key"`
		ModelID *string `json:"model_id"`
	}
	if err := parse(c, &in); err != nil {
		return err
	}
	changes := map[string]string{}
	if in.APIKey != nil {
		key := strings.TrimSpace(*in.APIKey)
		if strings.HasPrefix(key, "rf_") {
			return fiber.NewError(400, "itu publishable key, gunakan Private API Key")
		}
		if key != "" && !apiKeyRe.MatchString(key) {
			return fiber.NewError(400, "format API key tidak valid")
		}
		changes[settingKey] = key
	}
	if in.ModelID != nil {
		model := strings.Trim(strings.TrimSpace(*in.ModelID), "/")
		if model != "" && !modelIDRe.MatchString(model) {
			return fiber.NewError(400, "format Model ID: workspace/model-id, salin lewat Copy Model ID di Roboflow")
		}
		changes[settingModel] = model
	}
	err := pgx.BeginFunc(c.Context(), a.db, func(tx pgx.Tx) error {
		for key, value := range changes {
			var err error
			if value == "" {
				_, err = tx.Exec(c.Context(), `DELETE FROM settings WHERE key = $1`, key)
			} else {
				_, err = tx.Exec(c.Context(), `INSERT INTO settings (key, value) VALUES ($1, $2)
					ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = now()`, key, value)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return a.sendRoboflowSettings(c)
}

func (a *App) roboflowStatus(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s, err := a.roboflowSettings(ctx)
	if err != nil {
		return err
	}
	return c.JSON(roboflow.New(a.cfg.RoboflowURL, s.key).Check(ctx))
}

// inferenceIsCloud reports whether photos leave this computer.
func (a *App) inferenceIsCloud() bool {
	u, err := url.Parse(a.cfg.RoboflowInferenceURL)
	if err != nil {
		return true
	}
	host := u.Hostname()
	return host != "localhost" && host != "127.0.0.1" && host != "::1"
}

func (a *App) photoThresholds() verify.Thresholds {
	// A detector gives one score per box and there is one photo, so the margin
	// and cross-frame rules do not apply.
	min := a.cfg.RoboflowMinConf
	return verify.Thresholds{DetConf: min, ClsConf: min, ClsMargin: 0, MaxIoU: a.cfg.RoboflowMaxIoU, MinGoodFrames: 1}
}

// verifyPhoto counts the products in an uploaded photo with the Roboflow model
// and compares them with the order.
//
// An uploaded file may have been taken at any time, so even a MATCH does not
// mark the order as verified.
func (a *App) verifyPhoto(c *fiber.Ctx) error {
	orderNo := strings.Clone(c.Params("orderNo"))
	in := struct {
		StationID int64  `json:"station_id"`
		Image     string `json:"image"` // base64 JPEG or PNG
	}{StationID: 1}
	if err := parse(c, &in); err != nil {
		return err
	}
	photo, err := base64.StdEncoding.DecodeString(in.Image)
	if err != nil || len(photo) == 0 || len(photo) > maxPhotoBytes {
		return fiber.NewError(400, "foto tidak valid atau lebih dari 8 MB")
	}
	size, format, err := image.DecodeConfig(bytes.NewReader(photo))
	if err != nil || (format != "jpeg" && format != "png") || size.Width > maxPhotoSide || size.Height > maxPhotoSide {
		return fiber.NewError(400, "gunakan foto JPG atau PNG, sisi maksimal 8000 piksel")
	}
	settings, err := a.roboflowSettings(c.Context())
	if err != nil {
		return err
	}
	if settings.key == "" || settings.model == "" {
		return fiber.NewError(409, "isi API key dan Model ID Roboflow dulu")
	}
	version := "roboflow:" + settings.model

	id, err := a.runVerification(context.Background(), orderNo, in.StationID, source{
		timeout:      30 * time.Second,
		thresholds:   a.photoThresholds(),
		marksOrderOK: false,
		prepare: func(ctx context.Context, tx pgx.Tx) (string, map[string]bool, error) {
			// Any active SKU may be asked of the model. One it was never trained
			// on is simply not found, which cannot produce a MATCH.
			known := map[string]bool{}
			rows, err := tx.Query(ctx, `SELECT code FROM skus WHERE active`)
			if err != nil {
				return "", nil, err
			}
			var code string
			_, err = pgx.ForEachRow(rows, []any{&code}, func() error {
				known[code] = true
				return nil
			})
			return version, known, err
		},
		run: func(ctx context.Context, id int64, known map[string]bool) (vision.InferResponse, string, error) {
			resp := vision.InferResponse{VerificationID: id, DetectorVersion: version, ClassifierVersion: version}
			file, err := a.savePhoto(id, format, photo)
			if err != nil {
				return resp, "save_photo_failed", err
			}
			frame := vision.Frame{ImagePath: file, Width: size.Width, Height: size.Height, QualityOK: true}
			client := roboflow.New(a.cfg.RoboflowInferenceURL, settings.key)
			found, err := client.Detect(ctx, settings.model, photo, min(detectFloor, a.cfg.RoboflowMinConf))
			if err != nil {
				resp.Frames = []vision.Frame{frame}
				return resp, roboflowReason(err), err
			}
			for _, p := range found {
				frame.Detections = append(frame.Detections, toDetection(p, known, size.Width, size.Height))
			}
			resp.Frames = []vision.Frame{frame}
			return resp, "", nil
		},
	})
	if err != nil {
		return err
	}
	return a.sendVerification(c, id)
}

func roboflowReason(err error) string {
	switch {
	case errors.Is(err, roboflow.ErrKey):
		return "roboflow_key"
	case errors.Is(err, roboflow.ErrModel):
		return "roboflow_model"
	case errors.Is(err, roboflow.ErrUnreachable):
		return "roboflow_unreachable"
	}
	return "roboflow_error"
}

// toDetection maps a model class onto a SKU code (ignoring letter case). A
// class that matches none is kept as is and leads to NEED_REVIEW.
func toDetection(p roboflow.Prediction, known map[string]bool, width, height int) vision.Detection {
	sku := p.Class
	for code := range known {
		if strings.EqualFold(code, p.Class) {
			sku = code
			break
		}
	}
	box := [4]float64{p.X - p.Width/2, p.Y - p.Height/2, p.X + p.Width/2, p.Y + p.Height/2}
	return vision.Detection{
		Box: box, DetConf: p.Confidence, SKU: sku, ClsConf: p.Confidence, ClsMargin: 1,
		// A box on the edge may be a package that is only partly in the photo.
		Clipped: box[0] <= 1 || box[1] <= 1 || box[2] >= float64(width-1) || box[3] >= float64(height-1),
	}
}

// savePhoto keeps the evidence of a verification and returns its public path.
func (a *App) savePhoto(id int64, format string, photo []byte) (string, error) {
	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	ext := "jpg"
	if format == "png" {
		ext = "png"
	}
	relative := path.Join("captures", time.Now().Format(time.DateOnly),
		fmt.Sprintf("%d_upload_%s.%s", id, hex.EncodeToString(random), ext))
	full := filepath.Join(a.cfg.DataDir, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		log.Printf("save photo: %v", err)
		return "", err
	}
	return relative, os.WriteFile(full, photo, 0o644)
}
