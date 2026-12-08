package main

import (
	"path/filepath"
	"testing"

	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

func TestPlannedFilesMatchGeneration(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	destination := t.TempDir()
	t.Setenv("TINCT_PLUGIN_AWOB_OUTPUT_DIR", destination)
	palette := sdk.PaletteData{ThemeType: "dark", Colours: map[string]sdk.CategorisedColour{}}
	for _, role := range []string{"accent1", "background", "danger", "foreground", "foregroundMuted", "onSurface", "success", "warning"} {
		palette.Colours[role] = sdk.CategorisedColour{Role: role}
	}
	p := &Plugin{}
	check := func(want string) {
		t.Helper()
		m := p.GetMetadata().Metadata
		if m.ResolvedOutputDir != want {
			t.Fatalf("planned directory %q, want %q", m.ResolvedOutputDir, want)
		}
		files, err := p.Generate(t.Context(), palette)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != len(m.GeneratedFiles) {
			t.Fatalf("got %d files, planned %v", len(files), m.GeneratedFiles)
		}
		for _, file := range m.GeneratedFiles {
			if _, ok := files[filepath.Join(want, file)]; !ok {
				t.Fatalf("missing planned file %s", file)
			}
		}
	}
	check(destination)
	if err := p.Configure(sdk.ConfigureRequest{Args: map[string]any{"output-dir": "~/explicit"}}); err != nil {
		t.Fatal(err)
	}
	check(filepath.Join(home, "explicit"))
}
