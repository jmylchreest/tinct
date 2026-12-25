package cli

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/config"
	loader "github.com/jmylchreest/tinct/internal/image"
	"github.com/jmylchreest/tinct/internal/plugin/input/shared/commonflags"
	"github.com/jmylchreest/tinct/internal/recolour"
	"github.com/jmylchreest/tinct/pkg/plugin/paths"
)

const (
	darkAppearance  = "dark"
	lightAppearance = "light"
)

var recolourCmd = &cobra.Command{
	Use:     "recolour [wallpaper]",
	Aliases: []string{"recolor"},
	Short:   "Render a wallpaper using a palette from stdin or a file",
	Example: "  tinct extract -i image -p sunset.jpg | tinct recolour mountains.png --both\n  tinct recolour --palette nord.txt --strength 0.7",
	Args:    cobra.MaximumNArgs(1),
	RunE:    runRecolour,
}

var controls = map[string]string{
	"tuning":             "auto, manual, adaptive or selective",
	"scope":              "all, exterior, interior or none",
	"strength":           "Colour correction from 0 to 1",
	"contrast":           "Local contrast restoration from 0 to 1",
	"background_role":    "Background ink (background, foreground or accent1–4)",
	"background_cleanup": "Exterior flattening from 0 to 1",
	"shadow":             "off or shadow retention from 0 to 1",
	"interior":           "Enclosed detail protection from 0 to 1",
	"edge_trim":          "off, auto or pixels to crop per side",
}

func init() {
	f := recolourCmd.Flags()
	f.String("palette", "", "Palette file (default: stdin, or last generated palette on a terminal)")
	f.Bool("both", false, "Print primary and alternate paths on separate lines")
	f.StringP("output", "o", "", "Write a copy of a single edition to this new file")
	generateCmd.Flags().Bool("recolour", false, "Render matching primary and alternate wallpapers")
	generateCmd.Flags().Bool("recolor", false, "Alias for --recolour")
	generateCmd.Flags().String("ai.palette", "", "Guide an AI input with a palette file or - for stdin and keep its theme")
	generateCmd.Flags().String("wallpaper", "", "Local master for recolouring a palette-only input")
	for _, cmd := range []*cobra.Command{recolourCmd, generateCmd} {
		cmd.Flags().Bool("save-masks", true, "Cache reusable greyscale PNG masks when recolouring")
		for key, help := range controls {
			cmd.Flags().String(strings.ReplaceAll(key, "_", "-"), "", help)
		}
	}
}

type wallpaperState struct {
	Master  string                     `json:"master"`
	Palette *colour.CategorisedPalette `json:"palette"`
}

func statePath() string { return filepath.Join(paths.XDGDataDir(), "tinct", "wallpaper.json") }
func lastWallpaper() wallpaperState {
	var state wallpaperState
	b, err := os.ReadFile(statePath()) // #nosec G304 -- Path under the XDG data dir, derived from the application name
	if err == nil {
		if json.Unmarshal(b, &state) != nil {
			return wallpaperState{}
		}
	}
	return state
}

