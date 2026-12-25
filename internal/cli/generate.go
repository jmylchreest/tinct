// Package cli provides the command-line interface for Tinct.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/jmylchreest/tinct/internal/colour"
	"github.com/jmylchreest/tinct/internal/manifest"
	"github.com/jmylchreest/tinct/internal/plugin/input"
	"github.com/jmylchreest/tinct/internal/plugin/input/shared/aiflags"
	"github.com/jmylchreest/tinct/internal/plugin/input/shared/commonflags"
	"github.com/jmylchreest/tinct/internal/plugin/manager"
	"github.com/jmylchreest/tinct/internal/recolour"
	"github.com/jmylchreest/tinct/internal/telemetry"
	"github.com/jmylchreest/tinct/internal/version"
	"github.com/jmylchreest/tinct/pkg/util/subprocess"
)

const (
	pluginTypeAll    = "all"
	pluginTypeOutput = "output"
	pluginTypeInput  = "input"
)

// isValidPath validates the literal executable path passed to os/exec.
func isValidPath(path string) bool { return subprocess.ValidPath(path) }

var (
	// Generate command flags.
	generateInputPlugin   string
	generateOutputs       []string
	generateDryRun        bool
	generatePreview       bool
	generateSavePalette   string
	generateVerbose       bool
	generatePluginArgs    map[string]string
	generateBackend       string
	generateSkipManaged   []string
	generateMatugenConfig string
	generateForce         bool

	// generateManifestManager is the manifest manager for tracking generated files.
	generateManifestManager *manifest.Manager
)

// generateCmd represents the generate command.
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate configuration files from a colour palette",
	Long:  "", // Set dynamically in Help()
	RunE:  runGenerate,
}

func init() {
	// Note: Plugin manager is initialised in root.go and flags are registered there.

	// Input plugin selection (required).
	generateCmd.Flags().StringVarP(&generateInputPlugin, "input", "i", "", "Input plugin (required: image, file)")
	_ = generateCmd.MarkFlagRequired("input") // Error only occurs if flag doesn't exist, which is impossible here

	// Output plugin selection.
	generateCmd.Flags().StringSliceVarP(&generateOutputs, "outputs", "o", []string{pluginTypeAll}, "Output plugins (comma-separated or 'all')")

	// General options.
	generateCmd.Flags().BoolVar(&generateDryRun, "dry-run", false, "Preview without writing files")
	generateCmd.Flags().BoolVar(&generatePreview, "preview", false, "Show colour palette preview")
	generateCmd.Flags().StringVar(&generateSavePalette, "save-palette", "", "Save JSON palette to file or - for stdout")
	generateCmd.Flags().StringVar(&generateBackend, "backend", "kmeans", "Colour extraction backend (kmeans)")
	generateCmd.Flags().BoolVarP(&generateVerbose, "verbose", "v", false, "Verbose output")
	generateCmd.Flags().StringToStringVar(&generatePluginArgs, "plugin-args", nil, "Plugin-specific arguments (key=value format, repeatable for multiple plugins)")
	generateCmd.Flags().StringSliceVar(&generateSkipManaged, "skip-managed", nil, "Skip managed output plugins (comma-separated plugin names or all)")
	generateCmd.Flags().StringVar(&generateMatugenConfig, "matugen-config", "", "Matugen configuration to inspect for managed outputs")
	generateCmd.Flags().BoolVar(&generateForce, "force", false, "Overwrite untracked files without prompting")

	// Override Help method to generate dynamic help text with filtered flags.
	generateCmd.SetHelpFunc(customGenerateHelp)

	// Register --<plugin>.<arg> flags for installed external plugins,
	// so users can use the same dot-prefix syntax as built-ins instead
	// of the awkward --plugin-args JSON form.
	registerExternalPluginFlags(generateCmd)
}

