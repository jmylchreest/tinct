package recolour

import (
	"encoding/json"
	"testing"
)

func TestTextOptionSpellings(t *testing.T) {
	for _, prefix := range []string{"recolour.", "recolor."} {
		_, opts, err := Parse([]byte("background=#101010\nforeground=#eeeeee\n" + prefix + "scope=exterior\n"))
		if err != nil {
			t.Fatalf("%s: %v", prefix, err)
		}
		if opts["scope"] != "exterior" {
			t.Fatalf("%s: scope = %q", prefix, opts["scope"])
		}
	}
}

func TestJSONOptionSpellings(t *testing.T) {
	base, _, err := Parse([]byte("background=#101010\nforeground=#eeeeee\n"))
	if err != nil {
		t.Fatal(err)
	}
	palette, err := base.ToJSON()
	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{"recolour", "recolor"} {
		var doc map[string]any
		if err := json.Unmarshal(palette, &doc); err != nil {
			t.Fatal(err)
		}
		doc[key] = map[string]any{"strength": "0.5"}
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		_, opts, err := Parse(data)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if opts["strength"] != "0.5" {
			t.Fatalf("%s: strength = %q", key, opts["strength"])
		}
	}
}

func TestShadowBoolean(t *testing.T) {
	palette := `{"colours":{"background":{"hex":"#101010"},"foreground":{"hex":"#eeeeee"}}`
	_, opts, err := Parse([]byte(palette + `,"recolour":{"shadow":false}}`))
	if err != nil {
		t.Fatal(err)
	}
	if opts["shadow"] != "off" {
		t.Fatalf("shadow = %q, want off", opts["shadow"])
	}
	if _, _, err := Parse([]byte(palette + `,"recolour":{"shadow":true}}`)); err == nil {
		t.Fatal("shadow true is not a level and must fail")
	}
	if got := OptionValue("strength", false); got != "false" {
		t.Fatalf("boolean for a numeric option = %q", got)
	}
}

func TestJSONOptionSpellingsConflict(t *testing.T) {
	base, _, err := Parse([]byte("background=#101010\nforeground=#eeeeee\n"))
	if err != nil {
		t.Fatal(err)
	}
	palette, err := base.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(palette, &doc); err != nil {
		t.Fatal(err)
	}
	doc["recolour"] = map[string]any{"strength": "0.5"}
	doc["recolor"] = map[string]any{"strength": "0.6"}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Parse(data); err == nil {
		t.Fatal("setting both spellings must fail")
	}
}
