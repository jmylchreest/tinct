package manager

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/spf13/cobra"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/plugin/input"
	"github.com/jmylchreest/tinct/internal/plugin/output"
	sdk "github.com/jmylchreest/tinct/pkg/plugin"
)

// Mock input plugin for testing.
type mockInputPlugin struct {
	name        string
	description string
	version     string
}

func (m *mockInputPlugin) Name() string        { return m.name }
func (m *mockInputPlugin) Description() string { return m.description }
func (m *mockInputPlugin) Version() string     { return m.version }
func (m *mockInputPlugin) Generate(_ context.Context, _ input.GenerateOptions) (*colour.Palette, error) {
	return nil, nil
}
func (m *mockInputPlugin) RegisterFlags(_ *cobra.Command) {}
func (m *mockInputPlugin) Validate() error                { return nil }
func (m *mockInputPlugin) GetFlagHelp() []input.FlagHelp {
	return []input.FlagHelp{}
}

// Mock output plugin for testing.
type mockOutputPlugin struct {
	name        string
	description string
	version     string
}

func (m *mockOutputPlugin) Name() string        { return m.name }
func (m *mockOutputPlugin) Description() string { return m.description }
func (m *mockOutputPlugin) Version() string     { return m.version }
func (m *mockOutputPlugin) Generate(_ *colour.ThemeData) (map[string][]byte, error) {
	return nil, nil
}
func (m *mockOutputPlugin) DefaultOutputDir() string       { return "" }
func (m *mockOutputPlugin) RegisterFlags(_ *cobra.Command) {}
func (m *mockOutputPlugin) Validate() error                { return nil }
func (m *mockOutputPlugin) GetFlagHelp() []input.FlagHelp {
	return []input.FlagHelp{}
}

// TestNewBuilder tests the builder constructor.
func TestNewBuilder(t *testing.T) {
	builder := NewBuilder()
	if builder == nil {
		t.Fatal("NewBuilder returned nil")
	}
	if builder.inputRegistry == nil {
		t.Error("inputRegistry not initialized")
	}
	if builder.outputRegistry == nil {
		t.Error("outputRegistry not initialized")
	}
}

// TestBuilderWithCustomRegistries tests custom registry injection.
func TestBuilderWithCustomRegistries(t *testing.T) {
	inputReg := input.NewRegistry()
	outputReg := output.NewRegistry()

	mock := &mockInputPlugin{name: "test", description: "Test plugin", version: "1.0.0"}
	inputReg.Register(mock)

	builder := NewBuilder().WithCustomRegistries(inputReg, outputReg)
	manager := builder.Build()

	// Note: Build() also registers built-in plugins, so we check for our test plugin specifically.
	plugin, ok := manager.GetInputPlugin("test")
	if !ok {
		t.Error("Failed to get test plugin")
	}
	if plugin.Name() != "test" {
		t.Errorf("Expected plugin name 'test', got '%s'", plugin.Name())
	}
}

// TestBuildRegistersBuiltinPlugins tests that Build registers built-in plugins.
func TestBuildRegistersBuiltinPlugins(t *testing.T) {
	manager := NewBuilder().Build()

	// Check that built-in input plugins are registered.
	inputPlugins := manager.AllInputPlugins()
	if len(inputPlugins) == 0 {
		t.Error("No input plugins registered")
	}

	// Check for specific built-in plugins.
	expectedInputs := []string{"image", "file", "remote-json", "remote-css", "google-genai", "minimax", "openrouter", "openai"}
	for _, name := range expectedInputs {
		if _, ok := manager.GetInputPlugin(name); !ok {
			t.Errorf("Built-in input plugin '%s' not registered", name)
		}
	}

	// Check that built-in output plugins are registered.
	outputPlugins := manager.AllOutputPlugins()
	if len(outputPlugins) == 0 {
		t.Error("No output plugins registered")
	}

	// Check for specific built-in plugins.
	expectedOutputs := []string{"kitty", "waybar", "fuzzel", "hyprland"}
	for _, name := range expectedOutputs {
		if _, ok := manager.GetOutputPlugin(name); !ok {
			t.Errorf("Built-in output plugin '%s' not registered", name)
		}
	}
}