// runGenerate executes the generate command.
func runGenerate(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()

	// Merge values from dynamic --<plugin>.<arg> flags into the
	// shared --plugin-args map before the executor reads it.
	generatePluginArgs = collectExternalPluginFlags(cmd, generatePluginArgs)

	var err error
	generateManifestManager, err = manifest.NewManager("")
	if err != nil {
		return fmt.Errorf("failed to initialize manifest: %w", err)
	}
	if err := generateManifestManager.Load(); err != nil {
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	if err := loadAndConfigurePlugins(); err != nil {
		return err
	}

	inputPlugin, err := getAndValidateInputPlugin()
	if err != nil {
		return err
	}

	result, err := generateTheme(cmd, inputPlugin)
	if err != nil {
		return err
	}
	palette, alternatePalette := result.primary, result.alternate
	wallpaperPath, wallpaperRawPath, alternatePath := result.wallpaper, result.raw, result.alternatePath
	if err := handlePaletteOutput(palette); err != nil {
		return err
	}

	outputPlugins, err := selectOutputPlugins()
	if err != nil {
		return err
	}

	if err := runGlobalHookScript(ctx, "pre-generate", generateVerbose, generateDryRun); err != nil {
		if generateVerbose {
			fmt.Fprintf(os.Stderr, " Global pre-hook failed: %v\n", err)
		}
	}

	// External plugins keep one subprocess alive across their whole
	// call sequence (Validate → Hooks → PreExecute → Generate →
	// PostExecute). Shut them down once the run is over, including the
	// input plugin, whose wallpaper-path accessors are read above.
	defer closePlugins(outputPlugins)
	defer closePlugins([]input.Plugin{inputPlugin})

	executions := preparePluginExecutions(ctx, outputPlugins, alternatePalette)
	successCount := generateAndWriteFiles(executions, palette, alternatePalette, wallpaperPath, wallpaperRawPath, alternatePath)

	if !generateDryRun {
		runPostExecutionHooks(ctx, executions, wallpaperPath)

		if err := runGlobalHookScript(ctx, "post-generate", generateVerbose, generateDryRun); err != nil {
			if generateVerbose {
				fmt.Fprintf(os.Stderr, " Global post-hook failed: %v\n", err)
			}
		}

		if err := generateManifestManager.Save(); err != nil {
			fmt.Fprintf(os.Stderr, " Warning: failed to save manifest: %v\n", err)
		}
	}

	summaryErr := printGenerationSummary(successCount, executions)
	sendGenerateTelemetry(ctx, executions, palette)

	if summaryErr != nil {
		return summaryErr
	}
	return result.finish(cmd, successCount)
}

type generatedTheme struct {
	primary, alternate                    *colour.CategorisedPalette
	master, wallpaper, raw, alternatePath string
}

func (result *generatedTheme) finish(cmd *cobra.Command, successCount int) error {
	palette := result.primary
	if !generateDryRun && successCount > 0 {
		if err := rememberWallpaper(result.master, palette); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: saving wallpaper state: %v\n", err)
		}
	}
	if generateSavePalette == "-" {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(palette)
	}
	return nil
}

// closePlugins shuts down any plugin holding a live subprocess.
// In-tree plugins don't implement pluginCloser and are skipped.
func closePlugins[T any](plugins []T) {
	for _, p := range plugins {
		if closer, ok := any(p).(pluginCloser); ok {
			closer.Close()
		}
	}
}

// pluginCloser is implemented by external plugin wrappers, which cache a
// plugin subprocess for the duration of a run.
type pluginCloser interface{ Close() }

// runGlobalHookScript executes a global hook script if it exists.
// Looks for scripts at ~/.config/tinct/hooks/{hook-name}.sh.
func runGlobalHookScript(ctx context.Context, hookName string, verbose, dryRun bool) error {
	if dryRun {
		return nil // Don't run hooks in dry-run mode
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil // Silently skip if we can't get config dir
	}

	hookPath := filepath.Join(configDir, "tinct", "hooks", fmt.Sprintf("%s.sh", hookName))

	// Check if hook exists and is executable.
	info, err := os.Stat(hookPath)
	if os.IsNotExist(err) {
		return nil // No hook, that's fine
	}
	if err != nil {
		return err
	}

	// Check if executable.
	if info.Mode()&0o111 == 0 {
		if verbose {
			fmt.Fprintf(os.Stderr, " Hook script exists but is not executable: %s\n", hookPath)
		}
		return nil
	}

	// Validate path to prevent command injection.
	if !isValidPath(hookPath) {
		return fmt.Errorf("invalid hook path: contains suspicious characters")
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "→ Running global %s hook: %s\n", hookName, hookPath)
	}

	// Execute the script.
	hookCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// #nosec G204 -- hookPath is validated to be a safe file path
	cmd := subprocess.CommandContext(hookCtx, hookPath)

	// Set environment variables for the hook script.
	env := append(os.Environ(),
		"TINCT_HOOK="+hookName,
		"TINCT_VERSION="+getVersion(),
	)

	// Only set TINCT_VERBOSE if verbose is true (script can check if var exists).
	if verbose {
		env = append(env, "TINCT_VERBOSE=true")
	}

	cmd.Env = env

	output, err := cmd.CombinedOutput()
	if err != nil {
		if len(output) > 0 {
			return fmt.Errorf("%w: %s", err, string(output))
		}
		return err
	}

	// Always show script output - the script itself decides what to output based on TINCT_VERBOSE.
	if len(output) > 0 {
		fmt.Fprintf(os.Stderr, "  %s\n", string(output))
	}

	return nil
}

