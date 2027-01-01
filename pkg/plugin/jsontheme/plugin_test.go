package jsontheme

import (
	"os"
	"path/filepath"
	"testing"

	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

func TestDestinations(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", "")
	t.Setenv("TEST_AGENT_DIR", "")
	t.Setenv("TINCT_PLUGIN_TEST_AGENT_OUTPUT_DIR", "")
	p := &Plugin{Name: "test-agent", Binary: "test-agent", ConfigEnv: "TEST_AGENT_DIR", DefaultConfig: "~/.test-agent"}
	if dirs := p.GetMetadata().Metadata.ResolvedOutputDirs; len(dirs) != 1 || dirs[0] != filepath.Join(home, ".test-agent", "themes") {
		t.Fatal(dirs)
	}
	if skip, _, err := p.PreExecute(t.Context()); !skip || err != nil {
		t.Fatalf("missing client: skip=%v err=%v", skip, err)
	}
	t.Setenv("TEST_AGENT_DIR", "~/custom")
	if err := os.Mkdir(filepath.Join(home, "custom"), 0o700); err != nil {
		t.Fatal(err)
	}
	if skip, _, err := p.PreExecute(t.Context()); skip || err != nil {
		t.Fatalf("configured client: skip=%v err=%v", skip, err)
	}
	if dirs := p.GetMetadata().Metadata.ResolvedOutputDirs; len(dirs) != 1 || dirs[0] != filepath.Join(home, "custom", "themes") {
		t.Fatal(dirs)
	}
	t.Setenv("TEST_AGENT_DIR", "")
	t.Setenv("TINCT_PLUGIN_TEST_AGENT_OUTPUT_DIR", "from-env")
	if err := p.Configure(sdk.ConfigureRequest{Args: map[string]any{"output-dir": "from-flag"}}); err != nil {
		t.Fatal(err)
	}
	if p.override() != "from-flag" {
		t.Fatal(p.override())
	}
	if err := p.Configure(sdk.ConfigureRequest{}); err != nil {
		t.Fatal(err)
	}
	if p.override() != "from-env" {
		t.Fatal(p.override())
	}
	if skip, _, err := p.PreExecute(t.Context()); skip || err != nil {
		t.Fatalf("explicit export: skip=%v err=%v", skip, err)
	}
}

func TestInvalidOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".config", "tinct", "templates", "test-agent", "templates")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tinct.json.tmpl"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &Plugin{Name: "test-agent", outputDir: home}
	if files, err := p.Generate(t.Context(), sdk.PaletteData{ThemeType: "dark"}); err == nil || files != nil {
		t.Fatal("invalid JSON should never replace a theme")
	}
}
