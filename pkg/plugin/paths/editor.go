package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// EditorThemeDirs finds the theme directories used by the bundled editor plugins.
// With fallback enabled, generation can export to the native directory on a fresh installation.
func EditorThemeDirs(editor string, fallback bool) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}
	native := filepath.Join(home, ".config", editor)
	var roots []string
	switch editor {
	case "zed":
		roots = []string{native, filepath.Join(home, ".var", "app", "dev.zed.Zed", "config", "zed")}
	case "opencode":
		roots = []string{filepath.Join(XDGConfigDir(), editor), native}
	default:
		return nil, fmt.Errorf("unknown editor %q", editor)
	}
	var dirs []string
	for _, root := range roots {
		dir := filepath.Join(root, "themes")
		if _, err := os.Stat(root); err == nil && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	if len(dirs) == 0 && fallback {
		return []string{filepath.Join(native, "themes")}, nil
	}
	return dirs, nil
}
