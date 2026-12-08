package noctaliagreeter

import (
	"github.com/BurntSushi/toml"
	"github.com/jmylchreest/tinct/internal/colour"
	plugintesting "github.com/jmylchreest/tinct/internal/plugin/output/shared/testing"
	"strings"
	"testing"
)

func TestPaletteGeneration(t *testing.T) {
	plugintesting.TestGeneration(t, New(), []string{"tinct-greeter.toml"})
}

func TestSyncedPalette(t *testing.T) {
	theme := colour.NewThemeData(plugintesting.CreateTestPalette(colour.ThemeLight), "", "", "")
	files, err := New().Generate(theme)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Appearance struct {
			Scheme    string
			ThemeMode string `toml:"theme_mode"`
			Palette   map[string]string
		}
	}
	if err := toml.Unmarshal(files["tinct-greeter.toml"], &config); err != nil {
		t.Fatal(err)
	}
	appearance := config.Appearance
	if appearance.Scheme != "Synced" || appearance.ThemeMode != "light" || len(appearance.Palette) != 16 {
		t.Fatalf("unexpected greeter appearance: %+v", appearance)
	}
	for key := range strings.FieldsSeq("primary on_primary secondary on_secondary tertiary on_tertiary error on_error surface on_surface surface_variant on_surface_variant outline shadow hover on_hover") {
		if appearance.Palette[key] == "" {
			t.Errorf("missing palette colour %s", key)
		}
	}
}
