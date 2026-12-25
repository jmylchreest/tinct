// Package recolour maps Tinct palettes to local wallpaper renders.
package recolour

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jmylchreest/colophon/pkg/art"
	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/plugin/input/file"
)

const (
	interior  = "interior"
	disabled  = "off"
	exterior  = "exterior"
	shadowKey = "shadow"
)

// optionPrefixes are the accepted spellings of the option namespace in a text
// palette. Both are read so a pipeline can use either.
var optionPrefixes = []string{"recolour.", "recolor."}

// cutOptionPrefix removes either spelling of the option namespace.
func cutOptionPrefix(line string) (string, bool) {
	for _, prefix := range optionPrefixes {
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			return rest, true
		}
	}
	return "", false
}

// Options retains explicit zeroes until the tuner has chosen defaults.
type Options map[string]string

// OptionValue renders a JSON or TOML value in the string form Options stores.
// A boolean is only meaningful for shadow, where false is the typed spelling
// of the "off" keyword.
func OptionValue(key string, value any) string {
	if b, ok := value.(bool); ok && key == shadowKey && !b {
		return disabled
	}
	return fmt.Sprint(value)
}

func Parse(data []byte) (*colour.CategorisedPalette, Options, error) {
	opts := Options{}
	var theme *colour.ThemeType
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		settings, parsedTheme, err := jsonOptions(data)
		if err != nil {
			return nil, nil, err
		}
		theme = parsedTheme
		for k, v := range settings {
			opts[k] = OptionValue(k, v)
		}
	} else {
		cleaned, err := textOptions(data, opts)
		if err != nil {
			return nil, nil, err
		}
		data = cleaned
	}
	if err := opts.Validate(); err != nil {
		return nil, nil, err
	}
	colors, hints, err := file.Parse(data)
	if err != nil {
		return nil, nil, err
	}
	if len(colors) == 0 {
		return nil, nil, fmt.Errorf("empty palette")
	}
	cfg := colour.DefaultCategorisationConfig()
	if theme != nil {
		if *theme != colour.ThemeDark && *theme != colour.ThemeLight {
			return nil, nil, fmt.Errorf("invalid theme_type")
		}
		cfg.ThemeType = *theme
	} else if idx, ok := hints[colour.RoleBackground]; ok && colour.Luminance(colors[idx]) >= 0.5 {
		cfg.ThemeType = colour.ThemeLight
	}
	return colour.Categorise(colour.NewPaletteWithRoleHints(colors, hints), cfg), opts, nil
}

// jsonOptions reads the option table and theme from a JSON palette. Both
// spellings of the table are accepted; setting both is an error so precedence
// is never ambiguous.
func jsonOptions(data []byte) (settings map[string]any, theme *colour.ThemeType, err error) {
	var doc struct {
		Recolour map[string]any
		Recolor  map[string]any    `json:"recolor"`
		Theme    *colour.ThemeType `json:"theme_type"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, nil, err
	}
	if len(doc.Recolour) > 0 && len(doc.Recolor) > 0 {
		return nil, nil, fmt.Errorf("palette sets both recolour and recolor options")
	}
	if len(doc.Recolor) > 0 {
		return doc.Recolor, doc.Theme, nil
	}
	return doc.Recolour, doc.Theme, nil
}

// textOptions collects options from a text palette and returns the palette
// with those lines removed.
func textOptions(data []byte, opts Options) ([]byte, error) {
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		rest, ok := cutOptionPrefix(strings.TrimSpace(line))
		if !ok {
			continue
		}
		k, v, ok := strings.Cut(rest, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected recolour.name=value", i+1)
		}
		opts[strings.TrimSpace(k)] = strings.TrimSpace(v)
		lines[i] = ""
	}
	return []byte(strings.Join(lines, "\n")), nil
}

func (o Options) Validate() error {
	for k, v := range o {
		switch k {
		case "scope":
			switch v {
			case "all", interior, exterior, "none":
			default:
				return fmt.Errorf("invalid scope %q", v)
			}
		case "tuning":
			if v == "" {
				return fmt.Errorf("missing tuning strategy")
			}
			if err := art.Tuning(v).Validate(); err != nil {
				return err
			}
		case "edge_trim":
			if !validTrim(v) {
				return fmt.Errorf("invalid edge_trim %q", v)
			}
		case "background_role":
			if !slices.Contains(inks, colour.Role(v)) {
				return fmt.Errorf("unknown background_role %q", v)
			}
		case "strength", shadowKey, "contrast", "background_cleanup", interior:
			if !validLevel(k, v) {
				if k == shadowKey {
					return fmt.Errorf("shadow must be off or within 0..1")
				}
				return fmt.Errorf("%s must be within 0..1", k)
			}
		default:
			return fmt.Errorf("unknown recolour option %q", k)
		}
	}
	return nil
}

func (o Options) apply(s art.Settings) art.Settings {
	for k, v := range o {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil && k != shadowKey {
			continue
		}
		switch k {
		case "strength":
			s.Strength = n
		case "contrast":
			s.Contrast = n
		case "background_cleanup":
			s.Exterior = n
		case interior:
			s.Interior = n
		case shadowKey:
			if v == disabled {
				s.Shadow = nil
			} else {
				s.Shadow = &n
			}
		}
	}
	return s
}

func validTrim(v string) bool {
	if v == "auto" || v == disabled {
		return true
	}
	n, err := strconv.Atoi(v)
	return err == nil && n >= 0 && n <= 16777216
}

func validLevel(key, value string) bool {
	if key == shadowKey && value == disabled {
		return true
	}
	n, err := strconv.ParseFloat(value, 64)
	return err == nil && n >= 0 && n <= 1
}
