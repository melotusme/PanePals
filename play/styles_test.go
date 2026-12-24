package play

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestStyleCast(t *testing.T) {
	root := t.TempDir()
	packs := filepath.Join(root, "Packs")
	ids := []string{"a", "b"}
	write := func(dir, id string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "pet.json"), []byte(`{"id":"`+id+`","displayName":"Doll"}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		write(filepath.Join(packs, id), id)
	}
	for _, k := range []string{"../outside", "unknown", "felt"} {
		if _, ok := StyleDirs(packs, k, ids); ok {
			t.Fatal(k)
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	for i, s := range Styles {
		if StyleIndex(s.Key) != i {
			t.Fatal(s)
		}
		dir := filepath.Join(root, "Styles", s.Key, "a")
		if i > 0 {
			write(dir, "a")
		}
		dirs, ok := StyleDirs(packs, s.Key, ids)
		if !ok || dirs[1] != filepath.Join(packs, "b") || i > 0 && dirs[0] != dir {
			t.Fatal(dirs)
		}
		for _, d := range dirs {
			for j := range 24 {
				if err := os.WriteFile(filepath.Join(d, fmt.Sprintf("%d.png", j)), data.Bytes(), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		cast, _, err := StyledCast(packs, s.Key, ids)
		if err != nil || len(cast) != 2 || cast[1][23] == nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dirs[0], "23.png")); err != nil {
			t.Fatal(err)
		}
		if partial, _, err := StyledCast(packs, s.Key, ids); err == nil || partial != nil {
			t.Fatal("partial cast")
		}
	}
	if _, ok := StyleDirs(packs, "clay", []string{"../a"}); ok {
		t.Fatal("invalid id")
	}
}
