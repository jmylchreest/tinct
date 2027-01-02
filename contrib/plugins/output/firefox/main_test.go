package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

func generate(t *testing.T, mode string) (filename string, payload []byte) {
	t.Helper()
	colors := make(map[string]sdk.CategorisedColour)
	for _, role := range roles {
		colors[string(role)] = sdk.CategorisedColour{}
	}
	colors["background"] = sdk.CategorisedColour{RGB: sdk.RGBColour{R: 17, G: 34, B: 51}}
	files, err := (firefox{}).Generate(t.Context(), sdk.PaletteData{ThemeType: mode, Colours: colors})
	if err != nil {
		t.Fatal(err)
	}
	root, hosts := paths()
	dir := filepath.Join(os.Getenv("HOME"), root)
	var m struct {
		Path, Name, Type string
		Allowed          []string `json:"allowed_extensions"`
	}
	if err := json.Unmarshal(files[filepath.Join(dir, hosts, manifestFile)], &m); err != nil {
		t.Fatal(err)
	}
	exe, _ := os.Executable()
	if m.Path != exe || m.Name != hostName || m.Type != "stdio" || len(m.Allowed) != 1 || m.Allowed[0] != addonID {
		t.Fatalf("unexpected registration %+v", m)
	}
	path := filepath.Join(dir, themeFile)
	return path, files[path]
}

func TestExtension(t *testing.T) {
	for name, value := range map[string]string{"manifest.json": addonID, "background.js": hostName} {
		raw, err := os.ReadFile(filepath.Join("extension", name))
		if err != nil || !bytes.Contains(raw, []byte(`"`+value+`"`)) {
			t.Fatalf("%s missing %s: %v", name, value, err)
		}
	}
}

func TestLiveTheme(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path, dark := generate(t, "dark")
	_, light := generate(t, "unknown")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, dark)
	in, stop := io.Pipe()
	defer stop.Close()
	stream, out := io.Pipe()
	defer stream.Close()
	done := make(chan error, 1)
	go func() { done <- serve(path, in, out) }()
	frames := make(chan theme, 2)
	go func() {
		for range 2 {
			var size uint32
			if binary.Read(stream, binary.NativeEndian, &size) != nil || size > 16384 {
				return
			}
			payload := make([]byte, size)
			var msg theme
			if _, err := io.ReadFull(stream, payload); err != nil || json.Unmarshal(payload, &msg) != nil {
				return
			}
			frames <- msg
		}
	}()
	receive := func(mode string) {
		t.Helper()
		select {
		case msg := <-frames:
			if msg.Properties.Scheme != mode || msg.Colors["frame"] != "#112233" {
				t.Fatalf("unexpected theme %+v", msg)
			}
		case err := <-done:
			t.Fatalf("unexpected exit %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("no theme")
		}
	}
	receive("dark")
	write(path, []byte("{"))
	if readTheme(path) != nil {
		t.Fatal("accepted truncated theme")
	}
	write(path+".new", light)
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
	receive("light")
	stop.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("host did not exit on EOF")
	}
}
