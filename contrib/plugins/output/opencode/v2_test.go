package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// The golden files in testdata were produced by the OpenCode 2.6.7 client's default
// V1 to V2 conversion, its new-designs migration. A mismatch here means this port has drifted from the
// client, not from an arbitrary expectation, so regenerate the goldens with a
// current client before changing the conversion on purpose.

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read testdata/%s: %v", name, err)
	}
	return data
}

func resolvedFixture(t *testing.T, name, mode string) *v1Resolved {
	t.Helper()
	doc, err := parseV1Theme(readTestdata(t, name))
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	resolved, err := resolveV1(doc, mode)
	if err != nil {
		t.Fatalf("resolve %s: %v", name, err)
	}
	return resolved
}

func TestConvertV2MatchesClient(t *testing.T) {
	cases := []struct {
		name          string
		primary       string
		primaryType   string
		alternate     string
		alternateType string
		golden        string
	}{
		{name: "dark", primary: "v1-dark.json", primaryType: "dark", golden: "v2-dark.json"},
		{name: "light", primary: "v1-light.json", primaryType: "light", golden: "v2-light.json"},
		{
			name:          "dual",
			primary:       "v1-dark.json",
			primaryType:   "dark",
			alternate:     "v1-light.json",
			alternateType: "light",
			golden:        "v2-dual.json",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			primary := readTestdata(t, tc.primary)
			var alternate []byte
			if tc.alternate != "" {
				alternate = readTestdata(t, tc.alternate)
			}

			theme, err := buildV2Theme(primary, alternate, tc.primaryType, tc.alternateType)
			if err != nil {
				t.Fatalf("buildV2Theme: %v", err)
			}

			got, err := json.Marshal(theme)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var gotAny, wantAny any
			if err := json.Unmarshal(got, &gotAny); err != nil {
				t.Fatalf("unmarshal generated theme: %v", err)
			}
			if err := json.Unmarshal(readTestdata(t, tc.golden), &wantAny); err != nil {
				t.Fatalf("unmarshal golden: %v", err)
			}

			// $schema is our addition; the client does not write one.
			if object, ok := gotAny.(map[string]any); ok {
				delete(object, "$schema")
			}

			if diff := firstDifference("", gotAny, wantAny); diff != "" {
				t.Errorf("V2 theme differs from client golden %s: %s", tc.golden, diff)
			}
		})
	}
}

func TestConvertV2Structure(t *testing.T) {
	cases := []struct {
		name          string
		primary       string
		primaryType   string
		alternate     string
		alternateType string
		wantModes     []string
	}{
		{name: "dark", primary: "v1-dark.json", primaryType: "dark", wantModes: []string{"dark"}},
		{name: "light", primary: "v1-light.json", primaryType: "light", wantModes: []string{"light"}},
		{
			name:          "dual",
			primary:       "v1-dark.json",
			primaryType:   "dark",
			alternate:     "v1-light.json",
			alternateType: "light",
			wantModes:     []string{"light", "dark"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var alternate []byte
			if tc.alternate != "" {
				alternate = readTestdata(t, tc.alternate)
			}
			theme, err := buildV2Theme(readTestdata(t, tc.primary), alternate, tc.primaryType, tc.alternateType)
			if err != nil {
				t.Fatalf("buildV2Theme: %v", err)
			}
			encoded, err := json.Marshal(theme)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var doc map[string]any
			if err := json.Unmarshal(encoded, &doc); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if _, ok := doc["base"].(map[string]any); !ok {
				t.Fatal("theme is missing a base token tree")
			}
			for _, mode := range []string{"light", "dark"} {
				_, present := doc[mode]
				want := false
				for _, m := range tc.wantModes {
					if m == mode {
						want = true
					}
				}
				if present != want {
					t.Errorf("mode %q present=%t, want %t", mode, present, want)
				}
			}

			validateV2Theme(t, doc)
		})
	}
}

