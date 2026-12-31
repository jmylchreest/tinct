package main

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The V2 theme format replaces the flat V1 token table with a base token tree
// plus one hue palette per mode. This file reproduces migrateV1NewDesigns from
// the client's theme package (packages/theme/src/tui/v1-migrate-new-designs.ts
// at v2.6.7), which is the migration the terminal client applies to a V1 theme
// unless the "new-designs" experiment is switched off. Writing the same
// document natively also lets us preserve muted and overlapping accents
// that the migration would otherwise replace.

// v2Schema is the editor hint the client and its theme tool write. OpenCode
// tolerates its absence, and a missing schema never changes how a theme loads.
const v2Schema = "https://opencode.ai/theme.json"

// v2Steps are the nine steps every hue scale defines.
var v2Steps = []int{100, 200, 300, 400, 500, 600, 700, 800, 900}

// v2BaseHues are the hue families a mode may define. A mode only needs the
// families its tokens actually use.
var v2BaseHues = []string{"red", "orange", "yellow", "green", "cyan", "blue", "purple"}

// v2CategoricalTokens is the order the client uses to build the categorical
// list, which colours repeated items such as agents.
var v2CategoricalTokens = []string{"secondary", "accent", "success", "warning", "primary", "error", "info"}

// v2ClassifyTokens is the order in which tokens claim their nearest base hue.
// accent and primary are applied again afterwards so they always own theirs.
var v2ClassifyTokens = []string{"accent", "success", "warning", "primary", "error", "info", "secondary"}

// v2ReferenceHues are the anchor colours the client uses to decide which hue
// family a token belongs to.
var v2ReferenceHues = map[string]map[string]string{
	"light": {
		"red": "#fca5a5", "orange": "#fdba74", "yellow": "#fde047", "green": "#86efac",
		"cyan": "#67e8f9", "blue": "#93c5fd", "purple": "#d8b4fe",
	},
	"dark": {
		"red": "#b91c1c", "orange": "#c2410c", "yellow": "#a16207", "green": "#15803d",
		"cyan": "#0e7490", "blue": "#1d4ed8", "purple": "#7e22ce",
	},
}

const (
	// v2MinChroma is the point below which a colour counts as grey and claims
	// no hue family.
	v2MinChroma = 0.03
	// v2LightLightness is the OKLab lightness above which a colour is compared
	// against the light reference hues.
	v2LightLightness = 0.6
	// v2MinimumSurfaceContrast is the contrast body text keeps on generated
	// surfaces and selections, even in low-contrast themes.
	v2MinimumSurfaceContrast = 4.5
	// v2MaximumDimming stops the readability guard short of the page, so
	// surfaces and selections stay visible.
	v2MaximumDimming = 0.6
)

// v2ReferenceHueAngles holds the OKLab hue angle of each reference colour.
var v2ReferenceHueAngles = func() map[string]map[string]float64 {
	out := make(map[string]map[string]float64, len(v2ReferenceHues))
	for mode, hues := range v2ReferenceHues {
		angles := make(map[string]float64, len(hues))
		for name, hex := range hues {
			c, err := fromHex(hex)
			if err != nil {
				continue
			}
			angles[name] = toOKLab(c).h
		}
		out[mode] = angles
	}
	return out
}()

// v2Profile holds the step profiles measured from the client's own opencode
// theme. Only lightness and chroma come from it; hues and anchors always come
// from the V1 theme being migrated.
type v2Profile struct {
	// surface is the lightness of each surface step above the page background.
	surface map[int]float64
	// text is where muted (200) and faint (300) text sit between the page and
	// the text colour.
	text map[int]float64
	// hueLightness is each chromatic step's lightness relative to the neutral
	// step of the same number.
	hueLightness map[int]float64
	// hueChroma is each chromatic step's chroma as a share of the anchor's.
	hueChroma map[int]float64
	// hueMid is how far step 500 sits from the anchor towards step 600.
	hueMid float64
	// readable is the least share of the text-on-page contrast that text keeps
	// on each background step.
	readable map[int]float64
	// readableHue is the same for the chromatic steps.
	readableHue map[int]float64
}

