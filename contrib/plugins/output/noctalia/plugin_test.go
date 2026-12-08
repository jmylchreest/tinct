package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tinctplugin "github.com/jmylchreest/tinct/pkg/plugin"
)

var hexRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// m3Roles are the 16 Material-3 keys Noctalia expects per variant.
var m3Roles = []string{
	"mPrimary", "mOnPrimary", "mSecondary", "mOnSecondary",
	"mTertiary", "mOnTertiary", "mError", "mOnError",
	"mSurface", "mOnSurface", "mSurfaceVariant", "mOnSurfaceVariant",
	"mOutline", "mShadow", "mHover", "mOnHover",
}

func cc(hex string, r, g, b uint8, idx int) tinctplugin.CategorisedColour {
	return tinctplugin.CategorisedColour{RGB: tinctplugin.RGBColour{R: r, G: g, B: b}, Hex: hex, Index: idx}
}

// testPalette builds a PaletteData carrying every role the template reads,
// plus an indexed set so the ANSI matcher has candidates.
func testPalette(themeType string) tinctplugin.PaletteData {
	colours := map[string]tinctplugin.CategorisedColour{
		"accent1": cc("#b4befe", 180, 190, 254, 0), "onAccent1": cc("#11111b", 17, 17, 27, 1),
		"accent2": cc("#f5bde6", 245, 189, 230, 2), "onAccent2": cc("#11111b", 17, 17, 27, 3),
		"accent3": cc("#c6a0f6", 198, 160, 246, 4), "onAccent3": cc("#11111b", 17, 17, 27, 5),
		"accent4": cc("#8aadf4", 138, 173, 244, 6), "onAccent4": cc("#11111b", 17, 17, 27, 7),
		"danger": cc("#f38ba8", 243, 139, 168, 8), "onDanger": cc("#11111b", 17, 17, 27, 9),
		"surface": cc("#1e1e2e", 30, 30, 46, 10), "onSurface": cc("#cdd6f4", 205, 214, 244, 11),
		"surfaceVariant": cc("#313244", 49, 50, 68, 12), "onSurfaceVariant": cc("#a3b4eb", 163, 180, 235, 13),
		"outline": cc("#4c4f69", 76, 79, 105, 14), "shadow": cc("#11111b", 17, 17, 27, 15),
		"foreground": cc("#cdd6f4", 205, 214, 244, 16), "background": cc("#1e1e2e", 30, 30, 46, 17),
	}
	all := []tinctplugin.CategorisedColour{
		cc("#45475a", 69, 71, 90, 0), cc("#f38ba8", 243, 139, 168, 1),
		cc("#a6e3a1", 166, 227, 161, 2), cc("#f9e2af", 249, 226, 175, 3),
		cc("#89b4fa", 137, 180, 250, 4), cc("#f5c2e7", 245, 194, 231, 5),
		cc("#94e2d5", 148, 226, 213, 6), cc("#cdd6f4", 205, 214, 244, 7),
	}
	for role, c := range colours {
		c.Role = role
		all = append(all, c)
	}
	return tinctplugin.PaletteData{Colours: colours, AllColours: all, ThemeType: themeType}
}

func generate(t *testing.T, palette tinctplugin.PaletteData) map[string]any {
	t.Helper()
	dir := t.TempDir()
	p := &Plugin{version: "test", outputDir: dir}

	files, err := p.Generate(context.Background(), palette)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("Generate() returned %d files, want 1", len(files))
	}

	// Generate returns path->content for the host to write; it does not
	// write the file itself (it only ensures the output dir exists).
	wantPath := filepath.Join(dir, "tinct.json")
	content, ok := files[wantPath]
	if !ok {
		t.Fatalf("Generate() did not return %s (got %v)", wantPath, keys(files))
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("output dir not created: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(content, &parsed); err != nil {
		t.Fatalf("generated content is not valid JSON: %v", err)
	}
	return parsed
}

