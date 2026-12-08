// Package noctaliagreeter provides an output plugin for Noctalia Greeter application theming.
package noctaliagreeter

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/cobra"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/plugin/output"
	"github.com/jmylchreest/tinct/internal/plugin/output/shared/utils"
	tmplloader "github.com/jmylchreest/tinct/internal/plugin/output/template"
	"github.com/jmylchreest/tinct/internal/pluginconfig"
	"github.com/jmylchreest/tinct/internal/version"
	"github.com/jmylchreest/tinct/pkg/plugin/hooks"
	"github.com/jmylchreest/tinct/pkg/plugin/paths"
)

//go:embed *.tmpl
var templates embed.FS

// Plugin implements the output.Plugin interface for Noctalia Greeter themes.
type Plugin struct {
	outputDir string
	verbose   bool
}

// New creates a new Noctalia Greeter plugin instance.
func New() *Plugin {
	return &Plugin{}
}

// Name returns the plugin name.
func (p *Plugin) Name() string {
	return "noctalia-greeter"
}

// Description returns the plugin description.
func (p *Plugin) Description() string {
	return "Noctalia Greeter login palette"
}

// Version returns the plugin version.
func (p *Plugin) Version() string {
	return version.Version
}

// RegisterFlags registers command-line flags for this plugin.
func (p *Plugin) RegisterFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&p.outputDir, "noctalia-greeter.output-dir", "",
		"Output directory for Noctalia Greeter theme files (default: ~/.config/tinct/noctalia-greeter)")
}

// SetVerbose enables verbose output.
func (p *Plugin) SetVerbose(verbose bool) {
	p.verbose = verbose
}

// GetEmbeddedFS returns the embedded filesystem containing templates.
func (p *Plugin) GetEmbeddedFS() any {
	return templates
}

// GetFlagHelp returns help text for plugin flags.
func (p *Plugin) GetFlagHelp() []output.FlagHelp {
	return []output.FlagHelp{
		{
			Name:        "noctalia-greeter.output-dir",
			Type:        "string",
			Default:     "~/.config/tinct/noctalia-greeter",
			Description: "Output directory for Noctalia Greeter theme files",
			Required:    false,
		},
	}
}

// Validate validates the plugin configuration.
func (p *Plugin) Validate() error {
	return nil
}

// DefaultOutputDir returns the default output directory.
func (p *Plugin) DefaultOutputDir() string {
	return pluginconfig.Resolve("noctalia-greeter", "output_dir", p.outputDir,
		filepath.Join(paths.XDGConfigDir(), "tinct", "noctalia-greeter"))
}

// PreExecute defers to the running shell when it manages greeter appearance.
func (p *Plugin) PreExecute(ctx context.Context) (skip bool, reason string, err error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	enabled, err := exec.CommandContext(ctx, "noctalia", "msg", "config-get", "shell.greeter_sync.auto_sync").Output()
	if err == nil && strings.TrimSpace(string(enabled)) == "true" {
		return true, "Noctalia Shell manages the login screen. Disable Auto-Sync Greeter in Noctalia Settings → Security → Noctalia Greeter to generate a standalone palette", nil
	}
	return false, "", nil
}

// Hooks detects the installed greeter, or allows an explicit export for another machine.
func (p *Plugin) Hooks() hooks.Spec {
	if pluginconfig.Resolve("noctalia-greeter", "output_dir", p.outputDir, "") != "" {
		return hooks.Spec{}
	}
	return hooks.Spec{RequiredAny: []hooks.AnyOf{{
		Binaries: []string{"noctalia-greeter"},
		Dirs:     []string{"/var/lib/noctalia-greeter/greeter.toml"},
		Reason:   "Noctalia Greeter was not detected. Set --noctalia-greeter.output-dir to export a palette for another machine",
	}}}
}

func (p *Plugin) Generate(theme *colour.ThemeData) (map[string][]byte, error) {
	if theme == nil {
		return nil, fmt.Errorf("primary theme is required")
	}
	loader := tmplloader.New("noctalia-greeter", templates)
	if p.verbose {
		loader.WithVerbose(true, utils.NewVerboseLogger(os.Stderr))
	}
	src, _, err := loader.Load("tinct-greeter.toml.tmpl")
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("tinct-greeter.toml").Funcs(utils.TemplateFuncs()).Parse(string(src))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer

	if err := tmpl.Execute(&buf, theme); err != nil {
		return nil, err
	}
	return map[string][]byte{"tinct-greeter.toml": buf.Bytes()}, nil
}
