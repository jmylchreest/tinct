package thememanager

import (
	"context"

	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/jmylchreest/tinct/pkg/plugin/paths"
)

type Observation struct {
	ManagedTarget
	Reason string
}

func Discover(ctx context.Context, managers ...Manager) ([]Observation, error) {
	var found []Observation
	var errs []error
	for _, m := range managers {
		ok, err := m.Detect(ctx)
		if ok && err == nil {
			var targets []ManagedTarget
			targets, err = m.ListManaged(ctx)
			for _, target := range targets {
				reason := target.Description
				if reason == "" {
					reason = fmt.Sprintf("%s manages template %s", m.ID(), target.SourceID)
				}
				if target.Hint != "" {
					reason += ". " + target.Hint
				}
				found = append(found, Observation{target, reason})
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", m.ID(), err))
		}
	}
	return found, errors.Join(errs...)
}

// canonical resolves existing symlink ancestors even before the palette exists.
func canonical(path string) string {
	path, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return filepath.Join(canonical(parent), filepath.Base(path))
}

func (o Observation) Matches(ids []string, dir string, files []string) bool {
	if len(o.Paths) == 0 {
		return slices.Contains(ids, o.TargetID)
	}
	for _, file := range files {
		for _, path := range o.Paths {
			if canonical(filepath.Join(dir, file)) == canonical(path) {
				return true
			}
		}
	}
	return false
}

type Noctalia struct{}

func (Noctalia) ID() string { return "Noctalia Shell" }
func (Noctalia) Detect(context.Context) (bool, error) {
	_, err := exec.LookPath("noctalia")
	return err == nil, nil
}

// config-get prints TOML values, including single-quoted template IDs.
func noctaliaValue[T bool | []string](ctx context.Context, key string, dest *T) error {
	b, err := exec.CommandContext(ctx, "noctalia", "msg", "config-get", key).Output() // #nosec G204 -- fixed executable and config-get arguments; keys are selected by this adapter.
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	var result struct{ Value T }
	if _, err = toml.Decode("value = "+string(b), &result); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dest = result.Value
	return nil
}

func (Noctalia) ListManaged(ctx context.Context) ([]ManagedTarget, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var out []ManagedTarget
	var errs []error
	aliases := map[string][]string{"qt": {"qt5", "qt6"}, "kcolorscheme": {"kde-plasma"}, "lazyvim": {"neovim"}, "spicetify-noctalia": {"spicetify"}}
	for _, group := range []string{"builtin", "community"} {
		var enabled bool
		if err := noctaliaValue(ctx, "theme.templates.enable_"+group+"_templates", &enabled); err != nil {
			errs = append(errs, err)
			continue
		}
		if !enabled {
			continue
		}
		var ids []string
		if err := noctaliaValue(ctx, "theme.templates."+group+"_ids", &ids); err != nil {
			errs = append(errs, err)
			continue
		}
		for _, id := range ids {
			targets := aliases[id]
			if len(targets) == 0 {
				targets = []string{id}
			}
			for _, name := range targets {
				t := ManagedTarget{SourceID: id, TargetID: name, Hint: "Disable " + id + " in Noctalia Settings → Templates."}
				t.AdvisoryOnly = id == "qt"
				if group == "builtin" && id == "luciole" {
					t.Paths = []string{filepath.Join(paths.XDGConfigDir(), "luciole", "colors.toml")}
					t.Hint = "Disable Luciole in Noctalia Settings → Templates."
				}
				out = append(out, t)
			}
		}
	}
	var greeter bool
	if err := noctaliaValue(ctx, "shell.greeter_sync.auto_sync", &greeter); err != nil {
		errs = append(errs, err)
	} else if greeter {
		out = append(out, ManagedTarget{SourceID: "greeter auto-sync", TargetID: "noctalia-greeter", Description: "Noctalia auto-syncs shell colours to the login screen and may request authorization", Hint: "Disable Auto-Sync Greeter in Noctalia Settings to stop automatic sync."})
	}
	return out, errors.Join(errs...)
}

type Matugen struct{ Config string }

func (Matugen) ID() string { return "Matugen" }
func (m Matugen) config() string {
	if m.Config != "" {
		return m.Config
	}
	return filepath.Join(paths.XDGConfigDir(), "matugen", "config.toml")
}
func (m Matugen) Detect(context.Context) (bool, error) {
	_, err := os.Stat(m.config())
	if errors.Is(err, os.ErrNotExist) && m.Config == "" {
		return false, nil
	}
	return err == nil, err
}
func (m Matugen) ListManaged(context.Context) ([]ManagedTarget, error) {
	var config struct {
		Templates map[string]struct {
			Output  matugenPaths `toml:"output_path"`
			Enabled *bool        `toml:"enabled"`
		}
	}
	if _, err := toml.DecodeFile(m.config(), &config); err != nil {
		return nil, err
	}
	var out []ManagedTarget
	for _, id := range slices.Sorted(maps.Keys(config.Templates)) {
		template := config.Templates[id]
		if template.Enabled != nil && !*template.Enabled {
			continue
		}
		for _, path := range template.Output {
			if path == "" {
				continue
			}
			if strings.HasPrefix(path, "~/") {
				home, err := os.UserHomeDir()
				if err != nil {
					return out, err
				}
				path = filepath.Join(home, path[2:])
			} else if !filepath.IsAbs(path) {
				path = filepath.Join(filepath.Dir(m.config()), path)
			}
			out = append(out, ManagedTarget{SourceID: id, Paths: []string{path}, Hint: "Configured output: " + path})
		}
	}
	return out, nil
}

// Matugen accepts either a single destination or a list of configured destinations.
type matugenPaths []string

func (dest *matugenPaths) UnmarshalTOML(value any) error {
	switch v := value.(type) {
	case string:
		*dest = []string{v}
	case []any:
		for _, item := range v {
			path, ok := item.(string)
			if !ok {
				return fmt.Errorf("expected output path string, got %T", item)
			}
			*dest = append(*dest, path)
		}
	default:
		return fmt.Errorf("expected output path or list, got %T", v)
	}
	return nil
}
