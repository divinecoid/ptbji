// Package photos keeps the training and test photos on disk, in the folders
// that are later uploaded to Roboflow.
//
// Nothing is deleted: a removed or replaced photo is moved to "dihapus".
package photos

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // accepted formats
	_ "image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	Training = "training"
	Test     = "uji"
	trash    = "dihapus"

	TestSlots = 20
	// BaseShots is the first round of training photos; ExtraShots is the second
	// round, aimed at what the first model got wrong (see plan.go).
	BaseShots      = 100
	ExtraShots     = 40
	TrainingTarget = BaseShots + ExtraShots

	MaxBytes = 15 << 20
	maxSide  = 12000
	maxFiles = 2000
	// Phone originals are far larger; smaller usually means a chat app shrank them.
	smallSide = 1500
)

var (
	ErrFolder   = errors.New("folder tidak dikenal")
	ErrImage    = errors.New("gunakan foto JPG atau PNG, maksimal 15 MB")
	ErrSlot     = fmt.Errorf("nomor foto uji harus 1-%d", TestSlots)
	ErrFull     = errors.New("folder sudah penuh")
	ErrNotFound = errors.New("foto tidak ditemukan")
)

type File struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

type Store struct {
	Dir string
	mu  sync.Mutex
}

type Saved struct {
	Name  string `json:"name"`
	Small bool   `json:"small"` // resolution looks reduced
}

func validFolder(folder string) bool { return folder == Training || folder == Test }

func isPhoto(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png":
		return !strings.HasPrefix(name, ".")
	}
	return false
}

// List returns the photos of a folder, newest first.
func (s *Store) List(folder string) ([]File, error) {
	if !validFolder(folder) {
		return nil, ErrFolder
	}
	entries, err := os.ReadDir(filepath.Join(s.Dir, folder))
	if errors.Is(err, fs.ErrNotExist) {
		return []File{}, nil
	}
	if err != nil {
		return nil, err
	}
	files := []File{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !isPhoto(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue // removed meanwhile
		}
		files = append(files, File{Name: e.Name(), Size: info.Size(), Modified: info.ModTime()})
	}
	slices.SortFunc(files, func(a, b File) int { return b.Modified.Compare(a.Modified) })
	return files, nil
}

// SlotName is the base name of test photo n, without extension.
func SlotName(n int) string { return fmt.Sprintf("uji-%02d", n) }

// Slot reports which test slot a file name fills, or 0.
func Slot(name string) int {
	stem := strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
	for n := 1; n <= TestSlots; n++ {
		if stem == SlotName(n) {
			return n
		}
	}
	return 0
}

// Save stores one photo under a name chosen here. slot is required for test
// photos and replaces what was in that slot.
func (s *Store) Save(folder string, slot int, data []byte) (Saved, error) {
	if !validFolder(folder) {
		return Saved{}, ErrFolder
	}
	if folder == Test && (slot < 1 || slot > TestSlots) {
		return Saved{}, ErrSlot
	}
	if len(data) == 0 || len(data) > MaxBytes {
		return Saved{}, ErrImage
	}
	size, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || size.Width > maxSide || size.Height > maxSide {
		return Saved{}, ErrImage
	}
	ext := ".jpg"
	if format == "png" {
		ext = ".png"
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	existing, err := s.List(folder)
	if err != nil {
		return Saved{}, err
	}
	if len(existing) >= maxFiles {
		return Saved{}, ErrFull
	}
	dir := filepath.Join(s.Dir, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Saved{}, err
	}
	// Write completely before the photo appears under its final name.
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return Saved{}, err
	}
	defer os.Remove(tmp.Name()) // no effect after the rename
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Chmod(0o644), tmp.Close()); err != nil {
		return Saved{}, err
	}

	var name string
	if folder == Test {
		name = SlotName(slot) + ext
		for _, f := range existing {
			if Slot(f.Name) == slot {
				if err := s.moveToTrash(folder, f.Name); err != nil {
					return Saved{}, err
				}
			}
		}
	} else {
		random := make([]byte, 3)
		if _, err := rand.Read(random); err != nil {
			return Saved{}, err
		}
		name = "hp_" + time.Now().Format("20060102_150405") + "_" + hex.EncodeToString(random) + ext
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
		return Saved{}, err
	}
	return Saved{Name: name, Small: min(size.Width, size.Height) < smallSide}, nil
}

// Remove moves a photo to the trash folder.
func (s *Store) Remove(folder, name string) error {
	if !validFolder(folder) {
		return ErrFolder
	}
	// Only a plain photo file name; no paths.
	if name != filepath.Base(name) || strings.ContainsAny(name, `/\`) || !isPhoto(name) {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.moveToTrash(folder, name)
}

func (s *Store) moveToTrash(folder, name string) error {
	dir := filepath.Join(s.Dir, trash)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(dir, fmt.Sprintf("%d_%s_%s", time.Now().UnixNano(), folder, name))
	err := os.Rename(filepath.Join(s.Dir, folder, name), target)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}
	return err
}
