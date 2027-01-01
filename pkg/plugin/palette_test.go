package plugin

import (
	"testing"

	"github.com/jmylchreest/tinct/pkg/colour"
)

func TestPaletteDataThemeData(t *testing.T) {
	c := CategorisedColour{RGB: RGBColour{R: 17, G: 34, B: 51}, Index: 7, Role: "foreground"}
	for input, want := range map[string]string{"dark": "dark", "light": "light", "": "light", "unknown": "light", "auto": "light"} {
		data := PaletteData{ThemeType: input, Colours: map[string]CategorisedColour{"background": c}, AllColours: []CategorisedColour{c}}
		strict, err := data.ThemeData()
		if input == "dark" || input == "light" {
			if err != nil || strict == nil || strict.ThemeTypeString() != input {
				t.Fatalf("strict mode %q: theme=%v err=%v", input, strict, err)
			}
		} else if err == nil || strict != nil {
			t.Fatalf("strict conversion accepted %q", input)
		}
		theme, err := data.WithDefaultTheme(colour.ThemeLight).ThemeData()
		if err != nil {
			t.Fatal(err)
		}
		if got := theme.ThemeTypeString(); got != want {
			t.Errorf("mode %q resolved to %q, want %q", input, got, want)
		}
		named := theme.Get(colour.RoleBackground)
		if named.Hex() != "#112233" || named.Role() != colour.RoleBackground || named.Index() != 7 {
			t.Errorf("invalid named colour: %+v", named)
		}
		indexed, ok := theme.GetByIndex(0)
		if !ok || indexed.Role() != colour.RoleForeground || indexed.Hex() != named.Hex() || indexed.Index() != 7 {
			t.Errorf("invalid indexed colour: %+v", indexed)
		}
	}
}

func TestWithDefaultTheme(t *testing.T) {
	data := PaletteData{ThemeType: "auto", AlternateTheme: &AlternateThemeData{ThemeType: ""}}
	resolved := data.WithDefaultTheme(colour.ThemeDark)
	if resolved.ThemeType != "dark" || resolved.AlternateTheme.ThemeType != "dark" {
		t.Fatal("dark fallback missing")
	}
	if data.ThemeType != "auto" || data.AlternateTheme.ThemeType != "" {
		t.Fatal("default changed source palette")
	}
	if _, err := data.WithDefaultTheme(colour.ThemeType(99)).ThemeData(); err == nil {
		t.Fatal("invalid fallback accepted")
	}
	data.ThemeType = "light"
	data.AlternateTheme.ThemeType = "light"
	got := data.WithDefaultTheme(colour.ThemeDark)
	if got.ThemeType != "light" || got.AlternateTheme.ThemeType != "light" {
		t.Fatal("explicit light choice changed")
	}
}