// getVersion returns the current version.
func getVersion() string {
	return version.Short()
}

// customGenerateHelp provides dynamic help that filters flags based on selected plugins.
func customGenerateHelp(cmd *cobra.Command, args []string) {
	// Parse which input and output plugins are requested
	inputPlugin, err := cmd.Flags().GetString("input")
	if err != nil {
		inputPlugin = "" // fallback to showing all plugins
	}
	outputPlugins, err := cmd.Flags().GetStringSlice("outputs")
	if err != nil {
		outputPlugins = []string{} // fallback to showing all plugins
	}

	// If specific plugins are selected, show plugin-specific help and filter flags
	if inputPlugin != "" || (len(outputPlugins) > 0 && outputPlugins[0] != pluginTypeAll) {
		showPluginSpecificHelp(cmd, args, inputPlugin, outputPlugins)
		return
	}

	// No specific plugins selected - show general help with plugin lists and examples
	cmd.Long = buildGeneralHelp()
	cmd.Parent().HelpFunc()(cmd, args)
}

// showPluginSpecificHelp displays help for specific plugins with filtered flags.
func showPluginSpecificHelp(cmd *cobra.Command, args []string, inputPlugin string, outputPlugins []string) {
	cmd.Long = buildPluginSpecificHelp(inputPlugin, outputPlugins)

	// Build filtered flag set for selected plugins
	filteredFlags := buildFilteredFlagSet(inputPlugin, outputPlugins)

	// Temporarily hide non-relevant flags
	hideNonMatchingFlags(cmd, filteredFlags)

	// Show help with filtered flags
	cmd.Parent().HelpFunc()(cmd, args)

	// Restore all flags to visible
	restoreAllFlags(cmd)
}

// buildFilteredFlagSet creates a set of flags that should be shown for selected plugins.
func buildFilteredFlagSet(inputPlugin string, outputPlugins []string) map[string]bool {
	filteredFlags := make(map[string]bool)

	// Add selected input plugin flags
	if inputPlugin != "" {
		if plugin, ok := sharedPluginManager.GetInputPlugin(inputPlugin); ok {
			addFlagHelpToSet(filteredFlags, plugin.GetFlagHelp())
		}
	}

	// Add output plugin flags - either specific plugins or all enabled plugins
	if len(outputPlugins) > 0 && outputPlugins[0] == pluginTypeAll {
		// Include flags for all enabled output plugins
		for _, plugin := range sharedPluginManager.AllOutputPlugins() {
			addFlagHelpToSet(filteredFlags, plugin.GetFlagHelp())
		}
	} else if len(outputPlugins) > 0 {
		// Include flags for specifically selected output plugins
		for _, outputName := range outputPlugins {
			if plugin, ok := sharedPluginManager.GetOutputPlugin(outputName); ok {
				addFlagHelpToSet(filteredFlags, plugin.GetFlagHelp())
			}
		}
	}

	return filteredFlags
}

// getAllPluginFlags returns a set of all flags from all plugins.
func getAllPluginFlags() map[string]bool {
	allPluginFlags := make(map[string]bool)

	// Add input plugin flags
	for _, plugin := range sharedPluginManager.AllInputPlugins() {
		addFlagHelpToSet(allPluginFlags, plugin.GetFlagHelp())
	}

	// Add output plugin flags
	for _, plugin := range sharedPluginManager.AllOutputPlugins() {
		addFlagHelpToSet(allPluginFlags, plugin.GetFlagHelp())
	}

	return allPluginFlags
}