func assertVariant(t *testing.T, v any) {
	t.Helper()
	obj, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("variant is not an object: %T", v)
	}
	for _, role := range m3Roles {
		val, ok := obj[role].(string)
		if !ok {
			t.Errorf("variant missing role %q", role)
			continue
		}
		if !hexRe.MatchString(val) {
			t.Errorf("role %q = %q, want #rrggbb hex", role, val)
		}
	}
	term, ok := obj["terminal"].(map[string]any)
	if !ok {
		t.Fatalf("variant missing terminal block")
	}
	for _, k := range []string{"foreground", "background", "selectionFg", "selectionBg", "cursorText", "cursor"} {
		if s, ok := term[k].(string); !ok || !hexRe.MatchString(s) {
			t.Errorf("terminal.%s invalid: %v", k, term[k])
		}
	}
	for _, set := range []string{"normal", "bright"} {
		colours, ok := term[set].(map[string]any)
		if !ok {
			t.Fatalf("terminal.%s missing", set)
		}
		for _, name := range []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"} {
			if s, ok := colours[name].(string); !ok || !hexRe.MatchString(s) {
				t.Errorf("terminal.%s.%s invalid: %v", set, name, colours[name])
			}
		}
	}
}

func TestGenerateDualTheme(t *testing.T) {
	palette := testPalette("dark")
	palette.AlternateTheme = &tinctplugin.AlternateThemeData{
		Colours:    testPalette("light").Colours,
		AllColours: testPalette("light").AllColours,
		ThemeType:  "light",
	}

	parsed := generate(t, palette)
	if _, ok := parsed["dark"]; !ok {
		t.Fatal("dual-theme output missing 'dark' key")
	}
	if _, ok := parsed["light"]; !ok {
		t.Fatal("dual-theme output missing 'light' key")
	}
	assertVariant(t, parsed["dark"])
	assertVariant(t, parsed["light"])
}

func TestGenerateSingleDarkTheme(t *testing.T) {
	parsed := generate(t, testPalette("dark"))
	if _, ok := parsed["dark"]; !ok {
		t.Fatal("single-theme output missing required 'dark' key")
	}
	if _, ok := parsed["light"]; ok {
		t.Error("single dark theme should not emit 'light' key")
	}
	assertVariant(t, parsed["dark"])
}

func TestGenerateSingleLightFallsBackToDark(t *testing.T) {
	// A light-only palette must still produce the required 'dark' key.
	parsed := generate(t, testPalette("light"))
	if _, ok := parsed["dark"]; !ok {
		t.Fatal("light-only output must still populate required 'dark' key")
	}
	assertVariant(t, parsed["dark"])
}

func TestMetadata(t *testing.T) {
	p := &Plugin{version: "1.2.3"}
	m := p.GetMetadata()
	if m.Name != "noctalia" {
		t.Errorf("Name = %q, want noctalia", m.Name)
	}
	if m.Type != "output" {
		t.Errorf("Type = %q, want output", m.Type)
	}
	if m.Metadata == nil || m.Metadata.Reload == nil || m.Metadata.Reload.Method != "ipc" {
		t.Errorf("expected reload method 'ipc', got %+v", m.Metadata)
	}
	if m.Metadata.Reload.Command != "noctalia msg config-reload" {
		t.Errorf("Reload.Command = %q, want 'noctalia msg config-reload'", m.Metadata.Reload.Command)
	}
	if !strings.Contains(m.Metadata.DefaultOutputDir, "noctalia") {
		t.Errorf("DefaultOutputDir = %q, want it to contain noctalia", m.Metadata.DefaultOutputDir)
	}
}

// TestReloadCommand guards the reload contract: Noctalia does not watch
// its palettes directory, so a regenerated palette only takes effect if
// the running shell is told to re-read it.
func TestReloadCommand(t *testing.T) {
	want := []string{"noctalia", "msg", "config-reload"}
	if !slices.Equal(reloadCommand(), want) {
		t.Errorf("reloadCommand() = %v, want %v", reloadCommand(), want)
	}

	// The binary guard must be optional, not required: detection is by
	// config directory, so generating for a machine without the binary
	// must still write the palette.
	spec := (&Plugin{}).Hooks()
	if !slices.Contains(spec.OptionalBinaries, "noctalia") {
		t.Errorf("OptionalBinaries = %v, want it to contain noctalia", spec.OptionalBinaries)
	}
	if len(spec.RequiredBinaries) != 0 {
		t.Errorf("RequiredBinaries = %v, want none", spec.RequiredBinaries)
	}
}

