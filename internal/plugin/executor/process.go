package executor

import (
	"context"
	"errors"
	"io"
	"os/exec"

	"github.com/jmylchreest/tinct/pkg/util/subprocess"
)

// ProcessRunner defines an interface for running external processes.
// This abstraction allows for dependency injection and easier testing.
type ProcessRunner interface {
	// Run executes a command with the given context, arguments, stdin, and returns stdout/stderr.
	Run(ctx context.Context, path string, args []string, stdin io.Reader) (stdout, stderr []byte, err error)
}

// RealProcessRunner implements ProcessRunner using actual os/exec commands.
type RealProcessRunner struct{ logWriter io.Writer }

// Run executes a real external process.
func (r *RealProcessRunner) Run(ctx context.Context, path string, args []string, stdin io.Reader) (stdout, stderr []byte, err error) {
	cmd := subprocess.CommandContext(ctx, path, args...) // #nosec G204 -- path is the plugin binary path from the lock file; exec.CommandContext does not invoke a shell so args cannot cause injection
	cmd.Env = pluginEnv()
	cmd.Stdin = stdin
	if r.logWriter != nil {
		var tail diagnosticTail
		cmd.Stderr = io.MultiWriter(&tail, r.logWriter)
		stdout, err = cmd.Output()
		return stdout, tail, err
	}

	stdout, err = cmd.Output()
	if err != nil {
		// Output() returns stderr in the error if it's an ExitError
		exitErr := &exec.ExitError{}
		if errors.As(err, &exitErr) {
			return stdout, exitErr.Stderr, err
		}
		return stdout, nil, err
	}

	return stdout, nil, nil
}

// NewRealProcessRunner creates a new real process runner.
func NewRealProcessRunner() *RealProcessRunner {
	return &RealProcessRunner{}
}

// Keep the end of stderr for errors while streaming the complete verbose log.
const diagnosticTailLimit = 32 << 10

type diagnosticTail []byte

func (t *diagnosticTail) Write(p []byte) (int, error) {
	n := len(p)
	if n >= diagnosticTailLimit {
		*t = append((*t)[:0], p[n-diagnosticTailLimit:]...)
		return n, nil
	}
	if extra := len(*t) + n - diagnosticTailLimit; extra > 0 {
		copy(*t, (*t)[extra:])
		*t = (*t)[:len(*t)-extra]
	}
	*t = append(*t, p...)
	return n, nil
}
