package photos

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func photo(t *testing.T, w, h int) []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestStore(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	big, small := photo(t, 1600, 1600), photo(t, 100, 100)

	a, err := s.Save(Training, 0, big)
	if err != nil || a.Small {
		t.Fatalf("%+v %v", a, err)
	}
	if b, err := s.Save(Training, 0, small); err != nil || !b.Small || b.Name == a.Name {
		t.Fatalf("%+v %v", b, err)
	}
	for range 2 { // the second one replaces the first
		if got, err := s.Save(Test, 4, big); err != nil || got.Name != "uji-04.jpg" {
			t.Fatalf("%+v %v", got, err)
		}
	}
	if files, _ := s.List(Test); len(files) != 1 {
		t.Fatalf("test files: %v", files)
	}
	if trashed, _ := os.ReadDir(filepath.Join(s.Dir, trash)); len(trashed) != 1 {
		t.Fatalf("replaced photo must be kept: %v", trashed)
	}

	bad := []struct {
		folder string
		slot   int
		data   []byte
		want   error
	}{
		{Training, 0, []byte("not a photo"), ErrImage},
		{Training, 0, nil, ErrImage},
		{Training, 0, make([]byte, MaxBytes+1), ErrImage},
		{Test, 0, big, ErrSlot},
		{Test, 21, big, ErrSlot},
		{"..", 0, big, ErrFolder},
		{trash, 0, big, ErrFolder},
	}
	for _, c := range bad {
		if _, err := s.Save(c.folder, c.slot, c.data); !errors.Is(err, c.want) {
			t.Errorf("save %s/%d: %v, want %v", c.folder, c.slot, err, c.want)
		}
	}

	if err := os.WriteFile(filepath.Join(s.Dir, "secret.jpg"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../secret.jpg", "..", ".upload-1", "missing.jpg", "a/b.jpg"} {
		if err := s.Remove(Training, name); !errors.Is(err, ErrNotFound) {
			t.Errorf("remove %q: %v", name, err)
		}
	}
	if err := s.Remove(Training, a.Name); err != nil {
		t.Fatal(err)
	}
	if files, _ := s.List(Training); len(files) != 1 {
		t.Fatalf("training files: %v", files)
	}
}