// validateV2Theme checks the invariants the client enforces when it loads a
// theme: the three semantic hues exist in every mode, hue scales are complete,
// and every $hue reference resolves once the base and the mode are merged.
func validateV2Theme(t *testing.T, doc map[string]any) {
	t.Helper()

	base, _ := doc["base"].(map[string]any)
	if base == nil {
		t.Fatal("base is not an object")
	}
	if categorical, _ := base["categorical"].([]any); len(categorical) == 0 {
		t.Error("base.categorical is empty")
	}

	modes := map[string]map[string]any{}
	for _, name := range []string{"light", "dark"} {
		if mode, ok := doc[name].(map[string]any); ok {
			modes[name] = mode
		}
	}
	if len(modes) == 0 {
		t.Fatal("theme defines no mode")
	}

	groups := []string{"text", "background", "border", "scrollbar", "diff", "syntax", "markdown", "@dialog"}

	for name, mode := range modes {
		hue, _ := mode["hue"].(map[string]any)
		if hue == nil {
			t.Errorf("%s.hue is missing", name)
			continue
		}
		for _, required := range []string{"accent", "interactive", "neutral"} {
			if _, ok := hue[required]; !ok {
				t.Errorf("%s.hue is missing the required %q hue", name, required)
			}
		}
		for hueName, raw := range hue {
			switch value := raw.(type) {
			case string:
				if !strings.HasPrefix(value, "$hue.") {
					t.Errorf("%s.hue.%s is neither a scale nor an alias: %q", name, hueName, value)
				}
			case map[string]any:
				if len(value) != len(v2Steps) {
					t.Errorf("%s.hue.%s has %d steps, want %d", name, hueName, len(value), len(v2Steps))
				}
				for step, hex := range value {
					text, _ := hex.(string)
					if !strings.HasPrefix(text, "#") || (len(text) != 7 && len(text) != 9) {
						t.Errorf("%s.hue.%s.%s is not a hex colour: %v", name, hueName, step, hex)
					}
				}
			default:
				t.Errorf("%s.hue.%s has unexpected type %T", name, hueName, raw)
			}
		}

		// The client merges the base with the mode before resolving, so a mode
		// that overrides a group replaces the base's references for that group.
		categorical := mode["categorical"]
		if categorical == nil {
			categorical = base["categorical"]
		}
		if entries, ok := categorical.([]any); ok {
			for _, entry := range entries {
				hueName, _ := entry.(string)
				if _, ok := hue[hueName]; !ok {
					t.Errorf("%s categorical hue %q is not defined in %s.hue", name, hueName, name)
				}
			}
		}

		for _, group := range groups {
			tokens := mode[group]
			if tokens == nil {
				tokens = base[group]
			}
			if tokens == nil {
				continue
			}
			for _, ref := range collectHueRefs(tokens) {
				if !hueRefResolves(hue, ref) {
					t.Errorf("%s %s references %s, which %s.hue does not define", name, group, ref, name)
				}
			}
		}
	}
}

func collectHueRefs(value any) []string {
	var refs []string
	var walk func(v any)
	walk = func(v any) {
		switch typed := v.(type) {
		case string:
			if strings.HasPrefix(typed, "$hue.") {
				refs = append(refs, typed)
			}
		case map[string]any:
			for _, item := range typed {
				walk(item)
			}
		case []any:
			for _, item := range typed {
				walk(item)
			}
		}
	}
	walk(value)
	return refs
}

func hueRefResolves(hue map[string]any, ref string) bool {
	parts := strings.Split(strings.TrimPrefix(ref, "$hue."), ".")
	if len(parts) == 0 || parts[0] == "" {
		return false
	}
	name := parts[0]
	for range 8 {
		raw, ok := hue[name]
		if !ok {
			return false
		}
		switch value := raw.(type) {
		case string:
			alias := strings.TrimPrefix(value, "$hue.")
			if alias == name || alias == "" {
				return false
			}
			name = alias
			continue
		case map[string]any:
			if len(parts) == 1 {
				return true
			}
			_, ok := value[parts[1]]
			return ok
		default:
			return false
		}
	}
	return false
}

