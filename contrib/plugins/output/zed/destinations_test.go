package main

import (
	sdk "github.com/jmylchreest/tinct/pkg/plugin"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMetadataMatchesWrittenDestinations(t *testing.T) {
	home := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	for _, root := range []string{filepath.Join(home, ".config", "zed"), filepath.Join(home, ".var", "app", "dev.zed.Zed", "config", "zed")} {
		if err := os.MkdirAll(root, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	p := &Plugin{}
	check := func(want int) {
		t.Helper()
		dirs := p.GetMetadata().Metadata.ResolvedOutputDirs
		files, err := p.writeThemeFiles(nil)
		if err != nil || len(dirs) != want || len(files) != want {
			t.Fatalf("dirs=%v files=%v err=%v", dirs, files, err)
		}
		for file := range files {
			if !slices.Contains(dirs, filepath.Dir(file)) {
				t.Fatalf("unplanned file %s", file)
			}
		}
	}
	check(2)
	if err := p.Configure(sdk.ConfigureRequest{Args: map[string]any{"output-dir": t.TempDir()}}); err != nil {
		t.Fatal(err)
	}
	check(1)
}