var v2Profiles = map[string]v2Profile{
	themeTypeDark: {
		surface:      map[int]float64{900: 0, 800: 0.039, 700: 0.057, 600: 0.11, 500: 0.175, 400: 0.253},
		text:         map[int]float64{200: 0.719, 300: 0.538},
		hueLightness: map[int]float64{100: -0.035, 200: -0.023, 300: -0.003, 600: 0.095, 700: 0.071, 800: 0.024, 900: 0.012},
		hueChroma:    map[int]float64{100: 0.1, 200: 0.24, 300: 0.22, 500: 0.64, 600: 0.2, 700: 0.14, 800: 0.09, 900: 0.07},
		hueMid:       0.55,
		readable:     map[int]float64{900: 0.99, 800: 0.95, 700: 0.92, 600: 0.81, 500: 0.66},
		readableHue:  map[int]float64{900: 0.99, 800: 0.92, 700: 0.82, 600: 0.7},
	},
	themeTypeLight: {
		surface:      map[int]float64{900: 0, 800: -0.015, 700: -0.039, 600: -0.102, 500: -0.145, 400: -0.227},
		text:         map[int]float64{200: 0.688, 300: 0.484},
		hueLightness: map[int]float64{100: 0.083, 200: 0.13, 300: 0.116, 600: 0.021, 700: -0.002, 800: -0.004, 900: -0.008},
		hueChroma:    map[int]float64{100: 0.19, 200: 0.12, 300: 0.16, 500: 0.38, 600: 0.17, 700: 0.1, 800: 0.05, 900: 0.02},
		hueMid:       0.65,
		readable:     map[int]float64{900: 0.97, 800: 0.96, 700: 0.89, 600: 0.74, 500: 0.64},
		readableHue:  map[int]float64{900: 0.97, 800: 0.93, 700: 0.88, 600: 0.78},
	},
}

// v2Theme is a complete V2 theme file.
type v2Theme struct {
	Schema string  `json:"$schema,omitempty"`
	Base   *v2Mode `json:"base"`
	Light  *v2Mode `json:"light,omitempty"`
	Dark   *v2Mode `json:"dark,omitempty"`
}

// v2Mode is one mode of a theme, or the shared base when Hue is nil. A mode
// may carry only a hue palette, or token overrides alongside it.
type v2Mode struct {
	Hue         map[string]any `json:"hue,omitempty"`
	Categorical []string       `json:"categorical,omitempty"`
	Text        *v2Text        `json:"text,omitempty"`
	Background  *v2Background  `json:"background,omitempty"`
	Border      *v2Border      `json:"border,omitempty"`
	Scrollbar   *v2Scrollbar   `json:"scrollbar,omitempty"`
	Diff        *v2Diff        `json:"diff,omitempty"`
	Syntax      *v2Syntax      `json:"syntax,omitempty"`
	Markdown    *v2Markdown    `json:"markdown,omitempty"`
	Dialog      *v2Dialog      `json:"@dialog,omitempty"`
}

// withoutHue copies the mode with its hue palette removed, which is how the
// shared base is derived from a mode definition.
func (m *v2Mode) withoutHue() *v2Mode {
	c := *m
	c.Hue = nil
	return &c
}

// v2State is a colour plus its optional interaction states. Unset states fall
// back to the nearest base value when the client resolves the theme, and a
// group that only overrides one state omits base entirely.
type v2State struct {
	Base     string `json:"base,omitempty"`
	Hovered  string `json:"$hovered,omitempty"`
	Focused  string `json:"$focused,omitempty"`
	Pressed  string `json:"$pressed,omitempty"`
	Selected string `json:"$selected,omitempty"`
	Disabled string `json:"$disabled,omitempty"`
}

type v2Action struct {
	Primary     *v2State `json:"primary,omitempty"`
	Secondary   *v2State `json:"secondary,omitempty"`
	Destructive *v2State `json:"destructive,omitempty"`
}

type v2FeedbackItem struct {
	Base string `json:"base"`
}

type v2Feedback struct {
	Error   *v2FeedbackItem `json:"error,omitempty"`
	Warning *v2FeedbackItem `json:"warning,omitempty"`
	Success *v2FeedbackItem `json:"success,omitempty"`
	Info    *v2FeedbackItem `json:"info,omitempty"`
}

type v2Text struct {
	Base      string      `json:"base"`
	Muted     string      `json:"muted"`
	Faint     string      `json:"faint,omitempty"`
	Action    *v2Action   `json:"action,omitempty"`
	Formfield *v2State    `json:"formfield,omitempty"`
	Feedback  *v2Feedback `json:"feedback,omitempty"`
}

type v2Raised struct {
	Base string `json:"base,omitempty"`
	High string `json:"high,omitempty"`
	Max  string `json:"max,omitempty"`
}

type v2Background struct {
	Base      string          `json:"base"`
	Raised    *v2Raised       `json:"raised,omitempty"`
	Action    *v2Action       `json:"action,omitempty"`
	Formfield *v2FeedbackItem `json:"formfield,omitempty"`
	Feedback  *v2Feedback     `json:"feedback,omitempty"`
}

type v2Border struct {
	Base string `json:"base"`
}

type v2Scrollbar struct {
	Base string `json:"base"`
}

type v2DiffText struct {
	Added      string `json:"added"`
	Removed    string `json:"removed"`
	Context    string `json:"context"`
	HunkHeader string `json:"hunkHeader"`
}

type v2DiffBackground struct {
	Added   string `json:"added"`
	Removed string `json:"removed"`
	Context string `json:"context"`
}

