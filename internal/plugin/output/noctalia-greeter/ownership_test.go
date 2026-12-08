package noctaliagreeter

import (
	"github.com/BurntSushi/toml"
	"github.com/jmylchreest/tinct/internal/colour"
	plugintesting "github.com/jmylchreest/tinct/internal/plugin/output/shared/testing"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellOwnership(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	shell := filepath.Join(bin, "noctalia")
	script := `#!/bin/sh
[ "$1 $2" = "msg config-get" ] || exit 1
case "$3" in
    shell.greeter_sync.auto_sync) echo "$ENABLED" ;;
    theme.templates.builtin_ids) echo "$IDS" ;;
    *) exit 1 ;;
esac
`
	p := New()
	check := func(wantSkip bool) {
		t.Helper()
		skip, reason, err := p.PreExecute(t.Context())
		if err != nil || skip != wantSkip || (skip && !strings.Contains(reason, "Auto-Sync Greeter")) {
			t.Fatalf("skip=%t reason=%q err=%v", skip, reason, err)
		}
	}
	check(false) // Shell unavailable.
	if err := os.WriteFile(shell, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IDS", `["luciole"]`)
	t.Setenv("ENABLED", "false")
	check(false)
	t.Setenv("ENABLED", "true")
	check(true)
}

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
