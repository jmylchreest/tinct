package thememanager

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverNoctalia(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	discover := func() ([]Observation, error) { return Discover(t.Context(), Noctalia{}) }
	if got, err := discover(); len(got) != 0 || err != nil {
		t.Fatalf("absent shell: %v, %v", got, err)
	}
	script := `#!/bin/sh
[ "$1 $2" = 'msg config-get' ] || exit 1
case "$3" in
 theme.templates.enable_builtin_templates) echo true ;;
 theme.templates.builtin_ids) echo "[ 'luciole', 'qt', 'kcolorscheme' ]" ;;
 theme.templates.enable_community_templates) echo "$COMMUNITY" ;;
 theme.templates.community_ids) echo '["some-external-app"]' ;;
 *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "noctalia"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(dir, "luciole")
	if err := os.Mkdir(live, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(live, alias); err != nil {
		t.Fatal(err)
	}
	for _, community := range []string{"true", "false"} {
		t.Setenv("COMMUNITY", community)
		got, err := discover()
		if err == nil {
			t.Fatal("missing greeter IPC error")
		}
		byID := map[string]Observation{}
		for _, o := range got {
			byID[o.TargetID] = o
		}
		_, ok := byID["some-external-app"]
		if ok != (community == "true") {
			t.Fatalf("unexpected community discovery: %v", byID)
		}
		for _, name := range []string{"qt5", "qt6", "kde-plasma"} {
			if !byID[name].Matches([]string{name}, "", nil) {
				t.Errorf("missing alias %s", name)
			}
		}
		o := byID["luciole"]
		if !o.Matches(nil, alias, []string{"colors.toml"}) || o.Matches(nil, dir, []string{"colors.toml"}) {
			t.Errorf("incorrect live/export detection: %v", o)
		}
	}
}

func TestDiscoverMatugenDestinations(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(t.TempDir(), "config.toml")
	m := Matugen{Config: config}
	if _, err := Discover(t.Context(), m); err == nil {
		t.Fatal("missing explicit config should report an error")
	}
	contents := `
[templates.editor]
output_path=["./relative.css","~/user.css"]
[templates.single]
output_path="/absolute.css"
[templates.disabled]
enabled=false
output_path="unused.css"
[templates.empty]
input_path="input.css"
`
	if err := os.WriteFile(config, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	found, err := Discover(t.Context(), m)
	if err != nil || len(found) != 3 {
		t.Fatalf("found %v, error %v", found, err)
	}
	for i, path := range []string{filepath.Join(filepath.Dir(config), "relative.css"), filepath.Join(home, "user.css"), "/absolute.css"} {
		if !found[i].Matches(nil, filepath.Dir(path), []string{filepath.Base(path)}) {
			t.Errorf("missing match for %s", path)
		}
	}
	for _, bad := range []string{"17", `["valid",17]`} {
		if err := os.WriteFile(config, []byte("[templates.invalid]\noutput_path="+bad), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Discover(t.Context(), m); err == nil {
			t.Errorf("accepted invalid path %s", bad)
		}
	}
}
