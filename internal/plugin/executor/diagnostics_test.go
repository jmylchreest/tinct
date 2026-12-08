package executor

import (
	"bytes"
	"strings"
	"testing"
)

func TestSuccessfulStdioDiagnosticsRespectVerbose(t *testing.T) {
	for _, verbose := range []bool{false, true} {
		var logs bytes.Buffer
		runner := NewRealProcessRunner()
		e := PluginExecutor{verbose: verbose, processRunner: runner}
		e.SetLogWriter(&logs)
		stdout, _, err := runner.Run(t.Context(), "/bin/sh", []string{"-c", "echo setup >&2; echo '{}'"}, nil)
		if err != nil || string(stdout) != "{}\n" || strings.Contains(logs.String(), "setup") != verbose {
			t.Fatalf("verbose=%t stdout=%q logs=%q err=%v", verbose, stdout, logs.String(), err)
		}
		_, stderr, err := runner.Run(t.Context(), "/bin/sh", []string{"-c", "echo failure >&2; exit 1"}, nil)
		if err == nil || string(stderr) != "failure\n" {
			t.Fatalf("verbose=%t stderr=%q err=%v", verbose, stderr, err)
		}
	}
}