// TestHooksDeclaresConfigDir checks that installation detection is
// declarative (RequiredDirs) rather than hand-rolled in PreExecute, and
// that the declared path follows the NOCTALIA_CONFIG_HOME / XDG chain —
// the hook runner only expands ~, so the resolution has to happen here.
func TestHooksDeclaresConfigDir(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "NOCTALIA_CONFIG_HOME wins",
			env:  map[string]string{"NOCTALIA_CONFIG_HOME": "/custom/noctalia", "XDG_CONFIG_HOME": "/xdg"},
			want: "/custom/noctalia",
		},
		{
			name: "XDG_CONFIG_HOME is next",
			env:  map[string]string{"XDG_CONFIG_HOME": "/xdg"},
			want: filepath.Join("/xdg", "noctalia"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NOCTALIA_CONFIG_HOME", "")
			t.Setenv("XDG_CONFIG_HOME", "")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			spec := (&Plugin{}).Hooks()
			if !slices.Equal(spec.RequiredDirs, []string{tt.want}) {
				t.Errorf("RequiredDirs = %v, want [%s]", spec.RequiredDirs, tt.want)
			}
		})
	}
}

// TestPreExecuteNeverSkips locks in that the skip decision moved to the
// hook runner: a PreExecute that still gated would double up on (and
// could contradict) the RequiredDirs check.
func TestPreExecuteNeverSkips(t *testing.T) {
	t.Setenv("NOCTALIA_CONFIG_HOME", filepath.Join(t.TempDir(), "does-not-exist"))

	skip, reason, err := (&Plugin{}).PreExecute(context.Background())
	if err != nil {
		t.Fatalf("PreExecute returned error: %v", err)
	}
	if skip {
		t.Errorf("PreExecute skipped (%q); the RequiredDirs hook owns that decision", reason)
	}
}

// TestMetadataMatchesReload keeps the advertised reload (used for README
// frontmatter drift checks) in step with what PostExecute actually runs.
func TestMetadataMatchesReload(t *testing.T) {
	p := &Plugin{}
	meta := p.GetMetadata().Metadata

	if got, want := meta.Reload.Command, strings.Join(reloadCommand(), " "); got != want {
		t.Errorf("metadata reload command = %q, PostExecute runs %q", got, want)
	}
	if !slices.Equal(meta.OptionalBinaries, p.Hooks().OptionalBinaries) {
		t.Errorf("metadata OptionalBinaries = %v, hooks declare %v",
			meta.OptionalBinaries, p.Hooks().OptionalBinaries)
	}
}

func keys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestConfigureSetsOutputDir covers the wiring that makes
// --noctalia.output-dir load-bearing: the host delivers args via
// Configure before PreExecute/Hooks, and the plugin must record them.
func TestConfigureSetsOutputDir(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "absolute path", args: map[string]any{"output-dir": "/tmp/palettes"}, want: "/tmp/palettes"},
		{name: "tilde is expanded", args: map[string]any{"output-dir": "~/pal"}, want: filepath.Join(home, "pal")},
		{name: "empty value ignored", args: map[string]any{"output-dir": ""}, want: ""},
		{name: "wrong type ignored", args: map[string]any{"output-dir": 42}, want: ""},
		{name: "absent key ignored", args: map[string]any{}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Plugin{}
			if err := p.Configure(tinctplugin.ConfigureRequest{Args: tt.args}); err != nil {
				t.Fatalf("Configure returned error: %v", err)
			}
			if p.outputDir != tt.want {
				t.Errorf("outputDir = %q, want %q", p.outputDir, tt.want)
			}
		})
	}
}

// An explicit output dir means the user chose the destination, so the
// config-directory check must not skip the plugin — that is how you
// generate for a machine with no Noctalia install.
func TestHooksSkipsConfigDirCheckWhenOutputDirOverridden(t *testing.T) {
	t.Setenv("NOCTALIA_CONFIG_HOME", filepath.Join(t.TempDir(), "absent"))

	p := &Plugin{}
	if got := p.Hooks(); len(got.RequiredDirs) == 0 {
		t.Fatal("expected a RequiredDirs check without an output-dir override")
	}

	if err := p.Configure(tinctplugin.ConfigureRequest{
		Args: map[string]any{"output-dir": t.TempDir()},
	}); err != nil {
		t.Fatalf("Configure returned error: %v", err)
	}
	if got := p.Hooks(); len(got.RequiredDirs) != 0 {
		t.Errorf("RequiredDirs = %v, want none when output-dir is overridden", got.RequiredDirs)
	}
}

// Generate must write to the configured directory, not the default.
func TestGenerateHonoursConfiguredOutputDir(t *testing.T) {
	dir := t.TempDir()
	p := &Plugin{}
	if err := p.Configure(tinctplugin.ConfigureRequest{Args: map[string]any{"output-dir": dir}}); err != nil {
		t.Fatalf("Configure returned error: %v", err)
	}

	files, err := p.Generate(context.Background(), testPalette("dark"))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	want := filepath.Join(dir, "tinct.json")
	if _, ok := files[want]; !ok {
		t.Errorf("Generate wrote %v, want a file at %s", keys(files), want)
	}
}

