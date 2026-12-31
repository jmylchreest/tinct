package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"text/template"

	"github.com/jmylchreest/tinct/pkg/colour"
	tinctplugin "github.com/jmylchreest/tinct/pkg/plugin"
	"github.com/jmylchreest/tinct/pkg/plugin/paths"
	tincttemplate "github.com/jmylchreest/tinct/pkg/template"
)

//go:embed templates/*.tmpl
var templatesFS embed.FS

const (
	themeTypeDark  = "dark"
	themeTypeLight = "light"

	// themeFileName is the primary theme in both terminal formats.
	themeFileName = "tinct.json"
)

// Plugin implements the tinct OutputPlugin interface for OpenCode themes.
type Plugin struct {
	version   string
	commit    string
	date      string
	outputDir string

	// format and desktop hold the raw flag values: "", "auto", "v1" or "v2" for
	// the terminal format and "", "auto", "on" or "off" for the Desktop file.
	// They are resolved on every run so a client upgraded since the last run is
	// picked up without any extra configuration.
	format        string
	desktop       string
	disableReload bool
	dryRun        bool
}

func (p *Plugin) outputDirs(fallback bool) ([]string, error) {
	if p.outputDir != "" {
		return []string{p.outputDir}, nil
	}
	dirs, err := paths.EditorThemeDirs("opencode", fallback)
	if err != nil {
		return nil, err
	}
	// The Flatpak sandbox cannot see the native themes directory, so an
	// installed Flatpak gets its own copy.
	if dir := flatpakThemesDir(); dir != "" && !slices.Contains(dirs, dir) {
		dirs = append(dirs, dir)
	}
	return dirs, nil
}

func (p *Plugin) Configure(req tinctplugin.ConfigureRequest) error {
	p.dryRun = req.DryRun
	if dir, ok := req.Args["output-dir"].(string); ok {
		p.outputDir = dir
	}
	if p.outputDir == "~" || strings.HasPrefix(p.outputDir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		p.outputDir = filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(p.outputDir, "~"), "/"))
	}

	if raw, ok := req.Args["format"]; ok {
		value, err := flagString(raw)
		if err != nil {
			return fmt.Errorf("--opencode.format: %w", err)
		}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "", "auto":
			p.format = "auto"
		case "v1", "v2":
			p.format = strings.ToLower(strings.TrimSpace(value))
		default:
			return fmt.Errorf("--opencode.format: expected auto, v1 or v2, got %q", value)
		}
	}

	if raw, ok := req.Args["reload"]; ok {
		enabled, err := strconv.ParseBool(fmt.Sprint(raw))
		if err != nil {
			return fmt.Errorf("--opencode.reload: %w", err)
		}
		p.disableReload = !enabled
	}

	if raw, ok := req.Args["desktop"]; ok {
		value, err := flagString(raw)
		if err != nil {
			return fmt.Errorf("--opencode.desktop: %w", err)
		}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "", "auto":
			p.desktop = "auto"
		case "on", "true", "yes", "1":
			p.desktop = "on"
		case "off", "false", "no", "0":
			p.desktop = "off"
		default:
			return fmt.Errorf("--opencode.desktop: expected auto, on or off, got %q", value)
		}
	}

	return nil
}

// flagString accepts the string and boolean forms a host may pass for a plugin
// flag, so a flag works whether the host parses it as a string or a switch.
func flagString(raw any) (string, error) {
	switch v := raw.(type) {
	case string:
		return v, nil
	case bool:
		if v {
			return "on", nil
		}
		return "off", nil
	default:
		return "", fmt.Errorf("expected a string, got %T", raw)
	}
}

