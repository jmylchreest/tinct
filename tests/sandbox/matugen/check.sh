#!/bin/sh
# Run inside the isolated container. All app configuration lives on tmpfs.
set -eu
export HOME=/tmp/home XDG_CONFIG_HOME=/tmp/home/.config
mkdir -p "$XDG_CONFIG_HOME/luciole" "$XDG_CONFIG_HOME/matugen" /tmp/outside-config
cd /tmp/outside-config
touch "$XDG_CONFIG_HOME/luciole/config.toml"

matugen --version
tinct generate --skip-managed all -i image -p /fixture.jpg -o luciole
palette="$XDG_CONFIG_HOME/luciole/colors.toml"
test -s "$palette"
cp "$palette" /tmp/tinct-palette

# Merely having Matugen installed does not establish a managed destination.
test ! -e "$XDG_CONFIG_HOME/matugen/config.toml"
config="$XDG_CONFIG_HOME/matugen/config.toml"
printf '%s\n' 'primary = "{{colors.primary.default.hex}}"' > "$XDG_CONFIG_HOME/matugen/input"
cat > "$config" <<'CONFIG'
[config]
version_check = false

[templates.kitty]
input_path = "./input"
output_path = "./preview/kitty.conf"

[templates.include_only]
input_path = "./input"
CONFIG
matugen color hex '#557799' -c "$config"
preview="$XDG_CONFIG_HOME/matugen/preview/kitty.conf"
grep -Eq '^primary = "#[0-9a-fA-F]{6}"$' "$preview"
cmp "$palette" /tmp/tinct-palette
test ! -e "$XDG_CONFIG_HOME/kitty"

# An arbitrary template ID can target precisely the file Tinct just generated.
cat >> "$config" <<'CONFIG'

[templates.my_colours]
input_path = "./input"
output_path = ["./preview/duplicate.conf", "~/.config/luciole/colors.toml"]
CONFIG
matugen color hex '#557799' -c "$config"
cmp "$palette" "$preview"
if cmp -s "$palette" /tmp/tinct-palette; then
    echo 'Expected Matugen to replace the live test palette' >&2
    exit 1
fi
echo 'Verified separate preview and shared live palette with real Tinct and Matugen.'

tinct generate -i image -p /fixture.jpg -o luciole --skip-managed all >/tmp/report 2>&1
grep -E 'Skipped +luciole +Matugen manages template my_colours' /tmp/report
cmp "$palette" "$preview"
tinct generate -i image -p /fixture.jpg -o luciole --force >/tmp/report 2>&1
grep -E 'Continuing +luciole +Matugen manages template my_colours' /tmp/report
cmp "$palette" /tmp/tinct-palette
