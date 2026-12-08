package executor

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"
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

func TestStreamDiagnosticsBeforeExit(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	stdin, ack := io.Pipe()
	defer stdin.Close()
	defer ack.Close()
	logs, writer := io.Pipe()
	defer logs.Close()
	done := make(chan error, 1)
	go func() {
		runner := RealProcessRunner{logWriter: writer}
		_, _, err := runner.Run(ctx, "/bin/sh", []string{"-c", "echo ready >&2; read -r reply"}, stdin)
		writer.Close()
		done <- err
	}()
	// The subprocess waits for acknowledgement, so buffering until exit would deadlock.
	go func() { <-ctx.Done(); ack.Close() }()
	buf := make([]byte, len("ready\n"))
	if _, err := io.ReadFull(logs, buf); err != nil || string(buf) != "ready\n" {
		t.Fatalf("before exit: %q, %v", buf, err)
	}
	if _, err := io.WriteString(ack, "done\n"); err != nil {
		t.Fatal(err)
	}
	ack.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestDiagnosticTail(t *testing.T) {
	var tail diagnosticTail
	chunk := bytes.Repeat([]byte{'x'}, diagnosticTailLimit+100)
	for _, p := range [][]byte{chunk, []byte("error")} {
		if n, err := tail.Write(p); n != len(p) || err != nil {
			t.Fatalf("write = %d, %v", n, err)
		}
	}
	if len(tail) != diagnosticTailLimit || !bytes.HasSuffix(tail, []byte("error")) {
		t.Fatalf("unexpected diagnostic tail, size %d", len(tail))
	}
}
