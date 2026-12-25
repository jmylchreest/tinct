package hooks

import (
	"context"
	"fmt"

	"github.com/jmylchreest/tinct/pkg/util/subprocess"
)

// runReloadVerb dispatches a ReloadSpec to its verb implementation. An
// empty Verb is treated as VerbExec, so plugins can write
// {Args: ["dunstctl", "reload"]} without spelling out the verb.
//
// pluginName is forwarded to the verb runners so verbose-mode messages
// carry the same "   <plugin>: ..." prefix as the rest of the runner.
func runReloadVerb(ctx context.Context, r ReloadSpec, hctx Context) {
	switch r.Verb {
	case VerbExec, "":
		runExecVerb(ctx, r.Args, hctx)
	case VerbSignal:
		runSignalVerb(r.Args, hctx)
	default:
		if hctx.Verbose {
			fmt.Fprintf(hctx.logOutput(), "%swarning: unknown reload verb %q\n", hctx.logPrefix(), r.Verb)
		}
	}
}

func runExecVerb(ctx context.Context, args []string, hctx Context) {
	if len(args) == 0 {
		if hctx.Verbose {
			fmt.Fprintf(hctx.logOutput(), "%swarning: exec verb requires at least one argument\n", hctx.logPrefix())
		}
		return
	}
	cmd := subprocess.CommandContext(ctx, args[0], args[1:]...) // #nosec G602 -- the empty slice returned above
	if err := cmd.Run(); err != nil && hctx.Verbose {
		fmt.Fprintf(hctx.logOutput(), "%swarning: %s failed: %v\n", hctx.logPrefix(), args[0], err) // #nosec G602 -- the empty slice returned above
	}
}
