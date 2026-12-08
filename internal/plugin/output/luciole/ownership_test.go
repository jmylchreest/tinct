package luciole

import (
	"github.com/BurntSushi/toml"
	"github.com/jmylchreest/tinct/internal/colour"
	plugintesting "github.com/jmylchreest/tinct/internal/plugin/output/shared/testing"
	"maps"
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
    theme.templates.enable_builtin_templates) echo "$ENABLED" ;;
    theme.templates.builtin_ids) echo "$IDS" ;;
    *) exit 1 ;;
esac
`
	p := New()
	check := func(wantSkip bool) {
		t.Helper()
		skip, reason, err := p.PreExecute(t.Context())
		if err != nil || skip != wantSkip || (skip && !strings.Contains(reason, "Templates")) {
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
	t.Setenv("IDS", `["luciole-extra"]`)
	check(false)
	t.Setenv("IDS", `["luciole"]`)
	liveDir := p.DefaultOutputDir()
	if err := os.MkdirAll(liveDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(liveDir))
	p.outputDir = "luciole"
	check(true)
	p.outputDir = filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(liveDir, p.outputDir); err != nil {
		t.Fatal(err)
	}
	check(true)
	p.outputDir = t.TempDir()
	check(false)
}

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
