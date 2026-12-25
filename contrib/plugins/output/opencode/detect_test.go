package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	tinctplugin "github.com/jmylchreest/tinct/pkg/plugin"
)

func TestParseMajorVersion(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
		ok   bool
	}{
		{name: "v2 prefixed", in: "opencode v2.6.7", want: 2, ok: true},
		{name: "v1 prefixed", in: "opencode v1.18.35", want: 1, ok: true},
		{name: "bare", in: "2.6.7", want: 2, ok: true},
		{name: "rune build", in: "opencode-rune 2.6.7 (stable)", want: 2, ok: true},
		{name: "trailing lines", in: "opencode v3.0.1\nextra output", want: 3, ok: true},
		{name: "empty", in: "", want: 0, ok: false},
		{name: "no version", in: "no version here", want: 0, ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseMajorVersion(tc.in)
			if ok != tc.ok {
				t.Fatalf("parseMajorVersion(%q) ok = %t, want %t", tc.in, ok, tc.ok)
			}
			if ok && got != tc.want {
				t.Errorf("parseMajorVersion(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestResolveTerminalFormatOverride(t *testing.T) {
	cases := []struct {
		override string
		want     terminalFormat
		wantErr  bool
	}{
		{override: "v1", want: formatV1},
		{override: "V2", want: formatV2},
		{override: " v2 ", want: formatV2},
		{override: "nonsense", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.override, func(t *testing.T) {
			got, reason, err := resolveTerminalFormat(context.Background(), tc.override)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error for override %q", tc.override)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveTerminalFormat(%q): %v", tc.override, err)
			}
			if got != tc.want {
				t.Errorf("format = %q, want %q", got, tc.want)
			}
			if reason == "" {
				t.Error("expected a reason for the chosen format")
			}
		})
	}
}

func TestResolveTerminalFormatAuto(t *testing.T) {
	// Auto depends on what is installed, so only assert that it decides
	// something usable and explains itself.
	format, reason, err := resolveTerminalFormat(context.Background(), "auto")
	if err != nil {
		t.Fatalf("resolveTerminalFormat: %v", err)
	}
	if format != formatV1 && format != formatV2 {
		t.Errorf("format = %q, want v1 or v2", format)
	}
	if reason == "" {
		t.Error("expected a reason for the chosen format")
	}
}

func TestResolveDesktopOverride(t *testing.T) {
	cases := []struct {
		override string
		want     bool
	}{
		{override: "on", want: true},
		{override: "true", want: true},
		{override: "off", want: false},
		{override: "false", want: false},
		{override: "no", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.override, func(t *testing.T) {
			got, reason := resolveDesktop(tc.override)
			if got != tc.want {
				t.Errorf("resolveDesktop(%q) = %t, want %t", tc.override, got, tc.want)
			}
			if reason == "" {
				t.Error("expected a reason for the decision")
			}
		})
	}
}

func TestFlatpakDetection(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if flatpakInstalled() {
		t.Fatal("no Flatpak should be detected in an empty home")
	}
	if dir := flatpakThemesDir(); dir != "" {
		t.Errorf("flatpakThemesDir() = %q, want an empty string", dir)
	}

	// A user install leaves a directory under ~/.local/share/flatpak/app.
	if err := os.MkdirAll(filepath.Join(home, ".local", "share", "flatpak", "app", flatpakAppID), 0o750); err != nil {
		t.Fatal(err)
	}
	if !flatpakInstalled() {
		t.Error("a user Flatpak install should be detected")
	}

	want := filepath.Join(home, ".var", "app", flatpakAppID, "config", "opencode", "themes")
	if got := flatpakThemesDir(); got != want {
		t.Errorf("flatpakThemesDir() = %q, want %q", got, want)
	}
}

func TestFlatpakDetectionAfterFirstRun(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// A system-wide install only leaves a trace in the home directory once the
	// app has run, which is also when its config directory appears.
	if err := os.MkdirAll(filepath.Join(home, ".var", "app", flatpakAppID), 0o750); err != nil {
		t.Fatal(err)
	}
	if !flatpakInstalled() {
		t.Error("a Flatpak install that has run once should be detected")
	}
}

func TestConfigureFlags(t *testing.T) {
	cases := []struct {
		name        string
		args        map[string]any
		wantFormat  string
		wantDesktop string
		wantErr     bool
	}{
		{
			name:        "defaults",
			args:        map[string]any{},
			wantFormat:  "",
			wantDesktop: "",
		},
		{
			name:        "explicit",
			args:        map[string]any{"format": "v2", "desktop": "on"},
			wantFormat:  "v2",
			wantDesktop: "on",
		},
		{
			name:        "auto",
			args:        map[string]any{"format": "auto", "desktop": "auto"},
			wantFormat:  "auto",
			wantDesktop: "auto",
		},
		{
			name:        "boolean desktop",
			args:        map[string]any{"desktop": true},
			wantFormat:  "",
			wantDesktop: "on",
		},
		{
			name:    "invalid format",
			args:    map[string]any{"format": "v3"},
			wantErr: true,
		},
		{
			name:    "invalid desktop",
			args:    map[string]any{"desktop": "maybe"},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := &Plugin{}
			err := p.Configure(tinctplugin.ConfigureRequest{Args: tc.args})
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Configure: %v", err)
			}
			if p.format != tc.wantFormat {
				t.Errorf("format = %q, want %q", p.format, tc.wantFormat)
			}
			if p.desktop != tc.wantDesktop {
				t.Errorf("desktop = %q, want %q", p.desktop, tc.wantDesktop)
			}
		})
	}
}