type v2DiffHighlight struct {
	Added   string `json:"added"`
	Removed string `json:"removed"`
}

type v2DiffLineNumberBackground struct {
	Added   string `json:"added"`
	Removed string `json:"removed"`
}

type v2DiffLineNumber struct {
	Text       string                      `json:"text"`
	Background *v2DiffLineNumberBackground `json:"background,omitempty"`
}

type v2Diff struct {
	Text       *v2DiffText       `json:"text,omitempty"`
	Background *v2DiffBackground `json:"background,omitempty"`
	Highlight  *v2DiffHighlight  `json:"highlight,omitempty"`
	LineNumber *v2DiffLineNumber `json:"lineNumber,omitempty"`
}

type v2Syntax struct {
	Comment     string `json:"comment"`
	Keyword     string `json:"keyword"`
	Function    string `json:"function"`
	Variable    string `json:"variable"`
	String      string `json:"string"`
	Number      string `json:"number"`
	Type        string `json:"type"`
	Operator    string `json:"operator"`
	Punctuation string `json:"punctuation"`
}

type v2Markdown struct {
	Text            string `json:"text"`
	Heading         string `json:"heading"`
	Link            string `json:"link"`
	LinkText        string `json:"linkText"`
	Code            string `json:"code"`
	BlockQuote      string `json:"blockQuote"`
	Emphasis        string `json:"emphasis"`
	Strong          string `json:"strong"`
	HorizontalRule  string `json:"horizontalRule"`
	ListItem        string `json:"listItem"`
	ListEnumeration string `json:"listEnumeration"`
	Image           string `json:"image"`
	ImageText       string `json:"imageText"`
	CodeBlock       string `json:"codeBlock"`
}

type v2DialogAction struct {
	Primary   *v2State `json:"primary,omitempty"`
	Secondary *v2State `json:"secondary,omitempty"`
}

type v2DialogBackground struct {
	Base   string          `json:"base"`
	Raised *v2Raised       `json:"raised,omitempty"`
	Action *v2DialogAction `json:"action,omitempty"`
}

type v2Dialog struct {
	Background *v2DialogBackground `json:"background,omitempty"`
}

// convertV2 turns resolved light and dark V1 tokens into a V2 theme. When both
// modes share a background and agree on their mode, the theme collapses to a
// single mode, which is how the client treats a one-mode V1 file.
func convertV2(light, dark *v1Resolved) (*v2Theme, error) {
	lightBackground, err := light.token("background")
	if err != nil {
		return nil, err
	}
	darkBackground, err := dark.token("background")
	if err != nil {
		return nil, err
	}

	theme := &v2Theme{Schema: v2Schema}

	if lightBackground.a > 0 && darkBackground.a > 0 && lightBackground.equals(darkBackground) {
		lightMode, err := modeOf(light)
		if err != nil {
			return nil, err
		}
		darkMode, err := modeOf(dark)
		if err != nil {
			return nil, err
		}
		if lightMode == darkMode {
			source := light
			if lightMode == themeTypeDark {
				source = dark
			}
			definition, err := migrateMode(source, lightMode)
			if err != nil {
				return nil, err
			}
			theme.Base = definition.withoutHue()
			if lightMode == themeTypeLight {
				theme.Light = lightOverrides(definition, light)
			} else {
				theme.Dark = &v2Mode{Hue: definition.Hue}
			}
			return theme, nil
		}
	}

	lightDefinition, err := migrateMode(light, themeTypeLight)
	if err != nil {
		return nil, err
	}
	darkDefinition, err := migrateMode(dark, themeTypeDark)
	if err != nil {
		return nil, err
	}
	theme.Base = lightDefinition.withoutHue()
	theme.Light = lightOverrides(lightDefinition, light)
	theme.Dark = darkDefinition
	return theme, nil
}

// lightOverrides builds the light mode: its hue palette plus a dialog surface
// that sits a step below the page, so rows can hover above it.
func lightOverrides(definition *v2Mode, theme *v1Resolved) *v2Mode {
	dialog := &v2Dialog{
		Background: &v2DialogBackground{
			Base:   "$hue.neutral.800",
			Raised: &v2Raised{High: "$hue.neutral.700"},
			Action: &v2DialogAction{
				Primary:   &v2State{Hovered: "$hue.neutral.600"},
				Secondary: &v2State{Hovered: "$hue.neutral.600"},
			},
		},
	}
	// A see-through panel would let the session show through the dialog, so the
	// first visible surface colour replaces the reference.
	if panel, err := theme.token("backgroundPanel"); err != nil || panel.a != 1 {
		dialog.Background.Base = dialogBase(theme)
	}
	return &v2Mode{Hue: definition.Hue, Dialog: dialog}
}

