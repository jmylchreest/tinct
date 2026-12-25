package main

// The OpenCode Desktop app reads its own theme files from the same themes
// directory as the terminal client, and it ignores the V1 and V2 terminal
// formats. Its format is a small document with a light and a dark variant; each
// variant either seeds the app's colour scales or states the palette directly.
// Both variants are required, so a single-palette run has to derive the
// appearance it did not generate.

const (
	desktopThemeID   = "tinct"
	desktopThemeName = "Tinct"
	desktopThemeFile = "tinct-desktop.json"
)

// desktopTheme is a Desktop theme file.
type desktopTheme struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Light desktopVariant `json:"light"`
	Dark  desktopVariant `json:"dark"`
}

// desktopVariant carries both descriptions of one appearance. The app accepts
// either, and treats the palette as a direct complement to the seeds.
type desktopVariant struct {
	Seeds   *desktopSeeds   `json:"seeds,omitempty"`
	Palette *desktopPalette `json:"palette,omitempty"`
}

// desktopSeeds are the colours the app generates its scales from. Every field
// is required, and the app documents plain #rrggbb values.
type desktopSeeds struct {
	Neutral     string `json:"neutral"`
	Primary     string `json:"primary"`
	Success     string `json:"success"`
	Warning     string `json:"warning"`
	Error       string `json:"error"`
	Info        string `json:"info"`
	Interactive string `json:"interactive"`
	DiffAdd     string `json:"diffAdd"`
	DiffDelete  string `json:"diffDelete"`
}

// desktopPalette states the base palette directly. Only the first seven fields
// are required; the rest refine the result.
type desktopPalette struct {
	Neutral     string `json:"neutral"`
	Ink         string `json:"ink"`
	Primary     string `json:"primary"`
	Success     string `json:"success"`
	Warning     string `json:"warning"`
	Error       string `json:"error"`
	Info        string `json:"info"`
	Accent      string `json:"accent,omitempty"`
	Interactive string `json:"interactive,omitempty"`
	DiffAdd     string `json:"diffAdd,omitempty"`
	DiffDelete  string `json:"diffDelete,omitempty"`
}

// buildDesktopTheme maps resolved V1 tokens onto the Desktop variant shape.
// The mapping is deliberately direct: the palette keeps tinct's own background,
// ink and semantic colours instead of asking the app to re-derive them.
func buildDesktopTheme(light, dark *v1Resolved) (*desktopTheme, error) {
	lightVariant, err := desktopVariantFrom(light)
	if err != nil {
		return nil, err
	}
	darkVariant, err := desktopVariantFrom(dark)
	if err != nil {
		return nil, err
	}
	return &desktopTheme{
		ID:    desktopThemeID,
		Name:  desktopThemeName,
		Light: lightVariant,
		Dark:  darkVariant,
	}, nil
}

func desktopVariantFrom(a *v1Resolved) (desktopVariant, error) {
	required := func(name string) (rgba, error) {
		c, err := a.token(name)
		if err != nil {
			return rgba{}, err
		}
		return c, nil
	}
	optional := func(name string) rgba {
		c, err := a.token(name)
		if err != nil {
			return rgba{}
		}
		return c
	}

	background, err := required("background")
	if err != nil {
		return desktopVariant{}, err
	}
	ink, err := required("text")
	if err != nil {
		return desktopVariant{}, err
	}
	primary, err := required("primary")
	if err != nil {
		return desktopVariant{}, err
	}
	success, err := required("success")
	if err != nil {
		return desktopVariant{}, err
	}
	warning, err := required("warning")
	if err != nil {
		return desktopVariant{}, err
	}
	errorColour, err := required("error")
	if err != nil {
		return desktopVariant{}, err
	}
	info, err := required("info")
	if err != nil {
		return desktopVariant{}, err
	}
	diffAdd, err := required("diffAdded")
	if err != nil {
		return desktopVariant{}, err
	}
	diffDelete, err := required("diffRemoved")
	if err != nil {
		return desktopVariant{}, err
	}

	variant := desktopVariant{
		Seeds: &desktopSeeds{
			Neutral:     background.hexOpaque(),
			Primary:     primary.hexOpaque(),
			Success:     success.hexOpaque(),
			Warning:     warning.hexOpaque(),
			Error:       errorColour.hexOpaque(),
			Info:        info.hexOpaque(),
			Interactive: primary.hexOpaque(),
			DiffAdd:     diffAdd.hexOpaque(),
			DiffDelete:  diffDelete.hexOpaque(),
		},
		Palette: &desktopPalette{
			Neutral:     background.hex(),
			Ink:         ink.hex(),
			Primary:     primary.hex(),
			Success:     success.hex(),
			Warning:     warning.hex(),
			Error:       errorColour.hex(),
			Info:        info.hex(),
			Interactive: primary.hex(),
			DiffAdd:     diffAdd.hex(),
			DiffDelete:  diffDelete.hex(),
		},
	}

	// The accent token is optional in the Desktop palette, so an absent one
	// simply leaves the app's own accent in place.
	if accent := optional("accent"); accent.a > 0 {
		variant.Palette.Accent = accent.hex()
	}

	return variant, nil
}

// desktopCounterpart derives the opposite appearance from a single palette by
// swapping its background and ink. Semantic colours stay as they are, so the
// result is a reasonable stand-in rather than a designed light or dark theme;
// running tinct in dual-theme mode produces both appearances properly.
func desktopCounterpart(a *v1Resolved) *v1Resolved {
	tokens := make(map[string]rgba, len(a.tokens))
	for name, c := range a.tokens {
		tokens[name] = c
	}
	tokens["background"], tokens["text"] = a.tokens["text"], a.tokens["background"]
	return &v1Resolved{
		tokens:                  tokens,
		hasSelectedListItemText: a.hasSelectedListItemText,
	}
}
