---
sidebar_position: 4
---

# tinct recolour

Keep the composition of one wallpaper and take the colours from another.
Rendering runs locally. The original stays untouched.

```bash
tinct extract -i image -p sunset.jpg | tinct recolour mountains.png
```

The left side can use any installed input plugin. The right side prints
the absolute path of the result. To keep a copy outside the cache, use
`-o evening.png` with a new filename.

Both spellings work everywhere: `tinct recolor`, `--recolor` on `generate`,
`recolor.` keys in a text palette, a `recolor` object in JSON and a
`[recolor]` table in `tinct.toml`. Setting both spellings in one place is
an error.

## Choose a wallpaper and palette

```bash
# Use a saved palette on a specific wallpaper
tinct recolour mountains.png --palette nord.txt --strength 0.7

# Print two paths, primary first and the opposite appearance second
tinct extract -i image -p sunset.jpg -f json | tinct recolour mountains.png --both

# Use the last local wallpaper saved by a successful tinct generate
tinct extract -i file --file.path nord.txt | tinct recolour

# Select the light edition using the last saved theme in an interactive shell
tinct recolour mountains.png --theme light
```

Omitting the image uses Tinct's last local master. Tinct records it and the
last generated palette in `$XDG_DATA_HOME/tinct/wallpaper.json` (normally
`~/.local/share/tinct/wallpaper.json`). It cannot see changes made by other
wallpaper tools. Pass an explicit image if the file moved or you changed
the desktop separately. Repeated runs start from the master.

`--palette FILE` takes priority over stdin. With no file, a pipe supplies
the palette and an interactive terminal uses the last saved theme.
`--palette -` explicitly reads stdin. Empty pipes and invalid settings fail
with a nonzero exit status. Keep stderr separate from stdout. The command
doesn't change your desktop. To apply a result with awww, for example, run
`wallpaper=$(tinct recolour --palette nord.txt) && awww img "$wallpaper"`.

## Write a palette by hand

```bash
tinct recolour mountains.png <<'PALETTE'
# Moonlight
background=#181825
foreground=#cdd6f4
accent1=#89b4fa
accent2=#cba6f7
colour1=#f5c2e7

recolour.tuning=adaptive
recolour.strength=0.7
recolour.shadow=off
PALETTE
```

Send one UTF-8 [palette](./extract.md#output-formats) through EOF. Text
accepts one colour per line, optional whitespace around `=`, blank lines
and whole-line comments. Use three or six hex digits. After `=` the `#`
is optional. Alone, `#abc` is a comment, so write `abc` or `colour1=#abc`.
The last assignment to a role supplies its hint. Tinct fills missing roles.

JSON accepts a single categorised palette from `extract -f json` or
`generate --save-palette -`. The reader uses `colours.<role>.hex`.
Add an optional top-level `recolour` (or `recolor`) object for rendering settings.

```bash
tinct extract -i image -p sunset.jpg -f json |
  jq '.recolour = {"contrast": 0, "shadow": "off"}' |
  tinct recolour mountains.png
```

## Control the render

Use these flags on `recolour` (or `recolor`) and on `generate --recolour`
(or `--recolor`). In text input use `recolour.background_cleanup` or
`recolor.background_cleanup` for `--background-cleanup`. In JSON and TOML
use `background_cleanup`. Numeric levels range from 0 to 1. In JSON and TOML,
`shadow` also accepts `false` as a synonym for `off`.

| Flag | Effect |
| --- | --- |
| `--tuning` | `auto` (default) selects `adaptive` or `selective`. Force either strategy or use `manual` for full strength with other effects off. |
| `--strength` | Blend colour correction. Zero returns the original file and skips all effects, including trimming. |
| `--contrast` | Restore local contrast around dark strokes. |
| `--background-role` | Use `background` (default), `foreground` or `accent1` through `accent4` as the ground colour. |
| `--background-cleanup` | Blend the connected exterior towards the ground colour. |
| `--shadow` | Omit to inherit. `off` disables shadow correction, 0 flattens shadows and 1 retains the detected light loss. |
| `--interior` | Protect enclosed details by blending them towards the original. |
| `--edge-trim` | `off` (default), `auto` to clean edge marks without resizing, or a whole number of pixels to crop from each side. |
| `--save-masks=false` | Compute masks in memory without saving them. Cached editions still have a PNG and JSON sidecar. |

`--scope all` processes the whole image. For an illustration with a flat
margin, try `--scope exterior` to replace only the edge-connected background
at full strength, or `--scope interior` to preserve that background and
skip automatic edge cleanup. `--scope none` returns the original.
Masks follow colour and connectivity. A gap in a frame can let the outside
colour reach the centre. For photographs, start with `all` and a low strength.

## Generate matching desktop themes

```bash
tinct generate -i image -p mountains.png --recolour -o all
tinct generate -i file --file.path nord.txt --wallpaper mountains.png --recolour -o all
```

Dual-theme outputs receive separate primary and alternate wallpaper paths.
Single-theme outputs and wallpaper hooks receive the primary path.
For an AI wallpaper, supply a palette file or pipe one into `--ai.palette -`.

```bash
tinct extract -i image -p sunset.jpg |
  tinct generate -i google-genai --ai.prompt "A moonlit lake" --ai.palette - -o all
```

This adds named colours to the prompt, keeps the supplied palette for the
desktop and enables local recolouring. Use `--recolour=false` to skip the
local pass. The AI input requires credentials and may incur charges.
To try new colours offline, reuse the image with `tinct recolour`.

## Defaults and storage

Optional settings in `~/.config/tinct/tinct.toml` apply to both commands.
The `enabled` switch opts ordinary `generate` runs into recolouring.
`[recolor]` is accepted as the US spelling of the tables below; set only
one of the two.

```toml
[recolour]
enabled = false
save_masks = true
tuning = "auto"
edge_trim = "off"

[recolour.dark]
strength = 0.75
contrast = 0.4

[recolour.light]
strength = 0.6
shadow = "off"
```

CLI flags override palette settings, then appearance-specific settings,
then shared defaults. Explicit zero overrides the tuner. Use `-v` to
inspect the tuning decision or cache hit.

By default, `$XDG_CACHE_HOME/tinct/recolour` (normally
`~/.cache/tinct/recolour`) holds a directory per source digest. A configured
cache directory takes precedence. The source record describes the extracted
inks, the Colophon release that produced them and mask checksums. Each edition
records its palette and applied settings. An upgrade to Colophon rebuilds masks
and editions instead of reusing older output. Damaged masks can be rebuilt
locally. Keep this directory while desktop configurations refer to its paths.
Images are limited to 16,777,216 pixels.