// migrateMode derives one mode's hue palette and token tree from V1 tokens.
// Text and background tokens become references into the neutral and interactive
// scales; the remaining tokens keep their literal colours until applyHueRefs
// turns exact scale matches into references.
func migrateMode(a *v1Resolved, mode string) (*v2Mode, error) {
	if missing := missingV2Tokens(a); len(missing) > 0 {
		return nil, fmt.Errorf("theme is missing tokens the V2 format needs: %s", strings.Join(missing, ", "))
	}

	neutral, err := neutralScaleFor(a, mode)
	if err != nil {
		return nil, err
	}

	classification := classifyHues(a)
	categorical := make([]string, 0, len(v2CategoricalTokens))
	seen := make(map[string]bool, len(v2CategoricalTokens))
	for _, token := range v2CategoricalTokens {
		hue, ok := classification.byToken[token]
		if !ok || seen[hue] {
			continue
		}
		seen[hue] = true
		categorical = append(categorical, hue)
	}
	if len(categorical) == 0 {
		categorical = []string{"neutral"}
	}

	hue := map[string]any{"gray": stepKeys(neutral.scale)}
	for _, name := range v2BaseHues {
		if pick, ok := classification.byHue[name]; ok {
			hue[name] = stepKeys(hueScaleFor(pick.color, mode, neutral))
		}
	}
	// A muted colour has no hue family, and primary wins collisions with
	// accent. Keep the original step 400 in both cases, as Desktop does.
	semantic := func(token string) any {
		name := classification.byToken[token]
		color, ok := a.tokens[token]
		if !ok || color.a == 0 {
			return "$hue.gray"
		}
		if pick, exists := classification.byHue[name]; exists && pick.color.equals(color) {
			return "$hue." + name
		}
		return stepKeys(hueScaleFor(color, mode, neutral))
	}
	hue["accent"] = semantic("accent")
	hue["interactive"] = semantic("primary")
	hue["neutral"] = "$hue.gray"

	errorColour, err := a.token("error")
	if err != nil {
		return nil, err
	}
	primary := "$hue.interactive.400"

	definition := &v2Mode{
		Hue:         hue,
		Categorical: categorical,
		Text: &v2Text{
			Base:  "$hue.neutral.100",
			Muted: "$hue.neutral.200",
			Faint: "$hue.neutral.300",
			Action: &v2Action{
				Primary:     &v2State{Base: "$text.base", Disabled: "$text.faint", Focused: "$text.base", Selected: primary},
				Secondary:   &v2State{Base: "$text.muted", Hovered: "$text.base", Focused: "$hue.interactive.200"},
				Destructive: &v2State{Base: selectedText(a, errorColour).hex(), Disabled: "$text.faint"},
			},
			Formfield: &v2State{
				Base:     "$text.base",
				Hovered:  primary,
				Focused:  primary,
				Pressed:  primary,
				Disabled: "$text.faint",
				Selected: primary,
			},
			Feedback: &v2Feedback{
				Error:   &v2FeedbackItem{Base: mustHex(a, "error")},
				Warning: &v2FeedbackItem{Base: mustHex(a, "warning")},
				Success: &v2FeedbackItem{Base: mustHex(a, "success")},
				Info:    &v2FeedbackItem{Base: mustHex(a, "info")},
			},
		},
		Background: &v2Background{
			Base:   "$hue.neutral.900",
			Raised: &v2Raised{Base: "$hue.neutral.700", High: "$hue.neutral.600", Max: "$hue.neutral.500"},
			Action: &v2Action{
				Primary:     &v2State{Base: "transparent", Hovered: "$hue.neutral.700", Focused: "$hue.interactive.600", Selected: "transparent"},
				Secondary:   &v2State{Base: "transparent"},
				Destructive: &v2State{Base: mustHex(a, "error")},
			},
			Formfield: &v2FeedbackItem{Base: "$background.base"},
			Feedback: &v2Feedback{
				Error:   &v2FeedbackItem{Base: "$background.base"},
				Warning: &v2FeedbackItem{Base: "$background.base"},
				Success: &v2FeedbackItem{Base: "$background.base"},
				Info:    &v2FeedbackItem{Base: "$background.base"},
			},
		},
		Border:    &v2Border{Base: mustHex(a, "border")},
		Scrollbar: &v2Scrollbar{Base: mustHex(a, "borderActive")},
		Diff: &v2Diff{
			Text: &v2DiffText{
				Added:      mustHex(a, "diffAdded"),
				Removed:    mustHex(a, "diffRemoved"),
				Context:    mustHex(a, "diffContext"),
				HunkHeader: mustHex(a, "diffHunkHeader"),
			},
			Background: &v2DiffBackground{
				Added:   mustHex(a, "diffAddedBg"),
				Removed: mustHex(a, "diffRemovedBg"),
				Context: mustHex(a, "diffContextBg"),
			},
			Highlight: &v2DiffHighlight{
				Added:   mustHex(a, "diffHighlightAdded"),
				Removed: mustHex(a, "diffHighlightRemoved"),
			},
			LineNumber: &v2DiffLineNumber{
				Text: mustHex(a, "diffLineNumber"),
				Background: &v2DiffLineNumberBackground{
					Added:   mustHex(a, "diffAddedLineNumberBg"),
					Removed: mustHex(a, "diffRemovedLineNumberBg"),
				},
			},
		},
		Syntax: &v2Syntax{
			Comment:     mustHex(a, "syntaxComment"),
			Keyword:     mustHex(a, "syntaxKeyword"),
			Function:    mustHex(a, "syntaxFunction"),
			Variable:    mustHex(a, "syntaxVariable"),
			String:      mustHex(a, "syntaxString"),
			Number:      mustHex(a, "syntaxNumber"),
			Type:        mustHex(a, "syntaxType"),
			Operator:    mustHex(a, "syntaxOperator"),
			Punctuation: mustHex(a, "syntaxPunctuation"),
		},
		Markdown: &v2Markdown{
			Text:            mustHex(a, "markdownText"),
			Heading:         mustHex(a, "markdownHeading"),
			Link:            mustHex(a, "markdownLink"),
			LinkText:        mustHex(a, "markdownLinkText"),
			Code:            mustHex(a, "markdownCode"),
			BlockQuote:      mustHex(a, "markdownBlockQuote"),
			Emphasis:        mustHex(a, "markdownEmph"),
			Strong:          mustHex(a, "markdownStrong"),
			HorizontalRule:  mustHex(a, "markdownHorizontalRule"),
			ListItem:        mustHex(a, "markdownListItem"),
			ListEnumeration: mustHex(a, "markdownListEnumeration"),
			Image:           mustHex(a, "markdownImage"),
			ImageText:       mustHex(a, "markdownImageText"),
			CodeBlock:       mustHex(a, "markdownCodeBlock"),
		},
		Dialog: &v2Dialog{
			Background: &v2DialogBackground{
				Base: dialogBase(a),
				Action: &v2DialogAction{
					Primary:   &v2State{Hovered: "$background.raised.max"},
					Secondary: &v2State{Hovered: "$background.raised.max"},
				},
			},
		},
	}

	definition.applyHueRefs()
	return definition, nil
}

