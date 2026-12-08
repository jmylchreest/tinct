// Package qt5 provides an output plugin for Qt5 application theming via qt5ct.
package qt5

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/plugin/output"
	kdedbus "github.com/jmylchreest/tinct/internal/plugin/output/shared/dbus_kde"
	"github.com/jmylchreest/tinct/internal/plugin/output/shared/utils"
	tmplloader "github.com/jmylchreest/tinct/internal/plugin/output/template"
	"github.com/jmylchreest/tinct/internal/pluginconfig"
	"github.com/jmylchreest/tinct/internal/version"
	"github.com/jmylchreest/tinct/pkg/plugin/hooks"
	"github.com/jmylchreest/tinct/pkg/plugin/paths"
)

//go:embed *.tmpl
var templates embed.FS

// Plugin implements the output.Plugin interface for Qt5 themes via qt5ct.
type Plugin struct {
	utils.DiagnosticOutput
	outputDir string
	verbose   bool
}

// New creates a new Qt5 plugin instance.
func New() *Plugin {
	return &Plugin{}
}

// Name returns the plugin name.
func (p *Plugin) Name() string {
	return "qt5"
}

// Description returns the plugin description.
func (p *Plugin) Description() string {
	return "Qt5 application theme (via qt5ct configuration tool)"
}

// Version returns the plugin version.
func (p *Plugin) Version() string {
	return version.Version
}

// RegisterFlags registers command-line flags for this plugin.
func (p *Plugin) RegisterFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&p.outputDir, "qt5.output-dir", "",
		"Output directory for Qt5 color scheme files (default: ~/.config/qt5ct/colors)")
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
			Name:        "qt5.output-dir",
			Type:        "string",
			Default:     "~/.config/qt5ct/colors",
			Description: "Output directory for Qt5 color scheme files",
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
	return pluginconfig.Resolve("qt5", "output_dir", p.outputDir,
		filepath.Join(paths.XDGConfigDir(), "qt5ct", "colors"))
}

// PreExecute is a no-op — detection is declared in Hooks().
func (p *Plugin) PreExecute(_ context.Context) (skip bool, reason string, err error) {
	return false, "", nil
}

// Hooks declares qt5's detection. A single-entry AnyOf group is used
// rather than RequiredDirs so the skip carries the install hint: the
// generic "required directory does not exist" tells a user what is
// missing but not what to do about it.
func (p *Plugin) Hooks() hooks.Spec {
	qt5ctConfigDir := filepath.Join(paths.XDGConfigDir(), "qt5ct")
	return hooks.Spec{
		RequiredAny: []hooks.AnyOf{{
			Dirs: []string{qt5ctConfigDir},
			Reason: fmt.Sprintf("qt5ct config directory does not exist (%s).\n"+
				"Install qt5ct first:\n"+
				"Arch/CachyOS: sudo pacman -S qt5ct\n"+
				"Then set: export QT_QPA_PLATFORMTHEME=qt5ct", qt5ctConfigDir),
		}},
	}
}

// Generate creates the Qt5 color scheme file.
func (p *Plugin) Generate(themeData *colour.ThemeData) (map[string][]byte, error) {
	if themeData == nil {
		return nil, fmt.Errorf("theme data cannot be nil")
	}

	files := make(map[string][]byte)

	// Generate the Qt5 color scheme file
	confContent, err := p.generateColorScheme(themeData)
	if err != nil {
		return nil, fmt.Errorf("failed to generate Qt5 color scheme: %w", err)
	}
	files["tinct.conf"] = confContent

	return files, nil
}

// generateColorScheme generates the Qt5 color scheme content.
func (p *Plugin) generateColorScheme(themeData *colour.ThemeData) ([]byte, error) {
	loader := tmplloader.New("qt5", templates)
	if p.verbose {
		loader.WithVerbose(true, utils.NewVerboseLogger(p.LogWriter()))
	}

	tmplContent, _, err := loader.Load("tinct.conf.tmpl")
	if err != nil {
		return nil, fmt.Errorf("failed to load template: %w", err)
	}

	tmpl, err := template.New("qt5").
		Funcs(utils.TemplateFuncs()).
		Parse(string(tmplContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, themeData); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// PostExecute provides instructions for configuring Qt5 and attempts live reload via D-Bus.
func (p *Plugin) PostExecute(ctx context.Context, execCtx output.ExecutionContext, _ []string) error {
	if execCtx.DryRun {
		return nil
	}

	// Try to trigger live Qt theme reload via KDE D-Bus (if on KDE Plasma)
	reloaded, err := kdedbus.ReloadTheme(ctx)
	if err != nil && p.verbose {
		fmt.Fprintf(p.LogWriter(), "   Note: D-Bus theme reload failed: %v\n", err)
	} else if reloaded && p.verbose {
		fmt.Fprintf(p.LogWriter(), "   Qt5 theme reload triggered via D-Bus (KDE Plasma running apps should update)\n")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	qt5ctConfigPath := filepath.Join(home, ".config", "qt5ct", "qt5ct.conf")

	// Check if qt5ct.conf exists and uses the tinct color scheme
	content, err := os.ReadFile(qt5ctConfigPath) // #nosec G304 -- Standard config path
	alreadyConfigured := false
	if err == nil {
		// Check if custom palette is set and points to tinct
		alreadyConfigured = bytes.Contains(content, []byte("color_scheme_path=")) &&
			bytes.Contains(content, []byte("tinct.conf"))
	}

	if !alreadyConfigured {
		fmt.Fprintf(p.LogWriter(), "\n")
		fmt.Fprintf(p.LogWriter(), "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Fprintf(p.LogWriter(), "  Qt5 Theme Configuration Required\n")
		fmt.Fprintf(p.LogWriter(), "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Fprintf(p.LogWriter(), "\n")
		fmt.Fprintf(p.LogWriter(), "To apply the tinct color scheme to Qt5 applications:\n")
		fmt.Fprintf(p.LogWriter(), "\n")
		fmt.Fprintf(p.LogWriter(), "1. Ensure QT_QPA_PLATFORMTHEME is set:\n")
		fmt.Fprintf(p.LogWriter(), "   export QT_QPA_PLATFORMTHEME=qt5ct\n")
		fmt.Fprintf(p.LogWriter(), "\n")
		fmt.Fprintf(p.LogWriter(), "2. Run qt5ct and select the 'tinct' color scheme:\n")
		fmt.Fprintf(p.LogWriter(), "   qt5ct\n")
		fmt.Fprintf(p.LogWriter(), "   → Appearance → Color scheme → Custom → tinct\n")
		fmt.Fprintf(p.LogWriter(), "\n")
		fmt.Fprintf(p.LogWriter(), "Changes will apply to Qt5 applications after restart.\n")
		fmt.Fprintf(p.LogWriter(), "\n")
	} else if p.verbose {
		fmt.Fprintf(p.LogWriter(), "   Qt5 color scheme: OK (tinct.conf configured)\n")
	}

	return nil
}
