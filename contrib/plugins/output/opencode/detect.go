package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/jmylchreest/tinct/pkg/util/appdetect"
	"github.com/jmylchreest/tinct/pkg/util/subprocess"
)

// terminalFormat is the theme format the terminal client reads.
type terminalFormat string

const (
	formatV1 terminalFormat = "v1"
	formatV2 terminalFormat = "v2"
)

// clientBinaries are the executables that can report an OpenCode version. The
// service binary is included because some installs expose only that one.
var clientBinaries = []string{"opencode", "opencode-cli"}

// versionPattern matches the leading version in output such as "opencode v2.6.7"
// and in the bare "2.6.7" some builds print.
var versionPattern = regexp.MustCompile(`v?(\d+)\.(\d+)(?:\.\d+)?`)

// resolveTerminalFormat decides which theme format to write. An explicit
// override wins; otherwise the installed client is asked for its version. V1 is
// the fallback because the V2 client still converts V1 themes, while a V1
// client cannot read a V2 theme at all.
func resolveTerminalFormat(ctx context.Context, override string) (terminalFormat, string, error) {
	switch strings.ToLower(strings.TrimSpace(override)) {
	case "v1":
		return formatV1, "forced by --opencode.format", nil
	case "v2":
		return formatV2, "forced by --opencode.format", nil
	case "", "auto":
	default:
		return "", "", fmt.Errorf("invalid --opencode.format %q: expected auto, v1 or v2", override)
	}

	for _, binary := range clientBinaries {
		path, err := exec.LookPath(binary)
		if err != nil {
			continue
		}
		out, err := subprocess.Probe(ctx, path, "--version")
		if err != nil {
			continue
		}
		major, ok := parseMajorVersion(string(out))
		if !ok {
			continue
		}
		if major >= 2 {
			return formatV2, fmt.Sprintf("%s reports major version %d", binary, major), nil
		}
		return formatV1, fmt.Sprintf("%s reports major version %d", binary, major), nil
	}

	return formatV1, "no OpenCode client answered a version query; writing V1, which V2 clients still convert", nil
}

// parseMajorVersion reads the major version from the first line of a version
// string.
func parseMajorVersion(out string) (int, bool) {
	line := out
	if idx := strings.IndexAny(line, "\r\n"); idx >= 0 {
		line = line[:idx]
	}
	match := versionPattern.FindStringSubmatch(line)
	if match == nil {
		return 0, false
	}
	major, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false
	}
	return major, true
}

// desktopBinaries and desktopPaths are the markers that indicate the Desktop
// app is installed. The binary covers package installs; the directories cover
// installs whose launcher is not on PATH.
var (
	desktopBinaries = []string{"opencode-desktop"}
	desktopPaths    = []string{"~/.local/share/rune-opencode.stable", "~/.config/opencode-desktop"}
)

// flatpakAppID is the Flathub package for the Desktop app. It wraps the same
// Linux build as a native install, but Flatpak points the sandbox's
// XDG_CONFIG_HOME at ~/.var/app/<id>/config, so it reads themes from there
// rather than from ~/.config/opencode/themes.
const flatpakAppID = "ai.opencode.opencode"

// flatpakInstalled reports whether the Desktop Flatpak is present. Only paths
// under the user's home are checked: a user install leaves a directory under
// ~/.local/share/flatpak/app, and any install creates ~/.var/app/<id> the first
// time the app runs.
func flatpakInstalled() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	for _, path := range []string{
		filepath.Join(home, ".var", "app", flatpakAppID),
		filepath.Join(home, ".local", "share", "flatpak", "app", flatpakAppID),
	} {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

// flatpakThemesDir returns the themes directory the Desktop Flatpak reads, or
// an empty string when the Flatpak is not installed.
func flatpakThemesDir() string {
	if !flatpakInstalled() {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".var", "app", flatpakAppID, "config", "opencode", "themes")
}

// resolveDesktop decides whether to write a Desktop theme file.
func resolveDesktop(override string) (bool, string) {
	switch strings.ToLower(strings.TrimSpace(override)) {
	case "on", "true", "yes", "1":
		return true, "forced on by --opencode.desktop"
	case "off", "false", "no", "0":
		return false, "forced off by --opencode.desktop"
	}
	if appdetect.IsPresentAny(desktopBinaries, desktopPaths) {
		return true, "OpenCode Desktop detected"
	}
	if flatpakInstalled() {
		return true, "OpenCode Desktop Flatpak detected"
	}
	return false, "OpenCode Desktop not detected"
}
