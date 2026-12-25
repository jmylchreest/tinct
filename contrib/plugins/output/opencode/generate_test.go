package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	tinctplugin "github.com/jmylchreest/tinct/pkg/plugin"
)

// setupConfigDir points OpenCode detection at a temporary config directory.
func setupConfigDir(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmpDir, "opencode"), 0o750); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", tmpDir)
	t.Setenv("HOME", tmpDir)
	return tmpDir
}

func themePath(tmpDir, name string) string {
	return filepath.Join(tmpDir, "opencode", "themes", name)
}

func dualPalette() tinctplugin.PaletteData {
	palette := newTestPalette("dark")
	light := newLightTestPalette()
	palette.AlternateTheme = &tinctplugin.AlternateThemeData{
		Colours:    light.Colours,
		AllColours: light.AllColours,
		ThemeType:  "light",
	}
	return palette
}

func decodeTheme(t *testing.T, content []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(content, &doc); err != nil {
		t.Fatalf("generated file is not valid JSON: %v\nContent:\n%s", err, content)
	}
	return doc
}

func TestPlugin_Generate_V2SingleMode(t *testing.T) {
	tmpDir := setupConfigDir(t)
	p := &Plugin{version: "1.0.0", format: "v2", desktop: "off"}

	files, err := p.Generate(context.Background(), newTestPalette("dark"))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d: %v", len(files), fileKeys(files))
	}

	doc := decodeTheme(t, files[themePath(tmpDir, themeFileName)])
	for _, key := range []string{"defs", "theme"} {
		if _, ok := doc[key]; ok {
			t.Errorf("V2 theme should not carry the V1 %q section", key)
		}
	}
	if _, ok := doc["base"].(map[string]any); !ok {
		t.Error("V2 theme is missing its base token tree")
	}
	if _, ok := doc["dark"]; !ok {
		t.Error("a dark palette should produce a dark mode")
	}
	if _, ok := doc["light"]; ok {
		t.Error("a single palette should not produce a light mode")
	}
}

func TestPlugin_Generate_V2DualMode(t *testing.T) {
	tmpDir := setupConfigDir(t)
	p := &Plugin{version: "1.0.0", format: "v2", desktop: "off"}

	files, err := p.Generate(context.Background(), dualPalette())
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	// V2 carries both appearances in one file, so no alternate theme is written.
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d: %v", len(files), fileKeys(files))
	}

	doc := decodeTheme(t, files[themePath(tmpDir, themeFileName)])
	for _, key := range []string{"base", "light", "dark"} {
		if _, ok := doc[key].(map[string]any); !ok {
			t.Errorf("V2 theme is missing %q", key)
		}
	}
}

func TestPlugin_Generate_DesktopAlongsideTerminal(t *testing.T) {
	tmpDir := setupConfigDir(t)
	p := &Plugin{version: "1.0.0", format: "v1", desktop: "on"}

	files, err := p.Generate(context.Background(), newTestPalette("dark"))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d: %v", len(files), fileKeys(files))
	}

	terminal := decodeTheme(t, files[themePath(tmpDir, themeFileName)])
	if _, ok := terminal["defs"]; !ok {
		t.Error("the terminal theme should still be V1")
	}

	desktop := decodeTheme(t, files[themePath(tmpDir, desktopThemeFile)])
	for _, key := range []string{"id", "name", "light", "dark"} {
		if _, ok := desktop[key]; !ok {
			t.Errorf("Desktop theme is missing %q", key)
		}
	}
	// The Desktop file must not look like a terminal theme, or the terminal
	// client would try to load it.
	for _, key := range []string{"defs", "theme", "base"} {
		if _, ok := desktop[key]; ok {
			t.Errorf("Desktop theme should not carry %q", key)
		}
	}
}

func TestPlugin_Generate_DesktopSinglePalette(t *testing.T) {
	tmpDir := setupConfigDir(t)
	p := &Plugin{version: "1.0.0", format: "v1", desktop: "on"}

	files, err := p.Generate(context.Background(), newTestPalette("dark"))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	desktop := decodeTheme(t, files[themePath(tmpDir, desktopThemeFile)])
	for _, mode := range []string{"light", "dark"} {
		variant, ok := desktop[mode].(map[string]any)
		if !ok {
			t.Fatalf("Desktop theme is missing the %q variant", mode)
		}
		if _, ok := variant["seeds"].(map[string]any); !ok {
			t.Errorf("%s variant is missing seeds", mode)
		}
		if _, ok := variant["palette"].(map[string]any); !ok {
			t.Errorf("%s variant is missing a palette", mode)
		}
	}

	darkPalette, _ := desktop["dark"].(map[string]any)["palette"].(map[string]any)
	lightPalette, _ := desktop["light"].(map[string]any)["palette"].(map[string]any)
	if darkPalette["neutral"] == lightPalette["neutral"] {
		t.Error("the derived variant should swap the background and ink")
	}
}

func TestPlugin_Generate_FlatpakOutputDir(t *testing.T) {
	tmpDir := setupConfigDir(t)
	flatpakRoot := filepath.Join(tmpDir, ".var", "app", flatpakAppID)
	if err := os.MkdirAll(flatpakRoot, 0o750); err != nil {
		t.Fatal(err)
	}

	p := &Plugin{version: "1.0.0", format: "v1", desktop: "on"}
	files, err := p.Generate(context.Background(), newTestPalette("dark"))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// The sandbox reads its own config directory, so it gets its own copy.
	flatpakThemes := filepath.Join(flatpakRoot, "config", "opencode", "themes")
	for _, name := range []string{themeFileName, desktopThemeFile} {
		if _, ok := files[filepath.Join(flatpakThemes, name)]; !ok {
			t.Errorf("expected %s in the Flatpak themes directory, got %v", name, fileKeys(files))
		}
	}
	if _, ok := files[themePath(tmpDir, themeFileName)]; !ok {
		t.Errorf("expected the native themes directory to be written too, got %v", fileKeys(files))
	}
}

func TestPlugin_Generate_DesktopOff(t *testing.T) {
	tmpDir := setupConfigDir(t)
	p := &Plugin{version: "1.0.0", format: "v1", desktop: "off"}

	files, err := p.Generate(context.Background(), newTestPalette("dark"))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if _, ok := files[themePath(tmpDir, desktopThemeFile)]; ok {
		t.Error("no Desktop theme should be written when Desktop output is off")
	}
}
