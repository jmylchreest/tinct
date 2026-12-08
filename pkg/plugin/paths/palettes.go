package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jmylchreest/tinct/pkg/plugin/config"
	"github.com/jmylchreest/tinct/pkg/util/appdetect"
)

const (
	// ptyxisAppID matches APP_ID in Ptyxis's meson build — the GNOME-style
	// reverse-DNS application id used as the user-data subdirectory name.
	// Ref: ptyxis_get_user_palettes_dir() in src/ptyxis-palette.c.
	ptyxisAppID = "org.gnome.Ptyxis"

	// ptyxisFlatpakID is the Flathub application id for Ptyxis. Inside the
	// sandbox XDG_DATA_HOME maps to ~/.var/app/<flatpak-id>/data, so the
	// host-visible palette dir is ~/.var/app/<flatpak-id>/data/<app-id>/palettes.
	ptyxisFlatpakID = "app.devsuite.Ptyxis"
)

// PtyxisNativeDataDir returns Ptyxis's user data dir for a native install:
// $XDG_DATA_HOME/org.gnome.Ptyxis (default ~/.local/share/org.gnome.Ptyxis).
func PtyxisNativeDataDir() string {
	return filepath.Join(XDGDataDir(), ptyxisAppID)
}

// PtyxisFlatpakDataDir returns Ptyxis's user data dir as visible from the host
// when Ptyxis is installed via Flatpak.
func PtyxisFlatpakDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".var", "app", ptyxisFlatpakID, "data", ptyxisAppID), nil
}

// PtyxisPaletteDir resolves the output directory used by the native and Flatpak plugins.
func PtyxisPaletteDir(override string) (string, error) {
	if dir := config.Resolve("ptyxis", "output_dir", override, ""); dir != "" {
		return dir, nil
	}
	flatpakData, err := PtyxisFlatpakDataDir()
	if err != nil {
		return "", err
	}
	native := PtyxisNativeDataDir()
	if appdetect.GetInstallationType([]string{"ptyxis"}, []string{native, flatpakData}) == "flatpak" {
		return filepath.Join(flatpakData, "palettes"), nil
	}
	return filepath.Join(native, "palettes"), nil
}

// AwobThemesDir resolves awob's theme root, including the plugin configuration override.
func AwobThemesDir(override string) string {
	return config.Resolve("awob", "output_dir", override, filepath.Join(XDGConfigDir(), "awob", "themes"))
}

// SpicetifyThemeDir returns the home-relative theme directory used by Spicetify.
func SpicetifyThemeDir(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "spicetify", "Themes", "tinct"), nil
}

// OutputDirArg reads the standard output-dir plugin argument and expands a leading tilde.
func OutputDirArg(args map[string]any) (string, error) {
	dir, ok := args["output-dir"].(string)
	if !ok {
		return "", nil
	}
	if dir != "~" && !strings.HasPrefix(dir, "~/") {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(dir, "~"), "/")), nil
}

// KeylightdTrayDir is the CSS destination used by keylightd-tray.
func KeylightdTrayDir() string {
	return config.Resolve("keylightd-tray", "output_dir", "", filepath.Join(XDGConfigDir(), "keylightd", "keylightd-tray"))
}