// addFlagHelpToSet adds flag names and shorthands from FlagHelp to a set.
func addFlagHelpToSet(flagSet map[string]bool, flagHelp []input.FlagHelp) {
	for _, fh := range flagHelp {
		flagSet[fh.Name] = true
		if fh.Shorthand != "" {
			flagSet[fh.Shorthand] = true
		}
	}
}

// hideNonMatchingFlags temporarily hides flags not in the filtered set.
func hideNonMatchingFlags(cmd *cobra.Command, filteredFlags map[string]bool) {
	allPluginFlags := getAllPluginFlags()

	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		// Core flags (not plugin-specific) are always shown
		if !allPluginFlags[flag.Name] {
			return
		}
		// Hide plugin flags that aren't in the filtered set
		if !filteredFlags[flag.Name] {
			flag.Hidden = true
		}
	})
}

// restoreAllFlags makes all flags visible again.
func restoreAllFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		flag.Hidden = false
	})
}

// buildPluginSpecificHelp builds help text for specific plugin(s).
func buildPluginSpecificHelp(inputPlugin string, outputPlugins []string) string {
	var help strings.Builder

	// Show input plugin description if specified
	if inputPlugin != "" {
		if plugin, ok := sharedPluginManager.GetInputPlugin(inputPlugin); ok {
			fmt.Fprintf(&help, "Input Plugin: %s\n", plugin.Name())
			fmt.Fprintf(&help, "%s\n\n", plugin.Description())
		}
	}

	// Show output plugin descriptions - either specific plugins or all enabled plugins
	if len(outputPlugins) > 0 && outputPlugins[0] == pluginTypeAll {
		// List all enabled output plugins
		allPlugins := sharedPluginManager.AllOutputPlugins()
		if len(allPlugins) > 0 {
			help.WriteString("Output Plugins (all enabled):\n")
			for _, plugin := range allPlugins {
				fmt.Fprintf(&help, "  %s - %s\n", plugin.Name(), plugin.Description())
			}
			help.WriteString("\n")
		}
	} else if len(outputPlugins) > 0 {
		// List specifically selected output plugins
		help.WriteString("Output Plugins:\n")
		for _, outputName := range outputPlugins {
			if plugin, ok := sharedPluginManager.GetOutputPlugin(outputName); ok {
				fmt.Fprintf(&help, "  %s - %s\n", plugin.Name(), plugin.Description())
			}
		}
		help.WriteString("\n")
	}

	return help.String()
}

// buildGeneralHelp builds the general help text with plugin lists and examples.
func buildGeneralHelp() string {
	var help strings.Builder
	help.WriteString(`Generate configuration files for various applications from a colour palette.

The palette can be created from an image, loaded from a file, or built from
command-line colour specifications. Generated files are written to their
default locations or a custom output directory.

Input Plugins:
`)

	// List available input plugins
	for _, plugin := range sharedPluginManager.AllInputPlugins() {
		fmt.Fprintf(&help, "  %-12s - %s\n", plugin.Name(), plugin.Description())
	}

	help.WriteString("\nOutput Plugins:\n")

	// List output plugins
	for _, plugin := range sharedPluginManager.AllOutputPlugins() {
		fmt.Fprintf(&help, "  %-12s - %s\n", plugin.Name(), plugin.Description())
	}

	help.WriteString(`  all          - Run all available output plugins (default)

Examples:
  # From image - generate all outputs
  tinct generate --input image -p wallpaper.jpg

  # From palette file - specific output
  tinct generate --input file -p theme.json --outputs hyprland

  # From colours - generate for specific app
  tinct generate --input file \
    --colour background=#1e1e2e \
    --colour foreground=#cdd6f4 \
    --colour accent1=#89b4fa \
    --outputs hyprland

  # Generate image with Google Imagen and extract colors
  tinct generate -i google-genai --prompt "sunset over mountains"

  # Extract from image with custom colour count
  tinct generate -i image -p wallpaper.jpg -c 32 --preview

Use 'tinct generate -i <plugin> --help' to see plugin-specific options.`)

	return help.String()
}