// v2Neutral is the generated neutral scale plus what the readability guard
// needs to keep text legible on generated surfaces.
type v2Neutral struct {
	scale        map[int]string
	lightness    map[int]float64
	pageColor    oklab
	text         rgba
	pageContrast float64
}

// readable pulls a generated background back towards the page until text on it
// keeps enough contrast.
func (n *v2Neutral) readable(color oklab, share float64) oklab {
	target := math.Max(n.pageContrast*share, math.Min(v2MinimumSurfaceContrast, n.pageContrast*0.95))
	passes := func(amount float64) bool {
		candidate, err := fromHex(oklabToHex(mixOKLab(color, n.pageColor, amount)))
		if err != nil {
			return false
		}
		return contrast(n.text, candidate) >= target
	}
	if passes(0) {
		return color
	}
	if !passes(v2MaximumDimming) {
		return mixOKLab(color, n.pageColor, v2MaximumDimming)
	}
	low, high := 0.0, v2MaximumDimming
	for range 12 {
		amount := (low + high) / 2
		if passes(amount) {
			high = amount
		} else {
			low = amount
		}
	}
	return mixOKLab(color, n.pageColor, high)
}

// neutralScaleFor builds the neutral scale from the theme's own surfaces and
// inks, following the client's step profile for the mode. The page sits at
// step 900, raised surfaces at 700 to 500, and text at 100 to 300.
func neutralScaleFor(a *v1Resolved, mode string) (*v2Neutral, error) {
	profile := v2Profiles[mode]
	opaque := func(c rgba) bool { return c.toInts()[3] > 0 }

	background, err := a.token("background")
	if err != nil {
		return nil, err
	}
	panel, err := a.token("backgroundPanel")
	if err != nil {
		return nil, err
	}
	textColour, err := a.token("text")
	if err != nil {
		return nil, err
	}
	mutedColour, err := a.token("textMuted")
	if err != nil {
		return nil, err
	}

	// The element surface may be missing; the menu surface stands in for it.
	elementColour, elementOK := rgba{}, false
	if c, err := a.token("backgroundElement"); err == nil {
		elementColour, elementOK = c, true
	} else if c, err := a.token("backgroundMenu"); err == nil {
		elementColour, elementOK = c, true
	}

	type source struct {
		step  int
		color rgba
		ok    bool
	}
	sources := []source{
		{step: 900, color: background, ok: true},
		{step: 700, color: panel, ok: true},
		{step: 600, color: elementColour, ok: elementOK},
	}
	var reference *source
	for i := range sources {
		if sources[i].ok && opaque(sources[i].color) {
			reference = &sources[i]
			break
		}
	}

	var page oklab
	switch {
	case reference != nil:
		page = toOKLab(reference.color)
	case mode == themeTypeDark:
		page = toOKLab(fromInts(0, 0, 0, 255))
	default:
		page = toOKLab(fromInts(255, 255, 255, 255))
	}
	pageLightness := page.l
	if reference != nil {
		pageLightness -= profile.surface[reference.step]
	}

	tint := func(colours ...*rgba) oklab {
		for _, c := range colours {
			if c != nil && opaque(*c) {
				return toOKLab(*c)
			}
		}
		return page
	}
	var element *rgba
	if elementOK {
		element = &elementColour
	}
	surfaceTint := map[int]oklab{
		900: tint(&background, &panel, element),
		800: tint(&panel, &background, element),
		700: tint(&panel, &background, element),
		600: tint(element, &panel, &background),
		500: tint(element, &panel, &background),
		400: tint(element, &panel, &background),
	}

	text := toOKLab(textColour)
	pageColor := surfaceTint[900]
	pageColor.l = pageLightness

	neutral := &v2Neutral{pageColor: pageColor, text: textColour}
	if pageHex, err := fromHex(oklabToHex(pageColor)); err == nil {
		neutral.pageContrast = contrast(textColour, pageHex)
	}

	scale := make(map[int]string, len(v2Steps))
	lightness := make(map[int]float64, len(v2Steps))
	planned := make(map[int]float64, len(v2Steps))

	for _, step := range []int{800, 700, 600, 500, 400} {
		generated := surfaceTint[step]
		generated.l = pageLightness + profile.surface[step]
		color := generated
		if step != 400 {
			color = neutral.readable(generated, profile.readable[step])
		}
		planned[step] = generated.l
		lightness[step] = color.l
		scale[step] = oklabToHex(color)
	}
	lightness[900] = pageLightness
	scale[900] = background.hex()

	// Transparent V1 surfaces stay transparent so the terminal shows through.
	for _, pair := range []struct {
		step  int
		color rgba
	}{
		{step: 800, color: panel},
		{step: 700, color: panel},
		{step: 600, color: elementColour},
	} {
		if !opaque(pair.color) {
			scale[pair.step] = pair.color.hex()
		}
	}

	lightness[100] = text.l
	scale[100] = textColour.hex()
	for _, step := range []int{200, 300} {
		generated := mixOKLab(pageColor, text, profile.text[step])
		lightness[step] = generated.l
		scale[step] = oklabToHex(generated)
	}

	// Keep the theme's own muted text on whichever text step it is closest to.
	muted := toOKLab(mutedColour)
	mutedStep := 200
	if math.Abs(muted.l-lightness[200]) > math.Abs(muted.l-lightness[300]) {
		mutedStep = 300
	}
	lightness[mutedStep] = muted.l
	scale[mutedStep] = mutedColour.hex()

	// Chromatic steps keep their place relative to the profile, so the planned
	// (pre-dimming) lightness wins for the surface steps.
	for step, value := range planned {
		lightness[step] = value
	}

	neutral.scale = scale
	neutral.lightness = lightness
	return neutral, nil
}