// firstDifference reports the first path where two decoded JSON trees differ,
// which keeps a parity failure readable without dumping two whole themes.
func firstDifference(path string, got, want any) string {
	switch g := got.(type) {
	case map[string]any:
		w, ok := want.(map[string]any)
		if !ok {
			return fmt.Sprintf("%s: got an object, want %T", path, want)
		}
		keys := make([]string, 0, len(g)+len(w))
		seen := make(map[string]bool, len(g)+len(w))
		for key := range g {
			if !seen[key] {
				keys = append(keys, key)
				seen[key] = true
			}
		}
		for key := range w {
			if !seen[key] {
				keys = append(keys, key)
				seen[key] = true
			}
		}
		sort.Strings(keys)
		for _, key := range keys {
			gotValue, gotOK := g[key]
			wantValue, wantOK := w[key]
			switch {
			case !gotOK:
				return fmt.Sprintf("%s.%s: missing (want %v)", path, key, wantValue)
			case !wantOK:
				return fmt.Sprintf("%s.%s: unexpected (got %v)", path, key, gotValue)
			}
			if diff := firstDifference(path+"."+key, gotValue, wantValue); diff != "" {
				return diff
			}
		}
		return ""
	case []any:
		w, ok := want.([]any)
		if !ok {
			return fmt.Sprintf("%s: got an array, want %T", path, want)
		}
		if len(g) != len(w) {
			return fmt.Sprintf("%s: got %d items, want %d", path, len(g), len(w))
		}
		for i := range g {
			if diff := firstDifference(fmt.Sprintf("%s[%d]", path, i), g[i], w[i]); diff != "" {
				return diff
			}
		}
		return ""
	default:
		if !reflect.DeepEqual(got, want) {
			return fmt.Sprintf("%s: got %v, want %v", path, got, want)
		}
		return ""
	}
}

func TestResolveV1ReportsMissingTokens(t *testing.T) {
	doc := v1Theme{
		Defs:  map[string]any{"background": "#000000"},
		Theme: map[string]any{"background": "background", "text": "foreground"},
	}
	if _, err := resolveV1(doc, "dark"); err == nil {
		t.Fatal("expected an error for an unresolved reference")
	}

	doc.Theme["text"] = "#ffffff"
	resolved, err := resolveV1(doc, "dark")
	if err != nil {
		t.Fatalf("resolveV1: %v", err)
	}
	if _, err := resolved.token("primary"); err == nil {
		t.Error("expected a missing-token error for primary")
	}
}

func TestConvertV2ReportsMissingTokens(t *testing.T) {
	doc := v1Theme{
		Defs: map[string]any{
			"background": "#1e1e2e",
			"foreground": "#cdd6f4",
		},
		Theme: map[string]any{
			"background": "background",
			"text":       "foreground",
			"primary":    "foreground",
			"error":      "foreground",
		},
	}
	resolved, err := resolveV1(doc, "dark")
	if err != nil {
		t.Fatalf("resolveV1: %v", err)
	}
	_, err = convertV2(resolved, resolved)
	if err == nil {
		t.Fatal("expected an error listing the tokens the V2 format needs")
	}
	for _, want := range []string{"textMuted", "syntaxKeyword", "markdownText"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should name the missing token %q, got %v", want, err)
		}
	}
}

func TestSemanticHuesMatchDesktop(t *testing.T) {
	for _, mode := range []string{"dark", "light"} {
		for _, pair := range [][2]string{{"#fac575", "#a6aab6"}, {"#222222", "#ababab"}, {"#ff0000", "#ee0000"}} {
			a := resolvedFixture(t, "v1-"+mode+".json", mode)
			for i, key := range []string{"primary", "accent"} {
				c, err := fromHex(pair[i])
				if err != nil {
					t.Fatal(err)
				}
				a.tokens[key] = c
			}
			desktop, err := desktopVariantFrom(a)
			if err != nil {
				t.Fatal(err)
			}
			view, err := migrateMode(a, mode)
			if err != nil {
				t.Fatal(err)
			}
			hues := resolveHueSteps(view.Hue)
			for name, want := range map[string]string{"interactive": desktop.Palette.Interactive, "accent": desktop.Palette.Accent} {
				if got := hues[name]["400"]; got != want {
					t.Errorf("%s %s got %s, Desktop uses %s", mode, name, got, want)
				}
			}
		}
	}
}