// savePalette saves a categorised palette to a JSON file.
func savePalette(palette *colour.CategorisedPalette, path string) error {
	data, err := palette.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal palette: %w", err)
	}

	// Ensure directory exists.
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// setPluginArgs sets custom arguments for a plugin.
func setPluginArgs(mgr *manager.Manager, pluginName, pluginType, argsJSON string) error {
	// Parse JSON args.
	var args map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	// Get the plugin and set args based on type.
	if pluginType == pluginTypeOutput {
		plugin, ok := mgr.GetOutputPlugin(pluginName)
		if !ok {
			return fmt.Errorf("plugin not found")
		}

		// Check if it's an external plugin that supports args.
		if extPlugin, ok := plugin.(*manager.ExternalOutputPlugin); ok {
			extPlugin.SetArgs(args)
		}
	}

	// Input plugins also receive their args through GenerateOptions at
	// Generate time. Setting them here as well is what lets an external
	// input plugin's optional Validator see the same values, since
	// Validate() runs before Generate() and reads the stored args.
	if pluginType == pluginTypeInput {
		plugin, ok := mgr.GetInputPlugin(pluginName)
		if !ok {
			return fmt.Errorf("plugin not found")
		}

		if extPlugin, ok := plugin.(*manager.ExternalInputPlugin); ok {
			extPlugin.SetArgs(args)
		}
	}

	return nil
}

// setPluginDryRun sets dry-run mode for a plugin.
func setPluginDryRun(mgr *manager.Manager, pluginName, pluginType string, dryRun bool) error {
	// Get the plugin and set dry-run based on type.
	if pluginType == pluginTypeOutput {
		plugin, ok := mgr.GetOutputPlugin(pluginName)
		if !ok {
			return fmt.Errorf("plugin not found")
		}

		// Check if it's an external plugin that supports dry-run.
		if extPlugin, ok := plugin.(*manager.ExternalOutputPlugin); ok {
			extPlugin.SetDryRun(dryRun)
		}
	}
	// Could add input plugin support here in the future.

	return nil
}

// writeFile writes content to a file, creating directories as needed.
func writeFile(path string, content []byte, verbose bool) error {
	// Expand ~ to home directory.
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(home, path[2:])
	}

	// Ensure directory exists.
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Backup disabled: backup operation interferes with file watchers (e.g., Zed editor).
	// Reading the old file before writing the new one causes file watchers to see stale content.
	if verbose {
		if _, err := os.Stat(path); err == nil {
			fmt.Fprintf(os.Stderr, "   Skipping backup (file watcher compatibility)\n")
		}
	}

	// Refuse to write through symlinks to prevent symlink-following attacks.
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write to symlink: %s", path)
		}
	}

	// Write new content to the original file.
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// sendGenerateTelemetry sends anonymous telemetry events for the generate command.
// Events are dispatched asynchronously and batched into as few HTTP requests as
// possible. The function blocks until all events have been sent or ctx expires.
// It never affects the CLI's behaviour; failures are silently discarded.
// It sends:
//   - One "generate" summary event with overall stats
//   - One "plugin_used" event per output plugin (for per-plugin popularity analytics)
func sendGenerateTelemetry(ctx context.Context, executions []pluginExecution, palette *colour.CategorisedPalette) { //nolint:gocyclo
	client := telemetry.New(telemetry.WithVerbose(generateVerbose))
	if !client.IsEnabled() {
		return
	}

	// Collect output plugin names.
	pluginNames := make([]string, 0, len(executions))
	for _, exec := range executions {
		pluginNames = append(pluginNames, exec.plugin.Name())
	}

	// Determine theme type string.
	themeType := ""
	if palette != nil {
		themeType = palette.ThemeType.String()
	}

	// Send the summary event.
	summaryEvent := telemetry.NewGenerateEvent(telemetry.GenerateEventParams{
		InputPlugin:     generateInputPlugin,
		OutputPlugins:   pluginNames,
		ThemeType:       themeType,
		SeedMode:        commonflags.SeedMode,
		Backend:         generateBackend,
		ExtractAmbience: commonflags.ExtractAmbience,
		DryRun:          generateDryRun,
		DualTheme:       !globalNoDesaturation,
	})
	client.Send(summaryEvent)

	// Send one event per output plugin for per-plugin analytics.
	// statsfactory can count/filter these by plugin.status, plugin.external, plugin.name natively.
	for _, exec := range executions {
		_, isExternal := exec.plugin.(*manager.ExternalOutputPlugin)

		var status string
		switch {
		case !exec.skip && len(exec.writtenFiles) > 0:
			status = telemetry.StatusOK
		case !exec.skip && len(exec.writtenFiles) == 0:
			// Plugin ran to completion without being skipped but wrote no
			// tracked files. Side-effect-only plugins (e.g. notify-send)
			// legitimately produce no files. Treat as "ok".
			status = telemetry.StatusOK
		case exec.skip && len(exec.writtenFiles) == 0 && exec.skipReason != "":
			// Distinguish skipped (never attempted) from failed (attempted but errored).
			// Pre-hook skips and validation failures never reach generation,
			// while generation/write failures set skip=true after an attempt.
			if strings.HasPrefix(exec.skipReason, "validation failed:") ||
				exec.skipReason == "" ||
				(!strings.HasPrefix(exec.skipReason, "generation failed:") &&
					!strings.HasPrefix(exec.skipReason, "dual-theme generation failed:") &&
					!strings.HasPrefix(exec.skipReason, "write failed:")) {

				status = telemetry.StatusSkipped
			} else {
				status = telemetry.StatusFailed
			}
		default:
			status = telemetry.StatusFailed
		}

		client.Send(telemetry.NewPluginUsedEvent(exec.plugin.Name(), exec.plugin.Version(), isExternal, status))
	}

	// Flush waits for the background worker to send all queued events.
	// The context bounds the maximum wait time so telemetry never stalls the CLI.
	client.Flush(ctx)
}

