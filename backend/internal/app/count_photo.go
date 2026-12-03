package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"ptbji/internal/roboflow"
	"ptbji/internal/verify"
	"ptbji/internal/vision"
)

type countLine struct {
	SKU  string `json:"sku"`
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

type uncertain struct {
	Class      string  `json:"class"`
	Confidence float64 `json:"confidence"`
}

// countPhoto counts the products in a photo with the Roboflow model, without an
// order. Nothing is recorded in the verification history. Boxes the model is
// unsure about are listed apart and not counted.
func (a *App) countPhoto(c *fiber.Ctx) error {
	var in struct {
		Image string `json:"image"` // base64 JPEG or PNG
	}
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
	rows, err := a.rows(c.Context(), `SELECT code, name FROM skus WHERE active ORDER BY code`)
	if err != nil {
		return err
	}
	known, names := map[string]bool{}, map[string]string{}
	for _, r := range rows {
		code := r["code"].(string)
		known[code], names[code] = true, r["name"].(string)
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	found, err := roboflow.New(a.cfg.RoboflowInferenceURL, settings.key).
		Detect(ctx, settings.model, photo, min(detectFloor, a.cfg.RoboflowMinConf))
	if err != nil {
		switch {
		case errors.Is(err, roboflow.ErrUnreachable):
			return fiber.NewError(502, err.Error())
		case errors.Is(err, roboflow.ErrKey), errors.Is(err, roboflow.ErrModel):
			return fiber.NewError(409, err.Error())
		}
		return fiber.NewError(502, err.Error())
	}
	file, err := a.savePhoto(0, format, photo)
	if err != nil {
		return err
	}

	frame := vision.Frame{ImagePath: file, Width: size.Width, Height: size.Height, QualityOK: true, Detections: []vision.Detection{}}
	counts, unsure, warnings := map[string]int{}, []uncertain{}, []string{}
	minConf := a.cfg.RoboflowMinConf
	var counted []vision.Detection
	for _, p := range found {
		d := toDetection(p, known, size.Width, size.Height)
		frame.Detections = append(frame.Detections, d)
		if !known[d.SKU] || d.ClsConf < minConf {
			unsure = append(unsure, uncertain{Class: d.SKU, Confidence: d.ClsConf})
			continue
		}
		counts[d.SKU]++
		counted = append(counted, d)
	}
	clipped, overlapping := 0, 0
	for i, d := range counted {
		if d.Clipped {
			clipped++
		}
		for _, other := range counted[i+1:] {
			if verify.Overlap(d.Box, other.Box) > a.cfg.RoboflowMaxIoU {
				overlapping++
			}
		}
	}
	if len(unsure) > 0 {
		warnings = append(warnings, fmt.Sprintf("%d kotak berskor rendah atau berkelas asing tidak dihitung", len(unsure)))
	}
	if clipped > 0 {
		warnings = append(warnings, fmt.Sprintf("%d barang menyentuh tepi foto, hitungan bisa meleset", clipped))
	}
	if overlapping > 0 {
		warnings = append(warnings, fmt.Sprintf("%d pasang kotak saling menimpa lebih dari batas, kemungkinan ada barang tertutup atau terhitung ganda", overlapping))
	}

	lines := []countLine{}
	total := 0
	for code := range known {
		if counts[code] > 0 {
			lines = append(lines, countLine{SKU: code, Name: names[code], Qty: counts[code]})
			total += counts[code]
		}
	}
	slices.SortFunc(lines, func(a, b countLine) int { return strings.Compare(a.SKU, b.SKU) })
	return c.JSON(fiber.Map{
		"counts": lines, "total": total, "uncertain": unsure, "warnings": warnings,
		"frames": []vision.Frame{frame}, "model": strings.Clone(settings.model),
		"min_confidence": minConf, "duration_ms": time.Since(start).Milliseconds(),
	})
}
