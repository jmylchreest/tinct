package plugin

import (
	"fmt"

	"github.com/jmylchreest/tinct/pkg/colour"
)

// ThemeData converts the primary RPC palette to the input used by Go templates.
// It returns an error unless the host has resolved the theme to dark or light.
func (data PaletteData) ThemeData() (*colour.ThemeData, error) {
	switch data.ThemeType {
	case "dark":
		return data.themeData(colour.ThemeDark), nil
	case "light":
		return data.themeData(colour.ThemeLight), nil
	default:
		return nil, fmt.Errorf("unresolved palette theme type %q", data.ThemeType)
	}
}

// WithDefaultTheme returns a copy with unresolved appearances set to fallback.
// Explicit light and dark choices are preserved, including the alternate
// palette. ThemeData still rejects an invalid fallback when it is needed.
func (data PaletteData) WithDefaultTheme(fallback colour.ThemeType) PaletteData {
	resolve := func(mode string) string {
		if mode == "light" || mode == "dark" {
			return mode
		}
		return fallback.String()
	}
	data.ThemeType = resolve(data.ThemeType)
	if alt := data.AlternateTheme; alt != nil {
		copyAlt := *alt
		copyAlt.ThemeType = resolve(alt.ThemeType)
		data.AlternateTheme = &copyAlt
	}
	return data
}

func (data PaletteData) themeData(mode colour.ThemeType) *colour.ThemeData {
	convert := func(role colour.Role, c CategorisedColour) colour.ColorValue {
		return colour.NewColorValue(colour.RGBA{R: c.RGB.R, G: c.RGB.G, B: c.RGB.B, A: 255}, role, c.Index)
	}
	roles := make(map[colour.Role]colour.ColorValue, len(data.Colours))
	for role, c := range data.Colours {
		roles[colour.Role(role)] = convert(colour.Role(role), c)
	}
	indexed := make([]colour.ColorValue, len(data.AllColours))
	for i, c := range data.AllColours {
		indexed[i] = convert(colour.Role(c.Role), c)
	}
	return &colour.ThemeData{PaletteHelper: colour.NewPaletteHelper(mode, roles, indexed), ThemeName: "Tinct"}
}