// TestRegisterExternalPluginInvalidPath tests registering with invalid path.
func TestRegisterExternalPluginInvalidPath(t *testing.T) {
	manager := NewBuilder().Build()

	err := manager.RegisterExternalPlugin("test", "output", "relative/path", "Test plugin")
	if err == nil {
		t.Error("Expected error for relative path")
	}
}

// TestRegisterExternalPluginNonExistentPath tests registering with non-existent path.
func TestRegisterExternalPluginNonExistentPath(t *testing.T) {
	manager := NewBuilder().Build()

	err := manager.RegisterExternalPlugin("test", "output", "/nonexistent/path", "Test plugin")
	if err == nil {
		t.Error("Expected error for non-existent path")
	}
}

// TestRegisterExternalPluginDirectory tests registering a directory instead of file.
func TestRegisterExternalPluginDirectory(t *testing.T) {
	manager := NewBuilder().Build()
	tmpDir := t.TempDir()

	err := manager.RegisterExternalPlugin("test", "output", tmpDir, "Test plugin")
	if err == nil {
		t.Error("Expected error for directory path")
	}
}

// TestExternalInputPluginBasics tests basic external input plugin methods.
func TestExternalInputPluginBasics(t *testing.T) {
	plugin := NewExternalInputPlugin("test", "Test plugin", "/path/to/plugin")

	if plugin.Name() != "test" {
		t.Errorf("Expected name 'test', got '%s'", plugin.Name())
	}
	if plugin.Description() != "Test plugin" {
		t.Errorf("Expected description 'Test plugin', got '%s'", plugin.Description())
	}

	// Test args.
	args := map[string]any{"key": "value"}
	plugin.SetArgs(args)
	retrievedArgs := plugin.GetArgs()
	if retrievedArgs["key"] != "value" {
		t.Error("Failed to set/get args")
	}

	// Test dry-run.
	plugin.SetDryRun(true)
	if !plugin.GetDryRun() {
		t.Error("Failed to set/get dry-run")
	}
}

// TestExternalOutputPluginBasics tests basic external output plugin methods.
func TestExternalOutputPluginBasics(t *testing.T) {
	plugin := NewExternalOutputPlugin("test", "Test plugin", "/path/to/plugin")

	if plugin.Name() != "test" {
		t.Errorf("Expected name 'test', got '%s'", plugin.Name())
	}
	if plugin.Description() != "Test plugin" {
		t.Errorf("Expected description 'Test plugin', got '%s'", plugin.Description())
	}

	// Test args.
	args := map[string]any{"key": "value"}
	plugin.SetArgs(args)
	retrievedArgs := plugin.GetArgs()
	if retrievedArgs["key"] != "value" {
		t.Error("Failed to set/get args")
	}

	// Test dry-run.
	plugin.SetDryRun(true)
	if !plugin.GetDryRun() {
		t.Error("Failed to set/get dry-run")
	}

	// Test verbose.
	plugin.SetVerbose(true)
	if !plugin.GetVerbose() {
		t.Error("Failed to set/get verbose")
	}

	// Test DefaultOutputDir.
	if plugin.DefaultOutputDir() != "" {
		t.Error("External plugin should return empty DefaultOutputDir")
	}
}

