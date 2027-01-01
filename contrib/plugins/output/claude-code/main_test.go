package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

func TestClaudeTheme(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	t.Setenv("TINCT_PLUGIN_CLAUDE_CODE_OUTPUT_DIR", "")
	p := newPlugin()
	colors := map[string]sdk.CategorisedColour{}
	for _, name := range strings.Fields("background accent1 accent2 accent3 accent4 foreground foregroundMuted borderMuted onAccent1 warning info surface surfaceContainerHigh surfaceContainerLow surfaceContainerHighest surfaceVariant") {
		colors[name] = sdk.CategorisedColour{}
	}
	colors["success"] = sdk.CategorisedColour{RGB: sdk.RGBColour{G: 255}}
	colors["danger"] = sdk.CategorisedColour{RGB: sdk.RGBColour{R: 255}}
	hex := regexp.MustCompile("^#[0-9a-fA-F]{6}$")
	for mode, expected := range map[string]string{"dark": "dark", "light": "light", "unknown": "light", "": "light"} {
		files, err := p.Generate(t.Context(), sdk.PaletteData{ThemeType: mode, Colours: colors})
		if err != nil {
			t.Fatal(err)
		}
		var theme struct {
			Name, Base string
			Overrides  map[string]string
		}
		if err := json.Unmarshal(files[filepath.Join(home, "themes", "tinct.json")], &theme); err != nil {
			t.Fatal(err)
		}
		if theme.Name != "Tinct" || theme.Base != expected || len(theme.Overrides) != 41 {
			t.Fatalf("unexpected Claude theme: %+v", theme)
		}
		for key, value := range theme.Overrides {
			if !hex.MatchString(value) {
				t.Errorf("invalid %s: %s", key, value)
			}
		}
		for key, want := range map[string]string{"success": "#00ff00", "error": "#ff0000", "diffAdded": "#002900", "diffRemoved": "#290000", "diffAddedWord": "#004700", "diffRemovedDimmed": "#140000"} {
			if got := strings.ToLower(theme.Overrides[key]); got != want {
				t.Errorf("%s=%s, want %s", key, got, want)
			}
		}
	}
}