func rememberWallpaper(path string, p *colour.CategorisedPalette) error {
	if path == "" || strings.Contains(path, "://") {
		path = lastWallpaper().Master
	}
	if path != "" {
		var err error
		path, err = filepath.Abs(loader.ExpandTilde(path))
		if err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(wallpaperState{path, p}, "", "  ")
	if err != nil {
		return err
	}
	return recolour.Write(statePath(), data)
}

type treatment struct {
	enabled, persist, verbose bool
	root                      string
	base, flags               recolour.Options
	themes                    map[string]recolour.Options
}

// recolourRequested reports whether either spelling of the generate flag was
// set, so --recolor behaves exactly like --recolour.
func recolourRequested(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("recolour") || cmd.Flags().Changed("recolor")
}

// recolourEnabled reads either spelling of the generate flag.
func recolourEnabled(cmd *cobra.Command) bool {
	return flagTrue(cmd, "recolour") || flagTrue(cmd, "recolor")
}

// flagTrue reports whether a boolean flag is set to true. A flag the command
// does not define reads as false, so a caller never panics on a nil lookup.
func flagTrue(cmd *cobra.Command, name string) bool {
	f := cmd.Flag(name)
	return f != nil && f.Value.String() == "true"
}

// recolourSettings returns the tinct.toml table for either spelling. Both are
// accepted; setting both is an error so precedence is never ambiguous.
func recolourSettings(cfg *config.Config) (map[string]any, error) {
	if len(cfg.Recolour) > 0 && len(cfg.Recolor) > 0 {
		return nil, fmt.Errorf("tinct.toml sets both [recolour] and [recolor]; keep one")
	}
	if len(cfg.Recolor) > 0 {
		return cfg.Recolor, nil
	}
	return cfg.Recolour, nil
}

func readTreatment(cmd *cobra.Command) (treatment, error) {
	cfg, err := config.Load()
	if err != nil {
		return treatment{}, err
	}
	t := treatment{base: recolour.Options{}, flags: recolour.Options{}, themes: map[string]recolour.Options{darkAppearance: {}, lightAppearance: {}}}
	t.persist = flagTrue(cmd, "save-masks")
	t.verbose = flagTrue(cmd, "verbose")
	dir, err := os.UserCacheDir()
	if err != nil {
		return t, err
	}
	t.root = filepath.Join(dir, "tinct", "recolour")
	if cfg.Cache.Dir != "" {
		t.root = filepath.Join(loader.ExpandTilde(cfg.Cache.Dir), "recolour")
	}
	if cmd.Flags().Lookup("recolour") != nil && cmd.Flags().Changed("cache-dir") {
		t.root = filepath.Join(commonflags.CacheDir, "recolour")
	}
	t.root, err = filepath.Abs(t.root)
	if err != nil {
		return t, err
	}
	settings, err := recolourSettings(cfg)
	if err != nil {
		return t, err
	}
	if err := t.configure(cmd, settings); err != nil {
		return t, err
	}
	if cmd.Flags().Lookup("recolour") != nil && recolourRequested(cmd) {
		t.enabled = recolourEnabled(cmd)
	}
	for key := range controls {
		name := strings.ReplaceAll(key, "_", "-")
		if cmd.Flags().Changed(name) {
			t.flags[key] = cmd.Flag(name).Value.String()
		}
	}
	for _, opts := range []recolour.Options{t.flags, t.base, t.themes[darkAppearance], t.themes[lightAppearance]} {
		if err := opts.Validate(); err != nil {
			return t, err
		}
	}
	return t, nil
}

func (t treatment) options(p *colour.CategorisedPalette, input recolour.Options) recolour.Options {
	opts := maps.Clone(t.base)
	maps.Copy(opts, t.themes[p.ThemeType.String()])
	maps.Copy(opts, input)
	maps.Copy(opts, t.flags)
	return opts
}

func (t treatment) render(path string, p, alt *colour.CategorisedPalette, input recolour.Options) (primary, alternate string, err error) {
	if path == "" {
		path = lastWallpaper().Master
	}
	if path == "" {
		return "", "", fmt.Errorf("no saved wallpaper, supply a local image path")
	}
	s, err := recolour.Open(path, t.root, t.persist)
	if err != nil {
		return "", "", err
	}
	first, err := s.Render(p, t.options(p, input), t.verbose)
	if err != nil || alt == nil {
		return first, "", err
	}
	second, err := s.Render(alt, t.options(alt, input), t.verbose)
	return first, second, err
}

func readPalette(cmd *cobra.Command, path string) (*colour.CategorisedPalette, recolour.Options, error) {
	var data []byte
	var err error
	if path == "" || path == "-" {
		data, err = io.ReadAll(cmd.InOrStdin())
	} else {
		data, err = os.ReadFile(loader.ExpandTilde(path)) // #nosec G304 -- Palette path from --palette, intended to be read
	}
	if err != nil {
		return nil, nil, err
	}
	return recolour.Parse(data)
}

// Derive the opposite appearance from the supplied roles, keeping the
// primary palette intact even when it comes from an external generator.
func opposite(p *colour.CategorisedPalette) *colour.CategorisedPalette {
	var colors []color.Color
	hints := map[colour.Role]int{}
	for _, r := range []colour.Role{"background", "foreground", "accent1", "accent2", "accent3", "accent4", "danger", "warning", "success", "info", "notification"} {
		if c, ok := p.Get(r); ok {
			hints[r] = len(colors)
			colors = append(colors, c.Colour)
		}
	}
	raw := colour.NewPaletteWithRoleHints(colors, hints)
	cfg := colour.DefaultCategorisationConfig()
	cfg.ThemeType = colour.ThemeLight
	if p.ThemeType == colour.ThemeLight {
		cfg.ThemeType = colour.ThemeDark
	}
	return colour.Categorise(desaturatePalette(raw, cfg.ThemeType), cfg)
}

func runRecolour(cmd *cobra.Command, args []string) error {
	t, err := readTreatment(cmd)
	if err != nil {
		return err
	}
	path := cmd.Flag("palette").Value.String()
	out := cmd.Flag("output").Value.String()
	both := cmd.Flag("both").Value.String() == "true"
	if out != "" && both {
		return fmt.Errorf("--output requires a single edition")
	}
	p, opts, err := targetPalette(cmd, path)
	if err != nil {
		return err
	}
	p, alt, err := selectEditions(p, both)
	if err != nil {
		return err
	}
	master := ""
	if len(args) > 0 {
		master = args[0]
	}
	first, second, err := t.render(master, p, alt, opts)
	if err != nil {
		return err
	}
	if out != "" {
		first, err = copyEdition(first, out)
		if err != nil {
			return err
		}
	}
	if _, err = fmt.Fprintln(cmd.OutOrStdout(), first); err != nil {
		return err
	}
	if both {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), second)
	}
	return err
}

