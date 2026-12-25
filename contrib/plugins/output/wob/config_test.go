package main

import (
	"path/filepath"
	"testing"
)

func TestRuntimePathsStayInside(t *testing.T) {
	t.Setenv("WOB_RUNTIME_DIR", t.TempDir())
	t.Setenv("WOB_MERGED_CONFIG", defaultConfigName)

	t.Setenv("WOB_PIPE", defaultPipeName)
	paths, err := getRuntimePaths()
	if err != nil || paths.Pipe != filepath.Join(paths.Dir, defaultPipeName) {
		t.Fatalf("default pipe: %v (%v)", paths, err)
	}

	t.Setenv("WOB_PIPE", "sub/"+defaultPipeName)
	if paths, err = getRuntimePaths(); err != nil || paths.Pipe != filepath.Join(paths.Dir, "sub", defaultPipeName) {
		t.Fatalf("nested pipe: %v (%v)", paths, err)
	}

	for _, name := range []string{"../" + defaultPipeName, "../../.bashrc", "sub/../../" + defaultPipeName} {
		t.Setenv("WOB_PIPE", name)
		if _, err := getRuntimePaths(); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}