// --- unchanged-palette suppression ----------------------------------------

// Generate must notice when the rendered palette already matches what is
// on disk, so PostExecute can skip a pointless whole-config reload.
func TestGenerateDetectsUnchangedPalette(t *testing.T) {
	dir := t.TempDir()
	p := &Plugin{}
	if err := p.Configure(tinctplugin.ConfigureRequest{Args: map[string]any{"output-dir": dir}}); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	// First run: nothing on disk yet, so the palette counts as changed.
	files, err := p.Generate(context.Background(), testPalette("dark"))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if p.paletteUnchanged {
		t.Error("first generate reported unchanged with no file on disk")
	}

	// Emulate the host writing what Generate returned.
	path := filepath.Join(dir, "tinct.json")
	if err := os.WriteFile(path, files[path], 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	// Second run with identical input must now report unchanged.
	if _, err := p.Generate(context.Background(), testPalette("dark")); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !p.paletteUnchanged {
		t.Error("second generate reported changed for a byte-identical palette")
	}

	// A different palette must flip it back.
	if _, err := p.Generate(context.Background(), testPalette("light")); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if p.paletteUnchanged {
		t.Error("generate reported unchanged after the colours moved")
	}
}

func TestMatchesFileOnDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "palette.json")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		content []byte
		want    bool
	}{
		{name: "identical", path: path, content: []byte("hello"), want: true},
		{name: "different", path: path, content: []byte("world"), want: false},
		{name: "trailing byte differs", path: path, content: []byte("hello\n"), want: false},
		// Uncertainty must answer false: a spurious reload is cheap, a
		// missed one leaves the shell showing stale colours.
		{name: "missing file", path: filepath.Join(dir, "absent"), content: []byte("hello"), want: false},
		{name: "unreadable directory", path: dir, content: []byte("hello"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchesFileOnDisk(tt.path, tt.content); got != tt.want {
				t.Errorf("matchesFileOnDisk = %v, want %v", got, tt.want)
			}
		})
	}
}

// The zero value must mean "reload". Generate and PostExecute only share
// state when the host keeps one subprocess per run; against an older
// host they run in separate processes and the flag is never set, so the
// default has to be the safe one.
func TestPaletteUnchangedDefaultsToReloading(t *testing.T) {
	if (&Plugin{}).paletteUnchanged {
		t.Error("zero value suppresses the reload; it must default to reloading")
	}
}

// No files written means nothing changed on disk, so there is nothing to
// reload for — and the host would not normally call PostExecute at all.
func TestPostExecuteNoFilesIsNoOp(t *testing.T) {
	if err := (&Plugin{}).PostExecute(context.Background(), nil); err != nil {
		t.Errorf("PostExecute returned error: %v", err)
	}
}

// Hooks no longer declares a reload verb — PostExecute owns it, because
// the decision depends on whether the palette actually changed. Two
// reload paths would mean two whole-config reloads per generate.
func TestHooksDeclaresNoReloadVerb(t *testing.T) {
	if spec := (&Plugin{}).Hooks(); spec.Reload != nil {
		t.Errorf("Hooks declares a reload verb (%+v); PostExecute already reloads", spec.Reload)
	}
}

func TestGreeterSyncReloadsBeforeSyncAndStopsOnFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	log := filepath.Join(dir, "calls")
	t.Setenv("CALLS", log)
	script := "#!/bin/sh\necho \"$*\" >> \"$CALLS\"\n[ \"$2\" != \"$FAIL\" ]\n"
	if err := os.WriteFile(filepath.Join(dir, "noctalia"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	p := &Plugin{paletteUnchanged: true}
	if err := p.Configure(tinctplugin.ConfigureRequest{Args: map[string]any{"sync-greeter": "true"}}); err != nil {
		t.Fatal(err)
	}
	for _, fail := range []string{"", "config-reload", "greeter-sync"} {
		t.Setenv("FAIL", fail)
		if err := os.WriteFile(log, nil, 0600); err != nil {
			t.Fatal(err)
		}
		err := p.PostExecute(context.Background(), []string{"tinct.json"})
		if (err != nil) != (fail != "") {
			t.Fatalf("failure at %q: %v", fail, err)
		}
		calls, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		want := "msg config-reload\n"
		if fail != "config-reload" {
			want += "msg greeter-sync\n"
		}
		if string(calls) != want {
			t.Fatalf("calls %q, want %q", calls, want)
		}
	}
}
