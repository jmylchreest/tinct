package main

import (
	"embed"

	"github.com/jmylchreest/tinct/pkg/plugin/jsontheme"
)

//go:embed templates/*.tmpl
var templates embed.FS

var (
	Version = "0.1.0"
	Commit  = "unknown"
	Date    = "unknown"
)

func newPlugin() *jsontheme.Plugin {
	return &jsontheme.Plugin{
		Name:          "claude-code",
		App:           "Claude Code",
		Binary:        "claude",
		Version:       Version,
		ConfigEnv:     "CLAUDE_CONFIG_DIR",
		DefaultConfig: "~/.claude",
		FS:            templates,
	}
}

func main() { newPlugin().Main(Commit, Date) }