// hueScaleFor builds a nine-step scale from one colour. Step 400 is the colour
// itself; the other steps follow the mode's profile relative to the neutral
// scale, and the darker steps are pulled back until text stays readable.
func hueScaleFor(color rgba, mode string, neutral *v2Neutral) map[int]string {
	profile := v2Profiles[mode]
	anchor := toOKLab(color)
	alpha := color.toInts()[3]

	generate := func(generated oklab) string {
		value := oklabToHex(generated)
		if alpha == 255 {
			return value
		}
		return value + fmt.Sprintf("%02x", alpha)
	}
	lightness := func(step int) float64 {
		return neutral.lightness[step] + profile.hueLightness[step]
	}

	steps := make(map[int]string, len(v2Steps))
	for _, step := range v2Steps {
		if step == 400 {
			steps[step] = color.hex()
			continue
		}
		generated := oklab{
			l: lightness(step),
			c: anchor.c * profile.hueChroma[step],
			h: anchor.h,
		}
		if step == 500 {
			generated.l = anchor.l + (lightness(600)-anchor.l)*profile.hueMid
		}
		switch step {
		case 600, 700, 800, 900:
			steps[step] = generate(neutral.readable(generated, profile.readableHue[step]))
		default:
			steps[step] = generate(generated)
		}
	}
	return steps
}