// TestConvertCategorisedPaletteToProtocol tests palette conversion.
func TestConvertCategorisedPaletteToProtocol(t *testing.T) {
	palette := &colour.CategorisedPalette{
		Colours: map[colour.Role]colour.CategorisedColour{
			colour.RoleBackground: {
				RGB:        colour.RGB{R: 30, G: 30, B: 46},
				Hex:        "#1e1e2e",
				Role:       colour.RoleBackground,
				Luminance:  0.1,
				IsLight:    false,
				Hue:        240.0,
				Saturation: 0.2,
				Index:      0,
			},
		},
		AllColours: []colour.CategorisedColour{
			{
				RGB:        colour.RGB{R: 30, G: 30, B: 46},
				Hex:        "#1e1e2e",
				Role:       colour.RoleBackground,
				Luminance:  0.1,
				IsLight:    false,
				Hue:        240.0,
				Saturation: 0.2,
				Index:      0,
			},
		},
		ThemeType: colour.ThemeDark,
	}

	args := map[string]any{"test": "value"}
	result := convertCategorisedPaletteToProtocol(palette, args, true, false)

	if result.ThemeType != "dark" {
		t.Errorf("Expected theme type 'dark', got '%s'", result.ThemeType)
	}
	if !result.DryRun {
		t.Error("Expected DryRun to be true")
	}
	if len(result.Colours) != 1 {
		t.Errorf("Expected 1 colour, got %d", len(result.Colours))
	}
	if len(result.AllColours) != 1 {
		t.Errorf("Expected 1 colour in AllColours, got %d", len(result.AllColours))
	}
	if result.PluginArgs["test"] != "value" {
		t.Error("Plugin args not preserved")
	}

	// Check colour conversion.
	bgColour, ok := result.Colours["background"]
	if !ok {
		t.Fatal("Background colour not found")
	}
	if bgColour.Hex != "#1e1e2e" {
		t.Errorf("Expected hex '#1e1e2e', got '%s'", bgColour.Hex)
	}
	if bgColour.RGB.R != 30 || bgColour.RGB.G != 30 || bgColour.RGB.B != 46 {
		t.Error("RGB values not preserved")
	}
}

// TestAllPlugins tests retrieving all registered plugins.
func TestAllPlugins(t *testing.T) {
	inputReg := input.NewRegistry()
	outputReg := output.NewRegistry()

	inputReg.Register(&mockInputPlugin{name: "test1"})
	inputReg.Register(&mockInputPlugin{name: "test2"})
	outputReg.Register(&mockOutputPlugin{name: "test3"})

	manager := NewBuilder().WithCustomRegistries(inputReg, outputReg).Build()

	allInput := manager.AllInputPlugins()
	allOutput := manager.AllOutputPlugins()

	// Note: Build() also registers built-in plugins, so we check for our test plugins specifically.
	if _, ok := allInput["test1"]; !ok {
		t.Error("test1 plugin not found")
	}
	if _, ok := allInput["test2"]; !ok {
		t.Error("test2 plugin not found")
	}
	if _, ok := allOutput["test3"]; !ok {
		t.Error("test3 plugin not found")
	}
}

// TestInputOutputRegistry tests accessing registries directly.
func TestInputOutputRegistry(t *testing.T) {
	manager := NewBuilder().Build()

	if manager.InputRegistry() == nil {
		t.Error("InputRegistry should not be nil")
	}
	if manager.OutputRegistry() == nil {
		t.Error("OutputRegistry should not be nil")
	}
}

// TestGetPluginMethods tests GetInputPlugin and GetOutputPlugin.
func TestGetPluginMethods(t *testing.T) {
	inputReg := input.NewRegistry()
	outputReg := output.NewRegistry()

	inputReg.Register(&mockInputPlugin{name: "test-input"})
	outputReg.Register(&mockOutputPlugin{name: "test-output"})

	manager := NewBuilder().WithCustomRegistries(inputReg, outputReg).Build()

	// Test GetInputPlugin.
	inputPlugin, ok := manager.GetInputPlugin("test-input")
	if !ok {
		t.Error("Failed to get input plugin")
	}
	if inputPlugin.Name() != "test-input" {
		t.Errorf("Expected 'test-input', got '%s'", inputPlugin.Name())
	}

	_, ok = manager.GetInputPlugin("nonexistent")
	if ok {
		t.Error("Should not find nonexistent plugin")
	}

	// Test GetOutputPlugin.
	outputPlugin, ok := manager.GetOutputPlugin("test-output")
	if !ok {
		t.Error("Failed to get output plugin")
	}
	if outputPlugin.Name() != "test-output" {
		t.Errorf("Expected 'test-output', got '%s'", outputPlugin.Name())
	}

	_, ok = manager.GetOutputPlugin("nonexistent")
	if ok {
		t.Error("Should not find nonexistent plugin")
	}
}

