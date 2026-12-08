package luciole

import (
	"github.com/BurntSushi/toml"
	"github.com/jmylchreest/tinct/internal/colour"
	plugintesting "github.com/jmylchreest/tinct/internal/plugin/output/shared/testing"
	"maps"
	"testing"
)

func TestPaletteGeneration(t *testing.T) {
	plugintesting.TestGeneration(t, New(), []string{"colors.toml"})
}

func TestDualPaletteLightPrimary(t *testing.T) {
	light := colour.NewThemeData(plugintesting.CreateTestPalette(colour.ThemeLight), "", "", "")
	dark := colour.NewThemeData(plugintesting.CreateTestPalette(colour.ThemeDark), "", "", "")
	files, err := New().GenerateDualTheme(light, dark)
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string]map[string]string
	if err := toml.Unmarshal(files["colors.toml"], &tables); err != nil {
		t.Fatal(err)
	}
	if len(tables) != 3 || len(tables["dark"]) != 28 || len(tables["light"]) != 28 || !maps.Equal(tables["colors"], tables["light"]) {
		t.Fatalf("unexpected Luciole palette tables: %v", tables)
	}
	for name, theme := range map[string]*colour.ThemeData{"dark": dark, "light": light} {
		if got, want := tables[name]["surface"], theme.Get("surface").Hex(); got != want {
			t.Errorf("%s.surface = %q, want %q", name, got, want)
		}
	}
}
