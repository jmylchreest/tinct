// Package jsontheme renders single-file JSON themes for external plugins.
// The host owns the file write.
package jsontheme

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"

	"github.com/jmylchreest/tinct/pkg/colour"
	sdk "github.com/jmylchreest/tinct/pkg/plugin"
	"github.com/jmylchreest/tinct/pkg/plugin/config"
	loader "github.com/jmylchreest/tinct/pkg/template"
)

const file = "tinct.json"
const source = "templates/" + file + ".tmpl"

// Plugin generates tinct.json from an embedded templates/tinct.json.tmpl.
// ConfigEnv overrides DefaultConfig, the client directory containing themes/.
// The client watches its theme file, so delivery needs no reload command.
type Plugin struct {
	Name, App, Binary, Version string
	ConfigEnv, DefaultConfig   string
	FS                         embed.FS
	outputDir                  string
}

// Main handles metadata and version queries or starts the Go plugin server.
func (p *Plugin) Main(commit, date string) {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--plugin-info":
			if err := json.NewEncoder(os.Stdout).Encode(p.GetMetadata()); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "--version", "-v":
			fmt.Printf("tinct-plugin-%s %s\nCommit: %s\nBuilt: %s\n", p.Name, p.Version, commit, date)
			return
		}
	}
	sdk.Serve(&plugin.ServeConfig{
		HandshakeConfig: sdk.Handshake,
		Plugins:         map[string]plugin.Plugin{"output": &sdk.OutputPluginRPC{Impl: p}},
		Logger:          hclog.New(&hclog.LoggerOptions{Level: hclog.Error, Output: os.Stderr}),
	})
}

func expand(dir string) (string, error) {
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home: %w", err)
		}
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	path, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve theme directory: %w", err)
	}
	return path, nil
}

func (p *Plugin) defaultDir() (string, error) {
	dir := os.Getenv(p.ConfigEnv)
	if dir == "" {
		dir = p.DefaultConfig
	}
	return expand(filepath.Join(dir, "themes"))
}

func (p *Plugin) Configure(req sdk.ConfigureRequest) error {
	p.outputDir = ""
	if raw, ok := req.Args["output-dir"]; ok {
		dir, ok := raw.(string)
		if !ok {
			return fmt.Errorf("output-dir must be a string")
		}
		p.outputDir = dir
	}
	return nil
}

func (p *Plugin) override() string { return config.Resolve(p.Name, "output_dir", p.outputDir, "") }

func (p *Plugin) PreExecute(context.Context) (skip bool, reason string, err error) {
	if p.override() != "" {
		return false, "", nil
	}
	dir, err := p.defaultDir()
	if err != nil {
		return false, "", err
	}
	if info, err := os.Stat(filepath.Dir(dir)); err == nil && info.IsDir() {
		return false, "", nil
	}
	if _, err := exec.LookPath(p.Binary); err != nil {
		return true, p.App + " executable and configuration directory not found", nil
	}
	return false, "", nil
}

// The client watches the selected theme file.
func (*Plugin) PostExecute(context.Context, []string) error { return nil }

func (p *Plugin) GetMetadata() sdk.PluginInfo {
	var dirs []string
	if dir, err := p.defaultDir(); err == nil {
		dirs = []string{dir}
	}
	return sdk.PluginInfo{
		Name:            p.Name,
		Type:            "output",
		Version:         p.Version,
		Description:     "Generate a " + p.App + " theme",
		ProtocolVersion: sdk.ProtocolVersion,
		PluginProtocol:  string(sdk.PluginTypeGoPlugin),
		Metadata: &sdk.Metadata{
			ResolvedOutputDirs: dirs,
			DefaultOutputDir:   p.DefaultConfig + "/themes",
			GeneratedFiles:     []string{file},
			Pattern:            "single-file",
			Reload:             &sdk.ReloadMetadata{Method: "watch"},
		},
	}
}

func (p *Plugin) GetFlagHelp() []sdk.FlagHelp {
	return []sdk.FlagHelp{{Name: "output-dir", Type: "string", Description: "Output directory for " + p.App + " themes (default: " + p.DefaultConfig + "/themes)"}}
}

func (p *Plugin) Templates() map[string][]byte {
	data, err := p.FS.ReadFile(source)
	if err != nil {
		return nil
	}
	return map[string][]byte{source: data}
}

func (p *Plugin) Generate(_ context.Context, data sdk.PaletteData) (map[string][]byte, error) {
	data = data.WithDefaultTheme(colour.ThemeLight)
	var dir string
	var err error
	if out := p.override(); out != "" {
		dir, err = expand(out)
	} else {
		dir, err = p.defaultDir()
	}
	if err != nil {
		return nil, err
	}
	raw, _, err := loader.New(p.Name, p.FS).Load(source)
	if err != nil {
		return nil, fmt.Errorf("load theme: %w", err)
	}
	funcs := loader.TemplateFuncs()
	// Diff backgrounds need a tint of the status colour so text remains legible.
	funcs["tint"] = func(role string, percent int) (string, error) {
		bg, bok := data.Colours["background"]
		fg, fok := data.Colours[role]
		if !bok || !fok || percent < 0 || percent > 100 {
			return "", fmt.Errorf("invalid tint for %s", role)
		}
		mix := func(a, b uint8) int { return (int(a)*(100-percent) + int(b)*percent + 50) / 100 }
		return fmt.Sprintf("#%02x%02x%02x", mix(bg.RGB.R, fg.RGB.R), mix(bg.RGB.G, fg.RGB.G), mix(bg.RGB.B, fg.RGB.B)), nil
	}
	tmpl, err := template.New(file).Funcs(funcs).Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse theme: %w", err)
	}
	var buf bytes.Buffer
	theme, err := data.ThemeData()
	if err != nil {
		return nil, fmt.Errorf("resolve theme: %w", err)
	}
	if err := tmpl.Execute(&buf, theme); err != nil {
		return nil, fmt.Errorf("render theme: %w", err)
	}
	if !json.Valid(buf.Bytes()) {
		return nil, fmt.Errorf("rendered %s theme is invalid JSON", p.Name)
	}
	return map[string][]byte{filepath.Join(dir, file): buf.Bytes()}, nil
}