// Generate writes the themes the installed OpenCode clients can read. The V1
// template is always rendered first: it is the single place that maps tinct's
// roles onto OpenCode tokens, and both the V2 and the Desktop theme are derived
// from its output, so a custom template override carries over to every format.
func (p *Plugin) Generate(ctx context.Context, palette tinctplugin.PaletteData) (map[string][]byte, error) {
	// Load and parse template.
	tmpl, err := p.loadTemplate(palette.Verbose)
	if err != nil {
		return nil, err
	}

	primary, err := renderTheme(tmpl, palette)
	if err != nil {
		return nil, err
	}

	var alternate []byte
	alternateType := ""
	if palette.AlternateTheme != nil {
		if palette.Verbose {
			fmt.Fprintf(os.Stderr, "   Generating dual-theme (light + dark)\n")
		}

		alternatePaletteData := tinctplugin.PaletteData{
			Colours:    palette.AlternateTheme.Colours,
			AllColours: palette.AlternateTheme.AllColours,
			ThemeType:  palette.AlternateTheme.ThemeType,
			Verbose:    palette.Verbose,
		}
		if alternate, err = renderTheme(tmpl, alternatePaletteData); err != nil {
			return nil, fmt.Errorf("failed to generate alternate theme: %w", err)
		}
		alternateType = palette.AlternateTheme.ThemeType
	}

	format, formatReason, err := resolveTerminalFormat(ctx, p.format)
	if err != nil {
		return nil, err
	}
	desktop, desktopReason := resolveDesktop(p.desktop)
	if palette.Verbose {
		fmt.Fprintf(os.Stderr, "   Terminal theme format: %s (%s)\n", format, formatReason)
		fmt.Fprintf(os.Stderr, "   Desktop theme: %t (%s)\n", desktop, desktopReason)
	}

	files := make(map[string][]byte)

	switch format {
	case formatV1:
		// V1 has no single file that carries both appearances, so the alternate
		// palette is written as a second theme the user can switch to.
		primaryFiles, err := p.writeThemeFiles(primary)
		if err != nil {
			return nil, err
		}
		maps.Copy(files, primaryFiles)

		if alternate != nil {
			altSuffix := themeTypeLight
			if alternateType == themeTypeDark {
				altSuffix = themeTypeDark
			}
			altFiles, err := p.writeThemeFilesWithName(alternate, fmt.Sprintf("tinct-%s.json", altSuffix))
			if err != nil {
				return nil, err
			}
			maps.Copy(files, altFiles)
		}
	case formatV2:
		theme, err := buildV2Theme(primary, alternate, palette.ThemeType, alternateType)
		if err != nil {
			return nil, err
		}
		content, err := marshalTheme(theme)
		if err != nil {
			return nil, err
		}
		// V2 carries both appearances in one file, so the alternate palette
		// never needs a second theme.
		v2Files, err := p.writeThemeFilesWithName(content, themeFileName)
		if err != nil {
			return nil, err
		}
		maps.Copy(files, v2Files)
	}

	if desktop {
		theme, err := buildDesktopThemeFile(primary, alternate, palette.ThemeType, alternateType)
		if err != nil {
			return nil, err
		}
		content, err := marshalTheme(theme)
		if err != nil {
			return nil, err
		}
		desktopFiles, err := p.writeThemeFilesWithName(content, desktopThemeFile)
		if err != nil {
			return nil, err
		}
		maps.Copy(files, desktopFiles)
	}

	p.noteLeftoverFiles(palette.Verbose, files)

	return files, nil
}

// knownThemeFiles are every file name this plugin can write.
var knownThemeFiles = []string{themeFileName, "tinct-dark.json", "tinct-light.json", desktopThemeFile}

// noteLeftoverFiles reports theme files an earlier run wrote in a different
// format. The plugin only writes, so switching formats leaves the old files in
// place and the clients keep listing them.
func (p *Plugin) noteLeftoverFiles(verbose bool, written map[string][]byte) {
	if !verbose {
		return
	}
	dirs, err := p.outputDirs(true)
	if err != nil {
		return
	}
	for _, dir := range dirs {
		for _, name := range knownThemeFiles {
			path := filepath.Join(dir, name)
			if _, ok := written[path]; ok {
				continue
			}
			if _, err := os.Stat(path); err == nil {
				fmt.Fprintf(os.Stderr, "   Note: %s was written by an earlier run in another format; remove it if you no longer want it listed\n", path)
			}
		}
	}
}

// renderTheme executes the V1 template for one palette.
func renderTheme(tmpl *template.Template, palette tinctplugin.PaletteData) ([]byte, error) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, convertPaletteDataToThemeData(palette)); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}
	return buf.Bytes(), nil
}

