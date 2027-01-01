package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

func TestPiTheme(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", "~/agent")
	t.Setenv("TINCT_PLUGIN_PI_OUTPUT_DIR", "")
	p := newPlugin()
	if len(p.Templates()["templates/tinct.json.tmpl"]) == 0 {
		t.Fatal("missing bundled template")
	}
	colors := map[string]sdk.CategorisedColour{}
	for _, name := range strings.Fields("accent1 accent2 accent3 accent4 border borderMuted success danger warning info foregroundMuted outline foreground surfaceContainerHighest surface onSurface surfaceVariant onSurfaceVariant surfaceContainerLow surfaceContainerHigh backgroundMuted onAccent1 background") {
		colors[name] = sdk.CategorisedColour{RGB: sdk.RGBColour{R: 17, G: 34, B: 51}}
	}
	for mode, expected := range map[string]string{"dark": "dark", "light": "light", "unknown": "light", "": "light"} {
		files, err := p.Generate(t.Context(), sdk.PaletteData{ThemeType: mode, Colours: colors})
		if err != nil {
			t.Fatal(err)
		}
		var theme struct {
			Name, Appearance     string
			Vars, Colors, Export map[string]string
		}
		if err := json.Unmarshal(files[filepath.Join(home, "agent", "themes", "tinct.json")], &theme); err != nil {
			t.Fatal(err)
		}
		if theme.Name != "tinct" || theme.Appearance != expected || len(theme.Colors) != 56 || len(theme.Export) != 3 {
			t.Fatalf("unexpected Pi theme: %+v", theme)
		}
		if theme.Colors["toolDiffAdded"] != "success" || theme.Colors["toolDiffRemoved"] != "danger" || theme.Export["pageBg"] != "background" {
			t.Fatal("incorrect diff or export roles")
		}
		for _, group := range []map[string]string{theme.Colors, theme.Export} {
			for token, role := range group {
				if theme.Vars[role] != "#112233" {
					t.Errorf("invalid %s reference to %s", token, role)
				}
			}
		}
	}
}