// mixOKLab blends two OKLCH colours, taking the short way round the hue wheel
// and falling back to the other colour's hue when one of them is achromatic.
func mixOKLab(start, end oklab, amount float64) oklab {
	startHue := start.h
	if start.c <= 0.002 {
		startHue = end.h
	}
	endHue := end.h
	if end.c <= 0.002 {
		endHue = startHue
	}
	hue := math.Mod(math.Mod(endHue-startHue, 360)+540, 360) - 180
	return oklab{
		l: start.l + (end.l-start.l)*amount,
		c: start.c + (end.c-start.c)*amount,
		h: startHue + hue*amount,
	}
}

// stepKeys converts a scale keyed by step to the string keys JSON needs.
func stepKeys(scale map[int]string) map[string]string {
	out := make(map[string]string, len(scale))
	for step, value := range scale {
		out[strconv.Itoa(step)] = value
	}
	return out
}

// modeOf reports whether a resolved palette reads as light or dark.
func modeOf(a *v1Resolved) (string, error) {
	text, err := a.token("text")
	if err != nil {
		return "", err
	}
	background, err := a.token("background")
	if err != nil {
		return "", err
	}
	if text.luminance() > background.luminance() {
		return themeTypeDark, nil
	}
	return themeTypeLight, nil
}

// v2RequiredTokens are the V1 tokens the V2 conversion reads. Tokens with a
// defined fallback (accent, secondary, backgroundMenu, selectedListItemText)
// are left out because the conversion degrades gracefully without them.
var v2RequiredTokens = []string{
	"background", "backgroundPanel", "text", "textMuted",
	"primary", "error", "success", "warning", "info",
	"border", "borderActive",
	"diffAdded", "diffRemoved", "diffContext", "diffHunkHeader",
	"diffAddedBg", "diffRemovedBg", "diffContextBg",
	"diffHighlightAdded", "diffHighlightRemoved",
	"diffLineNumber", "diffAddedLineNumberBg", "diffRemovedLineNumberBg",
	"syntaxComment", "syntaxKeyword", "syntaxFunction", "syntaxVariable",
	"syntaxString", "syntaxNumber", "syntaxType", "syntaxOperator", "syntaxPunctuation",
	"markdownText", "markdownHeading", "markdownLink", "markdownLinkText",
	"markdownCode", "markdownBlockQuote", "markdownEmph", "markdownStrong",
	"markdownHorizontalRule", "markdownListItem", "markdownListEnumeration",
	"markdownImage", "markdownImageText", "markdownCodeBlock",
}

// missingV2Tokens lists the required tokens a theme does not provide, so a
// hand-written template fails once with everything it has to add.
func missingV2Tokens(a *v1Resolved) []string {
	var missing []string
	for _, name := range v2RequiredTokens {
		if _, ok := a.tokens[name]; !ok {
			missing = append(missing, name)
		}
	}
	if _, ok := a.tokens["backgroundElement"]; !ok {
		if _, ok := a.tokens["backgroundMenu"]; !ok {
			missing = append(missing, "backgroundElement")
		}
	}
	return missing
}

// mustHex reads a token as a hex string. Callers check missingV2Tokens first,
// so a missing token cannot reach here.
func mustHex(a *v1Resolved, name string) string {
	c, err := a.token(name)
	if err != nil {
		return ""
	}
	return c.hex()
}

// selectedText picks the ink used on top of a coloured surface. A theme may
// name it explicitly; otherwise the background is used, or black or white when
// the background is fully transparent.
func selectedText(a *v1Resolved, ink rgba) rgba {
	if a.hasSelectedListItemText {
		if c, err := a.token("selectedListItemText"); err == nil {
			return c
		}
	}
	if background, err := a.token("background"); err == nil && background.a != 0 {
		return background
	}
	if ink.luminance() > 0.5 {
		return fromInts(0, 0, 0, 255)
	}
	return fromInts(255, 255, 255, 255)
}

// dialogBase decides which surface dialogs sit on. An opaque panel colour means
// the raised surface is enough; otherwise the first visible surface colour is
// written out literally.
func dialogBase(a *v1Resolved) string {
	if panel, err := a.token("backgroundPanel"); err == nil && panel.a == 1 {
		return "$background.raised.base"
	}
	for _, name := range []string{"backgroundPanel", "backgroundMenu", "backgroundElement", "background"} {
		c, err := a.token(name)
		if err != nil {
			continue
		}
		if c.a > 0 {
			return c.hexOpaque()
		}
	}
	if text, err := a.token("text"); err == nil && text.luminance() > 0.5 {
		return "#000000"
	}
	return "#ffffff"
}

// huePick is the colour a hue family takes, with its distance from the
// reference hue that claimed it.
type huePick struct {
	color    rgba
	distance float64
}

type hueClassification struct {
	byHue   map[string]huePick
	byToken map[string]string
}