func (t *treatment) configure(cmd *cobra.Command, settings map[string]any) error {
	for k, v := range settings {
		switch k {
		case "enabled", "save_masks":
			b, ok := v.(bool)
			if !ok {
				return fmt.Errorf("recolour.%s requires a boolean", k)
			}
			if k == "enabled" {
				t.enabled = b
			} else if !cmd.Flags().Changed("save-masks") {
				t.persist = b
			}
		case darkAppearance, lightAppearance:
			table, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("recolour.%s must be a table", k)
			}
			for key, value := range table {
				t.themes[k][key] = recolour.OptionValue(key, value)
			}
		default:
			t.base[k] = recolour.OptionValue(k, v)
		}
	}
	return nil
}

func copyEdition(src, out string) (string, error) {
	data, e := os.ReadFile(src) // #nosec G304 -- Edition path produced by this command's own cache
	if e != nil {
		return "", e
	}
	first, e := filepath.Abs(out)
	if e != nil {
		return "", e
	}
	f, e := os.OpenFile(first, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- New file at the user's --output path, created exclusively
	if e != nil {
		return "", e
	}
	_, e = f.Write(data)
	closeErr := f.Close()
	if e != nil {
		return "", e
	}
	if closeErr != nil {
		return "", closeErr
	}
	return first, nil
}

func targetPalette(cmd *cobra.Command, path string) (*colour.CategorisedPalette, recolour.Options, error) {
	info, err := os.Stdin.Stat()
	if path != "" || err != nil || info.Mode()&os.ModeCharDevice == 0 || cmd.InOrStdin() != os.Stdin {
		return readPalette(cmd, path)
	}
	saved := lastWallpaper()
	if saved.Palette == nil {
		return nil, nil, fmt.Errorf("pipe a palette or supply --palette")
	}
	b, err := saved.Palette.ToJSON()
	if err != nil {
		return nil, nil, err
	}
	return recolour.Parse(b)
}

func selectEditions(p *colour.CategorisedPalette, both bool) (primary, alternate *colour.CategorisedPalette, err error) {
	if globalTheme != themeTypeAuto && globalTheme != darkAppearance && globalTheme != lightAppearance {
		return nil, nil, fmt.Errorf("invalid theme %q", globalTheme)
	}
	if !both && globalTheme == themeTypeAuto {
		return p, nil, nil
	}
	alt := opposite(p)
	if globalTheme != themeTypeAuto && globalTheme != p.ThemeType.String() {
		p, alt = alt, p
	}
	if !both {
		alt = nil
	}
	return p, alt, nil
}