func generateTheme(cmd *cobra.Command, inputPlugin input.Plugin) (*generatedTheme, error) {
	ctx := cmd.Context()
	treatment, err := readTreatment(cmd)
	if err != nil {
		return nil, err
	}
	guided, overrides, err := treatment.guide(cmd, inputPlugin.Name())
	if err != nil {
		return nil, err
	}
	if guided != nil {
		original := aiflags.Prompt
		defer func() { aiflags.Prompt = original }()
		aiflags.Prompt += recolour.Prompt(guided)
	}
	master := cmd.Flag("wallpaper").Value.String()
	if !treatment.enabled && (master != "" || len(treatment.flags) > 0) {
		return nil, fmt.Errorf("wallpaper controls require --recolour (or --recolor)")
	}
	rawPalette, wallpaperPath, wallpaperRawPath, err := generateInputPalette(ctx, inputPlugin)
	if err != nil {
		return nil, err
	}

	palette, alternatePalette := categorizePalette(rawPalette, inputPlugin, !globalNoDesaturation)

	if guided != nil {
		palette, alternatePalette = guided, opposite(guided)
	}
	if master == "" {
		master = wallpaperPath
	}
	alternatePath := wallpaperPath
	if treatment.enabled && !generateDryRun {
		if master == "" {
			master = lastWallpaper().Master
		}
		wallpaperPath, alternatePath, err = treatment.render(master, palette, alternatePalette, overrides)
		if err != nil {
			return nil, fmt.Errorf("recolour: %w", err)
		}
		wallpaperRawPath = wallpaperPath
	}
	return &generatedTheme{primary: palette, alternate: alternatePalette, master: master, wallpaper: wallpaperPath, raw: wallpaperRawPath, alternatePath: alternatePath}, nil
}

func (t *treatment) guide(cmd *cobra.Command, plugin string) (*colour.CategorisedPalette, recolour.Options, error) {
	path := cmd.Flag("ai.palette").Value.String()
	if path == "" {
		return nil, nil, nil
	}
	switch plugin {
	case "google-genai", "openai", "openrouter", "minimax":
	default:
		return nil, nil, fmt.Errorf("--ai.palette requires an AI input")
	}
	if cmd.Flags().Changed("wallpaper") {
		return nil, nil, fmt.Errorf("--ai.palette already supplies a generated wallpaper")
	}
	if !recolourRequested(cmd) {
		t.enabled = true
	}
	return readPalette(cmd, path)
}