// TestExternalPluginValidate tests that Validate calls the plugin's
// optional Validator RPC. With a bogus binary path the executor cannot
// even detect the protocol, so Validate surfaces a fail-fast error
// rather than silently succeeding (the pre-0.3.0 no-op behaviour).
func TestExternalPluginValidate(t *testing.T) {
	inputPlugin := NewExternalInputPlugin("test", "Test", "/path/to/plugin")
	outputPlugin := NewExternalOutputPlugin("test", "Test", "/path/to/plugin")

	if err := inputPlugin.Validate(); err == nil {
		t.Error("Validate should error for non-existent input plugin binary")
	}
	if err := outputPlugin.Validate(); err == nil {
		t.Error("Validate should error for non-existent output plugin binary")
	}
}

// TestRegisterExternalPluginUnknownType tests registering with unknown plugin type.
func TestRegisterExternalPluginUnknownType(t *testing.T) {
	manager := NewBuilder().Build()

	// Create a dummy file for testing.
	tmpFile := filepath.Join(t.TempDir(), "plugin.sh")
	if err := os.WriteFile(tmpFile, []byte("#!/bin/sh\necho test"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Note: This will fail at queryPluginInfo stage, not at type check.
	err := manager.RegisterExternalPlugin("test", "unknown", tmpFile, "Test")
	if err == nil {
		t.Error("Expected error for unknown plugin type or failed query")
	}
}

func TestPlannedNoctaliaPalette(t *testing.T) {
	root := t.TempDir()
	t.Setenv("NOCTALIA_CONFIG_HOME", root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := NewExternalOutputPlugin("noctalia", "", "")
	p.themeMetadata = &sdk.Metadata{DefaultOutputDir: "~/.config/noctalia/palettes", GeneratedFiles: []string{"tinct.json"}}
	check := func(dir string) {
		t.Helper()
		files := p.PlannedThemeFiles()
		if len(files) != 1 || files[0] != filepath.Join(dir, "tinct.json") {
			t.Fatalf("planned files %v for %s", files, dir)
		}
	}
	check(filepath.Join(root, "palettes"))
	p.themeMetadata.ResolvedOutputDir = t.TempDir()
	check(p.themeMetadata.ResolvedOutputDir)
	override := t.TempDir()
	p.SetArgs(map[string]any{"output-dir": override})
	check(override)
}

func TestEditorPreflightDestinations(t *testing.T) {
	for _, name := range []string{"zed", "opencode"} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			xdg := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", xdg)
			secondary := filepath.Join(xdg, name)
			if name == "zed" {
				secondary = filepath.Join(home, ".var", "app", "dev.zed.Zed", "config", "zed")
			}
			if err := os.MkdirAll(secondary, 0o750); err != nil {
				t.Fatal(err)
			}
			p := NewExternalOutputPlugin(name, "", "")
			m := &sdk.Metadata{DefaultOutputDir: "~/.config/" + name + "/themes", GeneratedFiles: []string{"tinct.json"}}
			p.themeMetadata = m
			secondFile := filepath.Join(secondary, "themes", "tinct.json")
			if files := p.PlannedThemeFiles(); !slices.Equal(files, []string{secondFile}) {
				t.Fatalf("single installation: %v", files)
			}
			native := filepath.Join(home, ".config", name)
			if err := os.MkdirAll(native, 0o750); err != nil {
				t.Fatal(err)
			}
			checkEditorPlans(t, p, m, name, native, secondary)
			override := t.TempDir()
			p.SetAlternatePalette(nil)
			p.SetArgs(map[string]any{"output-dir": override})
			if files := p.PlannedThemeFiles(); !slices.Equal(files, []string{filepath.Join(override, "tinct.json")}) {
				t.Fatalf("override: %v", files)
			}
		})
	}
}

