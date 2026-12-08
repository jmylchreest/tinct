// Package luciole provides an output plugin for Luciole application theming.
package luciole

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

// Plugin implements the output.Plugin interface for Luciole themes.
type Plugin struct {
	outputDir string
	verbose   bool
}

// New creates a new Luciole plugin instance.
func New() *Plugin {
	return &Plugin{}
}

// Name returns the plugin name.
func (p *Plugin) Name() string {
	return "luciole"
}

// Description returns the plugin description.
func (p *Plugin) Description() string {
	return "Luciole file manager palette"
}

// Version returns the plugin version.
func (p *Plugin) Version() string {
	return version.Version
}

// RegisterFlags registers command-line flags for this plugin.
func (p *Plugin) RegisterFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&p.outputDir, "luciole.output-dir", "",
		"Output directory for Luciole theme files (default: ~/.config/luciole)")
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
			Name:        "luciole.output-dir",
			Type:        "string",
			Default:     "~/.config/luciole",
			Description: "Output directory for Luciole theme files",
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
	return pluginconfig.Resolve("luciole", "output_dir", p.outputDir,
		filepath.Join(paths.XDGConfigDir(), "luciole"))
}

// Hooks detects Luciole by its executable or configuration before writing a palette.
func (p *Plugin) Hooks() hooks.Spec {
	config := filepath.Join(paths.XDGConfigDir(), "luciole", "config.toml")
	return hooks.Spec{
		RequiredAny: []hooks.AnyOf{{
			Binaries: []string{"luciole"},
			Dirs:     []string{config},
			Reason:   "Found neither the luciole executable nor " + config,
		}},
	}
}

// sameDirectory also recognises the default destination before it is created.
func sameDirectory(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA == nil && errB == nil && absA == absB {
		return true
	}
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// PreExecute leaves the live palette to Noctalia when its built-in template is active.
func (p *Plugin) PreExecute(ctx context.Context) (skip bool, reason string, err error) {
	if !sameDirectory(p.DefaultOutputDir(), filepath.Join(paths.XDGConfigDir(), "luciole")) {
		return false, "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	enabled, err := exec.CommandContext(ctx, "noctalia", "msg", "config-get", "theme.templates.enable_builtin_templates").Output()
	if err != nil || strings.TrimSpace(string(enabled)) != "true" {
		return false, "", nil
	}
	ids, err := exec.CommandContext(ctx, "noctalia", "msg", "config-get", "theme.templates.builtin_ids").Output()
	var templates []string
	if err == nil && json.Unmarshal(ids, &templates) == nil && slices.Contains(templates, "luciole") {
		return true, "Noctalia Shell manages colors.toml through its Luciole template. Disable Luciole in Noctalia Settings → Templates to let Tinct write this palette", nil
	}
	return false, "", nil
}

func (p *Plugin) Generate(theme *colour.ThemeData) (map[string][]byte, error) {
	return p.GenerateDualTheme(theme, nil)
}

func (p *Plugin) GenerateDualTheme(primary, alternate *colour.ThemeData) (map[string][]byte, error) {
	if primary == nil {
		return nil, fmt.Errorf("primary theme is required")
	}
	loader := tmplloader.New("luciole", templates)
	if p.verbose {
		loader.WithVerbose(true, utils.NewVerboseLogger(os.Stderr))
	}
	src, _, err := loader.Load("colors.toml.tmpl")
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("colors.toml").Funcs(utils.TemplateFuncs()).Parse(string(src))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	data := struct{ Primary, Alternate *colour.ThemeData }{primary, alternate}
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	return map[string][]byte{"colors.toml": buf.Bytes()}, nil
}
