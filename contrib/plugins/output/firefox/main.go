package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"github.com/jmylchreest/tinct/pkg/colour"
	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

var (
	Version = "0.1.0"
	Commit  = "unknown"
	Date    = "unknown"
)

const (
	hostName     = "io.github.jmylchreest.tinct"
	addonID      = "tinct-firefox@jmylchreest.github.io"
	manifestFile = hostName + ".json"
	themeFile    = "tinct/theme.json"
)

func main() {
	p := firefox{}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--plugin-info":
			if err := json.NewEncoder(os.Stdout).Encode(p.GetMetadata()); err != nil {
				fail(err)
			}
			return
		case "--version", "-v":
			fmt.Printf("tinct-plugin-firefox %s\nCommit: %s\nBuilt: %s\n", Version, Commit, Date)
			return
		}
		// Firefox supplies the native manifest path and the calling extension ID.
		if filepath.Base(os.Args[1]) == manifestFile {
			if len(os.Args) < 3 || os.Args[2] != addonID {
				fail(fmt.Errorf("unexpected extension ID"))
			}
			home, err := os.UserHomeDir()
			if err != nil {
				fail(err)
			}
			root, _ := paths()
			if err := serve(filepath.Join(home, root, themeFile), os.Stdin, os.Stdout); err != nil {
				fail(err)
			}
			return
		}
	}
	sdk.Serve(&plugin.ServeConfig{
		HandshakeConfig: sdk.Handshake,
		Plugins:         map[string]plugin.Plugin{"output": &sdk.OutputPluginRPC{Impl: p}},
		Logger:          hclog.New(&hclog.LoggerOptions{Level: hclog.Error, Output: os.Stderr}),
	})
}

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }

type firefox struct{}

func paths() (root, hosts string) {
	if runtime.GOOS == "darwin" {
		return "Library/Application Support/Mozilla", "NativeMessagingHosts"
	}
	return ".mozilla", "native-messaging-hosts"
}

func (firefox) GetMetadata() sdk.PluginInfo {
	root, hosts := paths()
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil {
		dirs = []string{filepath.Join(home, root, "tinct"), filepath.Join(home, root, hosts)}
	}
	return sdk.PluginInfo{Name: "firefox", Type: "output", Version: Version, Description: "Match Firefox to the active Tinct palette",
		ProtocolVersion: sdk.ProtocolVersion, PluginProtocol: string(sdk.PluginTypeGoPlugin),
		Metadata: &sdk.Metadata{
			DefaultOutputDir:   "~/" + root,
			ResolvedOutputDirs: dirs,
			GeneratedFiles:     []string{themeFile, filepath.Join(hosts, manifestFile)},
			Pattern:            "drop-in", Reload: &sdk.ReloadMetadata{Method: "watch"},
		}}
}

func (firefox) GetFlagHelp() []sdk.FlagHelp                 { return nil }
func (firefox) PostExecute(context.Context, []string) error { return nil }
func (firefox) PreExecute(context.Context) (skip bool, reason string, err error) {
	if _, err := exec.LookPath("firefox"); err == nil {
		return false, "", nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return false, "", err
	}
	profile := ".mozilla/firefox"
	if runtime.GOOS == "darwin" {
		profile = "Library/Application Support/Firefox"
	}
	if info, err := os.Stat(filepath.Join(home, profile)); err == nil && info.IsDir() {
		return false, "", nil
	}
	return true, "Firefox executable and profile directory not found", nil
}

var roles = map[string]colour.Role{
	"frame":                        colour.RoleBackground,
	"tab_background_text":          colour.RoleForeground,
	"tab_selected":                 colour.RoleSurface,
	"tab_text":                     colour.RoleOnSurface,
	"tab_line":                     colour.RoleAccent1,
	"toolbar":                      colour.RoleSurface,
	"toolbar_text":                 colour.RoleOnSurface,
	"icons":                        colour.RoleOnSurface,
	"icons_attention":              colour.RoleAccent1,
	"toolbar_field":                colour.RoleBackground,
	"toolbar_field_text":           colour.RoleForeground,
	"toolbar_field_border_focus":   colour.RoleAccent1,
	"toolbar_field_highlight":      colour.RoleAccent1,
	"toolbar_field_highlight_text": colour.RoleOnAccent1,
	"popup":                        colour.RoleSurface,
	"popup_text":                   colour.RoleOnSurface,
	"popup_highlight":              colour.RoleAccent1,
	"popup_highlight_text":         colour.RoleOnAccent1,
	"sidebar":                      colour.RoleBackground,
	"sidebar_text":                 colour.RoleForeground,
	"sidebar_highlight":            colour.RoleAccent1,
	"sidebar_highlight_text":       colour.RoleOnAccent1,
	"ntp_background":               colour.RoleBackground,
	"ntp_text":                     colour.RoleForeground,
}

type theme struct {
	Colors     map[string]string `json:"colors"`
	Properties struct {
		Scheme string `json:"color_scheme"`
	} `json:"properties"`
}

func (firefox) Generate(_ context.Context, data sdk.PaletteData) (map[string][]byte, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	palette, err := data.WithDefaultTheme(colour.ThemeLight).ThemeData()
	if err != nil {
		return nil, err
	}
	t := theme{Colors: make(map[string]string)}
	t.Properties.Scheme = palette.ThemeTypeString()
	for key, role := range roles {
		c, ok := palette.GetSafe(role)
		if !ok {
			return nil, fmt.Errorf("missing Firefox colour role %s", role)
		}
		t.Colors[key] = c.Hex()
	}
	colors, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return nil, err
	}
	manifest, err := json.MarshalIndent(map[string]any{
		"name":               hostName,
		"description":        "Tinct theme updates",
		"path":               exe,
		"type":               "stdio",
		"allowed_extensions": []string{addonID},
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	root, hosts := paths()
	return map[string][]byte{
		filepath.Join(home, root, themeFile):           colors,
		filepath.Join(home, root, hosts, manifestFile): manifest,
	}, nil
}
