package recolour

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/jmylchreest/colophon/pkg/art"
)

func TestRecolour(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "master.png")
	im := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			c := color.RGBA{220, 220, 220, 255}
			if x > 32 && x < 96 && y > 32 && y < 96 {
				c = color.RGBA{15, 15, 15, 255}
			}
			im.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
	f.Close()
	s, err := Open(path, root, true)
	if err != nil {
		t.Fatal(err)
	}
	p, opts, err := Parse([]byte("background=#123456\nforeground=#ffffff\nrecolour.scope=exterior\nrecolour.shadow=off\n"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := s.Render(p, opts, false)
	if err != nil {
		t.Fatal(err)
	}
	f, err = os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.At(0, 0) != (color.RGBA{18, 52, 86, 255}) || got.At(64, 64) != im.At(64, 64) {
		t.Fatal(got.At(0, 0), got.At(64, 64))
	}
	mask := filepath.Join(s.dir, "exterior.png")
	if err = os.WriteFile(mask, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := Open(path, root, true)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(mask)
	if err != nil || digest(data) != s.Hashes["exterior"] {
		t.Fatal("mask not recovered", err)
	}
	if cached, e := again.Render(p, opts, false); e != nil || cached != out {
		t.Fatal(cached, e)
	}
	opts["scope"] = "interior"
	inside, e := again.Render(p, opts, false)
	if e != nil || out == inside {
		t.Fatal(inside, e)
	}
	opts["strength"] = "0"
	if v, err := s.Render(p, opts, false); err != nil || v != path {
		t.Fatal(v, err)
	}
}

// A colophon upgrade can change how masks and editions are produced, so an
// entry from another release must be rebuilt rather than reused.
func TestArtVersionInvalidatesCache(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "master.png")
	im := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for i := range im.Pix {
		im.Pix[i] = 255
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	p, opts, err := Parse([]byte("background=#101010\nforeground=#eeeeee\nrecolour.scope=exterior\n"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := Open(path, root, true)
	if err != nil {
		t.Fatal(err)
	}
	before, err := first.Render(p, opts, false)
	if err != nil {
		t.Fatal(err)
	}
	restore := artVersion
	t.Cleanup(func() { artVersion = restore })
	artVersion = "v0.0.0-test"
	second, err := Open(path, root, true)
	if err != nil {
		t.Fatal(err)
	}
	record, err := os.ReadFile(filepath.Join(second.dir, "source.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta source
	if err := json.Unmarshal(record, &meta); err != nil {
		t.Fatal(err)
	}
	if meta.Art != artVersion {
		t.Fatalf("masks reused across art releases: record says %q", meta.Art)
	}
	after, err := second.Render(p, opts, false)
	if err != nil {
		t.Fatal(err)
	}
	if after == before {
		t.Fatalf("edition reused across art releases: %s", after)
	}
}

func TestInvalidInput(t *testing.T) {
	for _, text := range []string{"", "# empty", "background=12345", "accent1=fff\nrecolour.shadow=NaN", "123456\nrecolour.scope=random", "fff\nrecolour.path=/bad", "colourful=ff0000", `{"colours":{"background":{"hex":"badhex"}}}`} {
		if _, _, err := Parse([]byte(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestExplicitSettings(t *testing.T) {
	p, opts, err := Parse([]byte(`{"colours":{"background":{"hex":"#ffffff"},"foreground":{"hex":"#000000"}},"recolour":{"shadow":"off","strength":0,"contrast":0.4}}`))
	if err != nil {
		t.Fatal(err)
	}
	if p.ThemeType.String() != "light" {
		t.Fatal(p.ThemeType)
	}
	shadow := 0.5
	s := opts.apply(art.Settings{Strength: 1, Shadow: &shadow})
	if s.Strength != 0 || s.Contrast != 0.4 || s.Shadow != nil {
		t.Fatal(s)
	}
	opts["shadow"] = "0"
	if v := opts.apply(s).Shadow; v == nil || *v != 0 {
		t.Fatal(v)
	}
}