// resolveModePair resolves the light and dark token sets from the rendered V1
// themes. With a single palette both modes resolve from the same document,
// which is what makes the V2 output collapse to one mode.
func resolveModePair(primary, alternate []byte, primaryType, alternateType string) (light, dark *v1Resolved, err error) {
	primaryDoc, err := parseV1Theme(primary)
	if err != nil {
		return nil, nil, err
	}

	lightDoc, darkDoc := primaryDoc, primaryDoc
	if alternate != nil {
		alternateDoc, err := parseV1Theme(alternate)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case alternateType == themeTypeLight:
			lightDoc = alternateDoc
		case alternateType == themeTypeDark:
			darkDoc = alternateDoc
		case primaryType == themeTypeDark:
			lightDoc = alternateDoc
		default:
			darkDoc = alternateDoc
		}
	}

	if light, err = resolveV1(lightDoc, themeTypeLight); err != nil {
		return nil, nil, err
	}
	if dark, err = resolveV1(darkDoc, themeTypeDark); err != nil {
		return nil, nil, err
	}
	return light, dark, nil
}

func buildV2Theme(primary, alternate []byte, primaryType, alternateType string) (*v2Theme, error) {
	light, dark, err := resolveModePair(primary, alternate, primaryType, alternateType)
	if err != nil {
		return nil, err
	}
	return convertV2(light, dark)
}

func buildDesktopThemeFile(primary, alternate []byte, primaryType, alternateType string) (*desktopTheme, error) {
	light, dark, err := resolveModePair(primary, alternate, primaryType, alternateType)
	if err != nil {
		return nil, err
	}
	if alternate == nil {
		// The Desktop app requires both variants, so the appearance tinct did
		// not generate is derived from the one it did.
		if primaryType == themeTypeLight {
			dark = desktopCounterpart(light)
		} else {
			light = desktopCounterpart(dark)
		}
	}
	return buildDesktopTheme(light, dark)
}

func marshalTheme(theme any) ([]byte, error) {
	data, err := json.MarshalIndent(theme, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to encode theme: %w", err)
	}
	return append(data, '\n'), nil
}

