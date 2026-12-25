package cli

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/jmylchreest/tinct/internal/config"
	"github.com/jmylchreest/tinct/internal/recolour"
)

func TestPalettePipe(t *testing.T) {
	p, _, err := recolour.Parse([]byte("background=#123456\nforeground=#fff\naccent1=#ffeedd\n"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := p.ToJSON()
	for _, v := range []string{string(b), formatPaletteFile(p)} {
		q, _, err := recolour.Parse([]byte(v))
		if err != nil {
			t.Fatal(err)
		}
		if q.Colours["background"].Hex != "#123456" {
			t.Fatal(q.Colours["background"])
		}
	}
}

func TestBothEditions(t *testing.T) {
	p, _, err := recolour.Parse([]byte("background=#181825\nforeground=#eff1f5\naccent1=#fab387"))
	if err != nil {
		t.Fatal(err)
	}
	alt := opposite(p)
	if alt.ThemeType == p.ThemeType || alt.Colours["background"].Hex == p.Colours["background"].Hex {
		t.Fatal("missing alternate")
	}
	tr := treatment{base: recolour.Options{"strength": ".2"}, themes: map[string]recolour.Options{"dark": {"strength": ".3"}}, flags: recolour.Options{"shadow": "off"}}
	if tr.options(p, nil)["strength"] != ".3" || tr.options(alt, nil)["strength"] != ".2" {
		t.Fatal("theme settings")
	}
	opts := tr.options(p, recolour.Options{"strength": "0", "shadow": "1"})
	if opts["strength"] != "0" || opts["shadow"] != "off" {
		t.Fatal(opts)
	}
}

func TestRecolourCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	config.ResetForTesting()
	t.Cleanup(config.ResetForTesting)
	old := globalTheme
	globalTheme = themeTypeAuto
	defer func() { globalTheme = old }()
	path := filepath.Join(dir, "master.png")
	var b bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for i := range im.Pix {
		im.Pix[i] = 255
	}
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	p, _, err := recolour.Parse([]byte("background=#101010\nforeground=#eeeeee"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberWallpaper(path, p); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{Use: "recolour"}
	cmd.Flags().Bool("both", true, "")
	cmd.Flags().Bool("save-masks", true, "")
	cmd.Flags().String("output", "", "")
	cmd.Flags().String("palette", "", "")
	cmd.Flags().Bool("verbose", false, "")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetIn(strings.NewReader("background=#101010\nforeground=#eeeeee\nrecolour.scope=exterior"))
	if err := runRecolour(cmd, nil); err != nil {
		t.Fatal(err)
	}
	files := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(files) != 2 || files[0] == files[1] {
		t.Fatalf("unexpected stdout %q", out.String())
	}
	for _, name := range files {
		if _, err := os.Stat(name); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	cmd.SetIn(strings.NewReader(""))
	if err := runRecolour(cmd, nil); err == nil || out.Len() != 0 {
		t.Fatal("empty pipe must fail without output")
	}
	out.Reset()
	cmd.SetIn(strings.NewReader("background=#101010\nforeground=#eeeeee\nrecolor.scope=exterior"))
	if err := runRecolour(cmd, nil); err != nil {
		t.Fatalf("recolor option prefix: %v", err)
	}
	if files := strings.Split(strings.TrimSpace(out.String()), "\n"); len(files) != 2 {
		t.Fatalf("unexpected stdout %q", out.String())
	}
}

func TestRecolorCommandAlias(t *testing.T) {
	if !recolourCmd.HasAlias("recolor") {
		t.Fatalf("recolour command does not accept the recolor alias: %v", recolourCmd.Aliases)
	}
	// Subcommands are registered by NewRootCmd, which tests do not call, so
	// resolve the alias on a root that only holds this command.
	root := &cobra.Command{Use: "tinct"}
	root.AddCommand(recolourCmd)
	cmd, _, err := root.Find([]string{"recolor"})
	if err != nil || cmd != recolourCmd {
		t.Fatalf("recolor alias resolved to %v (%v)", cmd, err)
	}
}

func TestRecolorGenerateFlag(t *testing.T) {
	cmd := &cobra.Command{Use: "generate"}
	cmd.Flags().Bool("recolour", false, "")
	cmd.Flags().Bool("recolor", false, "")
	if recolourRequested(cmd) || recolourEnabled(cmd) {
		t.Fatal("unset flags must not enable recolouring")
	}
	if err := cmd.Flags().Set("recolor", "true"); err != nil {
		t.Fatal(err)
	}
	if !recolourRequested(cmd) || !recolourEnabled(cmd) {
		t.Fatal("--recolor must behave like --recolour")
	}
}

func TestRecolourSettingsSpellings(t *testing.T) {
	both := &config.Config{Recolour: map[string]any{"enabled": true}, Recolor: map[string]any{"enabled": true}}
	if _, err := recolourSettings(both); err == nil {
		t.Fatal("setting both spellings must fail")
	}
	settings, err := recolourSettings(&config.Config{Recolor: map[string]any{"enabled": true}})
	if err != nil || settings["enabled"] != true {
		t.Fatalf("recolor table: %v (%v)", settings, err)
	}
	settings, err = recolourSettings(&config.Config{Recolour: map[string]any{"enabled": false}})
	if err != nil || settings["enabled"] != false {
		t.Fatalf("recolour table: %v (%v)", settings, err)
	}
}

func TestConfigureShadowBoolean(t *testing.T) {
	cmd := &cobra.Command{Use: "recolour"}
	cmd.Flags().Bool("save-masks", true, "")
	tr := treatment{base: recolour.Options{}, flags: recolour.Options{}, themes: map[string]recolour.Options{darkAppearance: {}, lightAppearance: {}}}
	if err := tr.configure(cmd, map[string]any{"shadow": false, darkAppearance: map[string]any{"contrast": 0.4}}); err != nil {
		t.Fatal(err)
	}
	if tr.base["shadow"] != "off" || tr.themes[darkAppearance]["contrast"] != "0.4" {
		t.Fatalf("base %v, dark %v", tr.base, tr.themes[darkAppearance])
	}
	if err := tr.base.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestFlagsAbsent(t *testing.T) {
	cmd := &cobra.Command{Use: "bare"}
	if flagTrue(cmd, "save-masks") || flagTrue(cmd, "verbose") || recolourEnabled(cmd) {
		t.Fatal("a command without the flags must read as false")
	}
}
