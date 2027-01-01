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
		Name:          "pi",
		App:           "Pi",
		Binary:        "pi",
		Version:       Version,
		ConfigEnv:     "PI_CODING_AGENT_DIR",
		DefaultConfig: "~/.pi/agent",
		FS:            templates,
	}
}

func main() { newPlugin().Main(Commit, Date) }