func checkEditorPlans(t *testing.T, p *ExternalOutputPlugin, m *sdk.Metadata, name, native, secondary string) {
	t.Helper()
	for _, modern := range []bool{false, true} {
		if modern {
			m.ResolvedOutputDirs = []string{filepath.Join(native, "themes"), filepath.Join(secondary, "themes")}
			if name == "opencode" {
				m.AlternateGeneratedFiles = map[string][]string{"light": {"tinct-light.json"}}
			}
		}
		p.SetAlternatePalette(&colour.CategorisedPalette{ThemeType: colour.ThemeLight})
		files := p.PlannedThemeFiles()
		for _, dir := range []string{native, secondary} {
			if !slices.Contains(files, filepath.Join(dir, "themes", "tinct.json")) {
				t.Fatalf("missing destination for %s: %v", dir, files)
			}
			if name == "opencode" && !slices.Contains(files, filepath.Join(dir, "themes", "tinct-light.json")) {
				t.Fatalf("missing alternate: %v", files)
			}
		}
	}
}

func TestReleasedPalettePluginDestinations(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	tray := t.TempDir()
	t.Setenv("TINCT_PLUGIN_KEYLIGHTD_TRAY_OUTPUT_DIR", tray)
	awob := t.TempDir()
	ptyxis := t.TempDir()
	t.Setenv("TINCT_PLUGIN_AWOB_OUTPUT_DIR", awob)
	t.Setenv("TINCT_PLUGIN_PTYXIS_OUTPUT_DIR", ptyxis)
	for _, tc := range []struct{ name, documented, actual, file string }{
		{"keylightd-tray", "~/.config/keylightd/keylightd-tray", tray, "tinct-colours.css"},
		{"awob", "~/.config/awob/themes", awob, "_palettes/tinct.kdl"},
		{"ptyxis", "~/.local/share/org.gnome.Ptyxis/palettes", ptyxis, "tinct.palette"},
		{"spicetify", "~/.config/spicetify/Themes/tinct", filepath.Join(home, ".config", "spicetify", "Themes", "tinct"), "color.ini"},
	} {
		p := NewExternalOutputPlugin(tc.name, "", "")
		p.themeMetadata = &sdk.Metadata{DefaultOutputDir: tc.documented, GeneratedFiles: []string{tc.file}}
		p.SetArgs(map[string]any{"output-dir": t.TempDir()}) // These older plugins ignore Configure.
		if got := p.PlannedThemeFiles(); !slices.Equal(got, []string{filepath.Join(tc.actual, tc.file)}) {
			t.Errorf("%s planned %v", tc.name, got)
		}
	}
}
func TestReleasedFlatpakPtyxisDestination(t *testing.T) {
	home := t.TempDir()
	bin := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("TINCT_PLUGIN_PTYXIS_OUTPUT_DIR", "")
	if err := os.WriteFile(filepath.Join(bin, "flatpak"), []byte("#!/bin/sh\necho app.devsuite.Ptyxis\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	p := NewExternalOutputPlugin("ptyxis", "", "")
	p.themeMetadata = &sdk.Metadata{DefaultOutputDir: "~/.local/share/org.gnome.Ptyxis/palettes", GeneratedFiles: []string{"tinct.palette"}}
	want := filepath.Join(home, ".var", "app", "app.devsuite.Ptyxis", "data", "org.gnome.Ptyxis", "palettes", "tinct.palette")
	if got := p.PlannedThemeFiles(); !slices.Equal(got, []string{want}) {
		t.Fatalf("got %v want %s", got, want)
	}
}
