package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// v1Theme is an OpenCode V1 theme document: a defs table of named colours plus
// a theme table whose values reference defs, hold hex colours, hold indexed
// numbers, or hold per-mode objects with light and dark keys.
type v1Theme struct {
	Defs  map[string]any `json:"defs"`
	Theme map[string]any `json:"theme"`
}

func parseV1Theme(data []byte) (v1Theme, error) {
	var doc v1Theme
	if err := json.Unmarshal(data, &doc); err != nil {
		return v1Theme{}, fmt.Errorf("parse V1 theme: %w", err)
	}
	if doc.Theme == nil {
		return v1Theme{}, fmt.Errorf("parse V1 theme: missing theme section")
	}
	return doc, nil
}

// v1Resolved is a V1 theme with every token resolved to a colour for one mode.
// selectedListItemText and backgroundMenu are always present here, defaulted
// the way the client defaults them, because the V2 conversion reads both.
type v1Resolved struct {
	tokens                  map[string]rgba
	hasSelectedListItemText bool
}

func (r *v1Resolved) token(name string) (rgba, error) {
	c, ok := r.tokens[name]
	if !ok {
		return rgba{}, fmt.Errorf("theme token %q is missing", name)
	}
	return c, nil
}

func (r *v1Resolved) hex(name string) (string, error) {
	c, err := r.token(name)
	if err != nil {
		return "", err
	}
	return c.hex(), nil
}

// resolveV1 resolves every token for one mode ("light" or "dark"). It follows
// the client's rules: defs win over theme entries, references may chain, and a
// reference cycle or a missing name is an error rather than a silent default.
func resolveV1(doc v1Theme, mode string) (*v1Resolved, error) {
	out := make(map[string]rgba, len(doc.Theme)+2)
	for name, raw := range doc.Theme {
		switch name {
		case "selectedListItemText", "backgroundMenu", "thinkingOpacity":
			// Handled below so the defaults match the client.
			continue
		}
		c, err := resolveV1Value(doc, raw, mode, nil)
		if err != nil {
			return nil, fmt.Errorf("theme.%s: %w", name, err)
		}
		out[name] = c
	}

	resolved := &v1Resolved{tokens: out}

	// The client defaults both optional tokens to a sibling and then reads them
	// unconditionally, so a theme that omits the sibling fails later with a
	// missing-token error rather than silently picking black.
	if raw, ok := doc.Theme["selectedListItemText"]; ok {
		c, err := resolveV1Value(doc, raw, mode, nil)
		if err != nil {
			return nil, fmt.Errorf("theme.selectedListItemText: %w", err)
		}
		out["selectedListItemText"] = c
		resolved.hasSelectedListItemText = true
	} else if background, ok := out["background"]; ok {
		out["selectedListItemText"] = background
	}

	if raw, ok := doc.Theme["backgroundMenu"]; ok && truthy(raw) {
		c, err := resolveV1Value(doc, raw, mode, nil)
		if err != nil {
			return nil, fmt.Errorf("theme.backgroundMenu: %w", err)
		}
		out["backgroundMenu"] = c
	} else if element, ok := out["backgroundElement"]; ok {
		out["backgroundMenu"] = element
	}

	return resolved, nil
}

// resolveV1Value walks one token value. stack carries the reference chain so a
// cycle reports the path instead of recursing forever.
func resolveV1Value(doc v1Theme, raw any, mode string, stack []string) (rgba, error) {
	switch v := raw.(type) {
	case string:
		switch {
		case v == "transparent" || v == "none":
			return fromInts(0, 0, 0, 0), nil
		case strings.HasPrefix(v, "#"):
			return fromHex(v)
		}
		for _, seen := range stack {
			if seen == v {
				return rgba{}, fmt.Errorf("circular colour reference: %s -> %s", strings.Join(stack, " -> "), v)
			}
		}
		next, ok := doc.Defs[v]
		if !ok || next == nil {
			next, ok = doc.Theme[v]
			if !ok {
				return rgba{}, fmt.Errorf("colour reference %q not found in defs or theme", v)
			}
		}
		return resolveV1Value(doc, next, mode, append(stack, v))
	case float64:
		return xterm256(int(v)), nil
	case map[string]any:
		sub, ok := v[mode]
		if !ok {
			return rgba{}, fmt.Errorf("invalid V1 theme colour: no %q value", mode)
		}
		return resolveV1Value(doc, sub, mode, stack)
	default:
		return rgba{}, fmt.Errorf("invalid V1 theme colour of type %T", raw)
	}
}

// truthy mirrors the client's loose check for an optional token value.
func truthy(raw any) bool {
	switch v := raw.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case float64:
		return v != 0
	case bool:
		return v
	default:
		return true
	}
}