// classifyHues assigns the semantic tokens to base hue families. The closest
// colour wins each family, except that accent and primary always own the family
// nearest to them.
func classifyHues(a *v1Resolved) hueClassification {
	out := hueClassification{
		byHue:   make(map[string]huePick, len(v2BaseHues)),
		byToken: make(map[string]string, len(v2ClassifyTokens)),
	}

	claim := func(token string, force bool) {
		c, err := a.token(token)
		if err != nil {
			return
		}
		name, distance, ok := nearestHue(c)
		if !ok {
			return
		}
		if existing, exists := out.byHue[name]; exists && !force && existing.distance <= distance {
			out.byToken[token] = name
			return
		}
		out.byHue[name] = huePick{color: c, distance: distance}
		out.byToken[token] = name
	}

	for _, token := range v2ClassifyTokens {
		claim(token, false)
	}
	for _, token := range []string{"accent", "primary"} {
		claim(token, true)
	}

	return out
}

// nearestHue finds the base hue family closest to a colour. Greys and fully
// transparent colours belong to no family.
func nearestHue(c rgba) (string, float64, bool) {
	lab := toOKLab(c)
	if c.toInts()[3] == 0 || lab.c < v2MinChroma {
		return "", 0, false
	}
	reference := v2ReferenceHueAngles[themeTypeDark]
	if lab.l >= v2LightLightness {
		reference = v2ReferenceHueAngles[themeTypeLight]
	}

	type candidate struct {
		name     string
		distance float64
	}
	candidates := make([]candidate, 0, len(v2BaseHues))
	for _, name := range v2BaseHues {
		d := math.Abs(lab.h - reference[name])
		candidates = append(candidates, candidate{name: name, distance: math.Min(d, 360-d)})
	}
	// A stable sort keeps the declared hue order when two families tie.
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].distance < candidates[j].distance
	})
	return candidates[0].name, candidates[0].distance, true
}

var hueAliasPattern = regexp.MustCompile(`^\$hue\.([^.]+)$`)

// applyHueRefs rewrites literal token colours that match a step of the mode's
// own hue scales into $hue references. Sharing references keeps a theme
// editable: changing one scale step recolours every token that points at it.
func (m *v2Mode) applyHueRefs() {
	if len(m.Hue) == 0 {
		return
	}
	steps := resolveHueSteps(m.Hue)

	lookup := make(map[string]string)
	assign := func(name string, force bool) {
		scale, ok := steps[name]
		if !ok {
			return
		}
		for _, step := range v2Steps {
			hex, ok := scale[strconv.Itoa(step)]
			if !ok || hex == "" {
				continue
			}
			key := strings.ToLower(hex)
			if !force {
				if _, exists := lookup[key]; exists {
					continue
				}
			}
			lookup[key] = fmt.Sprintf("$hue.%s.%d", name, step)
		}
	}

	// Base hues claim a colour first; the aliases are applied last so a colour
	// shared with a base hue resolves through the alias the tokens use.
	for _, name := range v2BaseHues {
		assign(name, false)
	}
	assign("gray", false)
	for _, name := range []string{"accent", "interactive", "neutral"} {
		assign(name, true)
	}

	for _, group := range []any{m.Text, m.Background, m.Border, m.Scrollbar, m.Diff, m.Syntax, m.Markdown, m.Dialog} {
		mapHueRefs(reflect.ValueOf(group), lookup)
	}
}

// resolveHueSteps follows hue aliases to their scale, guarding against a cycle
// between two aliases.
func resolveHueSteps(hue map[string]any) map[string]map[string]string {
	resolved := make(map[string]map[string]string, len(hue))

	var resolve func(name string, stack []string) map[string]string
	resolve = func(name string, stack []string) map[string]string {
		if scale, ok := resolved[name]; ok {
			return scale
		}
		for _, seen := range stack {
			if seen == name {
				return nil
			}
		}
		raw, ok := hue[name]
		if !ok || raw == nil {
			return nil
		}
		switch value := raw.(type) {
		case map[string]string:
			resolved[name] = value
			return value
		case string:
			match := hueAliasPattern.FindStringSubmatch(value)
			if match == nil {
				return nil
			}
			scale := resolve(match[1], append(stack, name))
			if scale != nil {
				resolved[name] = scale
			}
			return scale
		}
		return nil
	}

	for name := range hue {
		resolve(name, nil)
	}
	return resolved
}

// mapHueRefs walks a token group and rewrites every string that names a hue
// step. Groups are plain structs of strings, so reflection keeps the walk short
// without giving up type safety on the shapes themselves.
func mapHueRefs(v reflect.Value, lookup map[string]string) {
	switch v.Kind() {
	case reflect.String:
		if !v.CanSet() {
			return
		}
		if ref, ok := lookup[strings.ToLower(v.String())]; ok {
			v.SetString(ref)
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			mapHueRefs(v.Elem(), lookup)
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				mapHueRefs(v.Field(i), lookup)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			mapHueRefs(v.Index(i), lookup)
		}
	}
}