// loadTemplate loads and parses the OpenCode theme template.
func (p *Plugin) loadTemplate(verbose bool) (*template.Template, error) {
	loader := tincttemplate.New("opencode", templatesFS)
	if verbose {
		loader.WithVerbose(true, &stdLogger{})
	}

	tmplContent, fromCustom, err := loader.Load("templates/theme.json.tmpl")
	if err != nil {
		return nil, fmt.Errorf("failed to load template: %w", err)
	}

	if verbose {
		if fromCustom {
			fmt.Fprintf(os.Stderr, "   Template source: custom (%s)\n", loader.CustomPath("templates/theme.json.tmpl"))
		} else {
			fmt.Fprintf(os.Stderr, "   Template source: embedded\n")
		}
	}

	tmpl, err := template.New("theme").
		Funcs(tincttemplate.TemplateFuncs()).
		Parse(string(tmplContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	return tmpl, nil
}

// writeThemeFiles writes theme content to all appropriate output directories.
func (p *Plugin) writeThemeFiles(content []byte) (map[string][]byte, error) {
	return p.writeThemeFilesWithName(content, "tinct.json")
}

// writeThemeFilesWithName writes theme content with a specific filename.
func (p *Plugin) writeThemeFilesWithName(content []byte, filename string) (map[string][]byte, error) {
	outputDirs, err := p.outputDirs(true)
	if err != nil {
		return nil, err
	}

	// Generate files for all output directories.
	files := make(map[string][]byte)
	for _, outputDir := range outputDirs {
		// Create themes directory if it doesn't exist.
		if err := os.MkdirAll(outputDir, 0o750); err != nil {
			return nil, fmt.Errorf("failed to create themes directory %q: %w", outputDir, err)
		}

		// Add file with full path.
		fullPath := filepath.Join(outputDir, filename)
		files[fullPath] = content
	}

	return files, nil
}

// PreExecute checks if OpenCode config directory exists.
func (p *Plugin) PreExecute(_ context.Context) (skip bool, reason string, err error) {
	// Detect OpenCode installations.
	detectedPaths, err := p.outputDirs(false)
	if err != nil {
		return false, "", err
	}

	// If no installations found, skip this plugin.
	if len(detectedPaths) == 0 {
		return true, "OpenCode not installed (config directory does not exist)", nil
	}

	return false, "", nil
}

// PostExecute refreshes the TUI once, after the host has written the terminal theme.
func (p *Plugin) PostExecute(ctx context.Context, written []string) error {
	if p.dryRun || p.disableReload || p.outputDir != "" {
		return nil
	}
	for _, path := range written {
		if filepath.Base(path) == themeFileName {
			return reloadTerminals(ctx)
		}
	}
	return nil
}

// stdLogger implements the Logger interface for template loading.
type stdLogger struct{}

func (l *stdLogger) Printf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// GetMetadata returns plugin metadata.
//
// The optional Metadata block lets tinct-check-readmes diff the README
// frontmatter against runtime reality. Keep these fields in sync with
// what the plugin actually does — they're the machine-checkable
// counterpart to the README's `plugin:` block.
func (p *Plugin) GetMetadata() tinctplugin.PluginInfo {
	dirs, err := p.outputDirs(true)
	if err != nil {
		dirs = nil
	}
	return tinctplugin.PluginInfo{
		Name:            "opencode",
		Type:            "output",
		Version:         p.version,
		ProtocolVersion: tinctplugin.ProtocolVersion,
		Description:     "Generate OpenCode theme files",
		PluginProtocol:  string(tinctplugin.PluginTypeGoPlugin),
		Metadata: &tinctplugin.Metadata{
			// OpenCode detection is by config-directory presence, not
			// by a binary on PATH; no required_binaries to declare.
			ResolvedOutputDirs:      dirs,
			DefaultOutputDir:        "~/.config/opencode/themes",
			AlternateGeneratedFiles: map[string][]string{"dark": {"tinct-dark.json"}, "light": {"tinct-light.json"}},
			GeneratedFiles:          []string{themeFileName, desktopThemeFile},
			Pattern:                 "single-file",
			Reload: &tinctplugin.ReloadMetadata{
				Method:             reloadMethod,
				UserActionRequired: reloadMethod == "none",
			},
		},
	}
}

// GetFlagHelp returns help for plugin-specific flags.
func (p *Plugin) GetFlagHelp() []tinctplugin.FlagHelp {
	return []tinctplugin.FlagHelp{
		{
			Name:        "output-dir",
			Shorthand:   "o",
			Type:        "string",
			Default:     "auto-detected",
			Description: "Output directory for OpenCode theme files (default: auto-detects ~/.config/opencode/themes)",
			Required:    false,
		},
		{
			Name:        "format",
			Type:        "string",
			Default:     "auto",
			Description: "Terminal theme format: auto, v1 or v2 (default: auto-detects the installed OpenCode version)",
			Required:    false,
		},
		{
			Name:        "desktop",
			Type:        "string",
			Default:     "auto",
			Description: "Write an OpenCode Desktop theme file: auto, on or off (default: auto-detects the Desktop app)",
			Required:    false,
		},
		{Name: "reload", Type: "bool", Default: "true", Description: "Refresh listening OpenCode terminals on Linux after writing the theme"},
	}
}

// convertPaletteDataToThemeData converts the protocol PaletteData to colour.ThemeData.
func convertPaletteDataToThemeData(palette tinctplugin.PaletteData) *colour.ThemeData {
	// Build color map and indexed array.
	colors := make(map[colour.Role]colour.ColorValue)
	indexed := make([]colour.ColorValue, 0, len(palette.AllColours))

	for roleName, cc := range palette.Colours {
		role := colour.Role(roleName)
		rgba := colour.RGBA{R: cc.RGB.R, G: cc.RGB.G, B: cc.RGB.B, A: 255}
		cv := colour.NewColorValue(rgba, role, cc.Index)
		colors[role] = cv
	}

	for _, cc := range palette.AllColours {
		role := colour.Role(cc.Role)
		rgba := colour.RGBA{R: cc.RGB.R, G: cc.RGB.G, B: cc.RGB.B, A: 255}
		cv := colour.NewColorValue(rgba, role, cc.Index)
		indexed = append(indexed, cv)
	}

	// Determine theme type.
	var themeType colour.ThemeType
	if palette.ThemeType == "dark" {
		themeType = colour.ThemeDark
	} else {
		themeType = colour.ThemeLight
	}

	// Create palette helper.
	helper := colour.NewPaletteHelper(themeType, colors, indexed)

	// Wrap in ThemeData.
	return &colour.ThemeData{
		PaletteHelper: helper,
		WallpaperPath: "",
		ThemeName:     "Tinct",
	}
}
