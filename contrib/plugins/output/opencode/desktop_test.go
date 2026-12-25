package main

import (
	"encoding/json"
	"sort"
	"testing"
)

func TestBuildDesktopThemeFromDualPalette(t *testing.T) {
	theme, err := buildDesktopThemeFile(
		readTestdata(t, "v1-dark.json"),
		readTestdata(t, "v1-light.json"),
		"dark",
		"light",
	)
	if err != nil {
		t.Fatalf("buildDesktopThemeFile: %v", err)
	}

	if theme.ID != desktopThemeID {
		t.Errorf("id = %q, want %q", theme.ID, desktopThemeID)
	}
	if theme.Name != desktopThemeName {
		t.Errorf("name = %q, want %q", theme.Name, desktopThemeName)
	}

	checkDesktopVariant(t, "light", theme.Light, resolvedFixture(t, "v1-light.json", "light"))
	checkDesktopVariant(t, "dark", theme.Dark, resolvedFixture(t, "v1-dark.json", "dark"))
}

func checkDesktopVariant(t *testing.T, label string, variant desktopVariant, tokens *v1Resolved) {
	t.Helper()
	if variant.Seeds == nil {
		t.Fatalf("%s: seeds are missing", label)
	}
	if variant.Palette == nil {
		t.Fatalf("%s: palette is missing", label)
	}

	// Seeds are documented as plain #rrggbb, so compare against the opaque form.
	expectOpaque := func(field, got, token string) {
		t.Helper()
		c, err := tokens.token(token)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if want := c.hexOpaque(); got != want {
			t.Errorf("%s %s = %q, want %q", label, field, got, want)
		}
	}
	expect := func(field, got, token string) {
		t.Helper()
		want, err := tokens.hex(token)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if got != want {
			t.Errorf("%s %s = %q, want %q", label, field, got, want)
		}
	}

	expectOpaque("seeds.neutral", variant.Seeds.Neutral, "background")
	expectOpaque("seeds.primary", variant.Seeds.Primary, "primary")
	expectOpaque("seeds.success", variant.Seeds.Success, "success")
	expectOpaque("seeds.warning", variant.Seeds.Warning, "warning")
	expectOpaque("seeds.error", variant.Seeds.Error, "error")
	expectOpaque("seeds.info", variant.Seeds.Info, "info")
	expectOpaque("seeds.interactive", variant.Seeds.Interactive, "primary")
	expectOpaque("seeds.diffAdd", variant.Seeds.DiffAdd, "diffAdded")
	expectOpaque("seeds.diffDelete", variant.Seeds.DiffDelete, "diffRemoved")

	expect("palette.neutral", variant.Palette.Neutral, "background")
	expect("palette.ink", variant.Palette.Ink, "text")
	expect("palette.primary", variant.Palette.Primary, "primary")
	expect("palette.success", variant.Palette.Success, "success")
	expect("palette.warning", variant.Palette.Warning, "warning")
	expect("palette.error", variant.Palette.Error, "error")
	expect("palette.info", variant.Palette.Info, "info")
	expect("palette.accent", variant.Palette.Accent, "accent")
	expect("palette.interactive", variant.Palette.Interactive, "primary")
	expect("palette.diffAdd", variant.Palette.DiffAdd, "diffAdded")
	expect("palette.diffDelete", variant.Palette.DiffDelete, "diffRemoved")
}

func TestBuildDesktopThemeSinglePalette(t *testing.T) {
	theme, err := buildDesktopThemeFile(readTestdata(t, "v1-dark.json"), nil, "dark", "")
	if err != nil {
		t.Fatalf("buildDesktopThemeFile: %v", err)
	}

	dark := resolvedFixture(t, "v1-dark.json", "dark")
	checkDesktopVariant(t, "dark", theme.Dark, dark)

	// The Desktop app needs both variants, so the light one is derived by
	// swapping the palette's background and ink and keeping the rest.
	if theme.Light.Seeds == nil || theme.Light.Palette == nil {
		t.Fatal("light variant is missing seeds or palette")
	}
	background, err := dark.token("background")
	if err != nil {
		t.Fatal(err)
	}
	text, err := dark.token("text")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := theme.Light.Palette.Neutral, text.hex(); got != want {
		t.Errorf("light palette.neutral = %q, want the dark theme's text %q", got, want)
	}
	if got, want := theme.Light.Palette.Ink, background.hex(); got != want {
		t.Errorf("light palette.ink = %q, want the dark theme's background %q", got, want)
	}
	if theme.Light.Seeds.Primary != theme.Dark.Seeds.Primary {
		t.Error("the derived variant should keep the semantic colours")
	}
}

func TestDesktopThemeJSONShape(t *testing.T) {
	theme, err := buildDesktopThemeFile(
		readTestdata(t, "v1-dark.json"),
		readTestdata(t, "v1-light.json"),
		"dark",
		"light",
	)
	if err != nil {
		t.Fatalf("buildDesktopThemeFile: %v", err)
	}

	encoded, err := json.Marshal(theme)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(encoded, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got := sortedKeys(doc); !equalStrings(got, []string{"dark", "id", "light", "name"}) {
		t.Errorf("top-level keys = %v, want id, name, light and dark", got)
	}
	for _, mode := range []string{"light", "dark"} {
		variant, ok := doc[mode].(map[string]any)
		if !ok {
			t.Fatalf("%s is not an object", mode)
		}
		if got := sortedKeys(variant); !equalStrings(got, []string{"palette", "seeds"}) {
			t.Errorf("%s keys = %v, want seeds and palette", mode, got)
		}
	}
}

func sortedKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
