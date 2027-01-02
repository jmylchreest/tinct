package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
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

func TestPluginDiscovery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	p := firefox{}
	if skip, reason, err := p.PreExecute(t.Context()); err != nil || !skip || reason == "" {
		t.Fatalf("missing Firefox: %v %q %v", skip, reason, err)
	}
	if err := os.WriteFile(filepath.Join(home, "firefox"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if skip, _, err := p.PreExecute(t.Context()); err != nil || skip {
		t.Fatalf("executable: skip=%v err=%v", skip, err)
	}
	t.Setenv("PATH", "")
	for _, dir := range []string{".mozilla/firefox", "Library/Application Support/Firefox"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if skip, _, err := p.PreExecute(t.Context()); err != nil || skip {
		t.Fatalf("profile: skip=%v err=%v", skip, err)
	}
	if len(p.GetFlagHelp()) != 0 || p.PostExecute(t.Context(), nil) != nil {
		t.Fatal("Firefox requires no flags or post-execution setup")
	}
	var buf bytes.Buffer
	if err := run([]string{"--plugin-info"}, nil, &buf); err != nil {
		t.Fatal(err)
	}
	var info sdk.PluginInfo
	if err := json.Unmarshal(buf.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info.Name != "firefox" || info.Type != "output" || info.Metadata == nil || len(info.Metadata.ResolvedOutputDirs) != 2 || info.Metadata.Reload.Method != "watch" {
		t.Fatalf("metadata: %+v", info)
	}
	buf.Reset()
	if err := run([]string{"--version"}, nil, &buf); err != nil || !bytes.Contains(buf.Bytes(), []byte(Version)) {
		t.Fatalf("version: %s %v", buf.String(), err)
	}
	if _, err := p.Generate(t.Context(), sdk.PaletteData{}); err == nil {
		t.Fatal("accepted incomplete palette")
	}
}

func TestHostAccess(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path, dark := generate(t, "dark")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(home, "other.json")
	if err := os.WriteFile(external, dark, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, path); err != nil {
		t.Fatal(err)
	}
	if readTheme(path) != nil {
		t.Fatal("followed symlink outside theme directory")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]byte{
		bytes.ReplaceAll(dark, []byte("#112233"), []byte("invalid")),
		bytes.ReplaceAll(dark, []byte(`"dark"`), []byte(`"auto"`)),
	} {
		if err := os.WriteFile(path, invalid, 0o600); err != nil {
			t.Fatal(err)
		}
		if readTheme(path) != nil {
			t.Fatal("accepted invalid theme")
		}
	}
	if err := os.WriteFile(path, dark, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{manifestFile}, {manifestFile, "other@example.org"}} {
		if err := run(args, bytes.NewReader(nil), io.Discard); err == nil {
			t.Fatal("accepted unknown caller")
		}
	}
	var out bytes.Buffer
	if err := run([]string{manifestFile, addonID}, bytes.NewReader(nil), &out); err != nil || out.Len() <= 4 {
		t.Fatalf("native startup: %v (%d bytes)", err, out.Len())
	}
	t.Setenv("HOME", "")
	t.Setenv("PATH", "")
	if err := run([]string{manifestFile, addonID}, bytes.NewReader(nil), io.Discard); err == nil {
		t.Fatal("accepted missing home directory")
	}
	if _, err := (firefox{}).Generate(t.Context(), sdk.PaletteData{}); err == nil {
		t.Fatal("generated without a home directory")
	}
	if _, _, err := (firefox{}).PreExecute(t.Context()); err == nil {
		t.Fatal("no home or executable")
	}
}

func TestHostErrors(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path, raw := generate(t, "light")
	if err := serve(path, bytes.NewReader(nil), io.Discard); err == nil {
		t.Fatal("missing watch directory")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	if err := serve(path, bytes.NewReader(nil), writer); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("closed output: %v", err)
	}
}
