---
title: opencode
sidebar_position: 5

plugin:
  type: output
  name: opencode
  category: editors
  source: external
  app: OpenCode
  app_url: https://opencode.ai
  version: 0.2.0
  protocol_version: 0.3.0
  repository: https://github.com/jmylchreest/tinct
  install: tinct plugins install opencode
  requires: []
  optional: []
  pattern: single-file
  default_output_dir: ~/.config/opencode/themes
  generated_files: [tinct.json, tinct-desktop.json]
  reload:
    method: none
    user_action_required: true
---

# opencode

Generates theme files for [OpenCode](https://opencode.ai), the AI-assisted coding agent. The plugin maps tinct's semantic palette onto OpenCode's theme tokens (UI, syntax highlighting, diff colours, markdown rendering) and writes the format each installed client reads:

- **Terminal, V1** (`tinct.json`, plus an alternate file in dual-theme mode): the `defs` and `theme` token table.
- **Terminal, V2** (`tinct.json`): the `base` token tree with `light` and `dark` hue palettes, in a single file.
- **Desktop** (`tinct-desktop.json`): the Desktop app's own theme document, with a light and a dark variant.

OpenCode lists installed themes by directory, so the files appear in the theme pickers as soon as they are written.

## Installation

### Via the official plugin repository

```bash
tinct plugins install opencode
```

### Build from source

```bash
cd contrib/plugins/output/opencode
go build -ldflags "-X main.Version=0.2.0" -o tinct-plugin-opencode
install -m 0755 tinct-plugin-opencode ~/.local/bin/
```

### Verify

```bash
which tinct-plugin-opencode
tinct-plugin-opencode --plugin-info | jq .
```

The plugin uses tinct's go-plugin RPC protocol and is discovered automatically once it's on `$PATH`.

## Quick start

```bash
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o opencode
```

## Generated files

| File | Written when | Role |
|------|--------------|------|
| `tinct.json` | always | Terminal theme in the detected format (V1 or V2) |
| `tinct-dark.json` or `tinct-light.json` | V1 and dual-theme mode | The alternate appearance, as a separate V1 theme |
| `tinct-desktop.json` | the Desktop app is installed | Desktop theme with a light and a dark variant |

In V2 the primary and alternate palettes share one `tinct.json`, so no alternate file is written.

The plugin auto-detects OpenCode's config directory at both `$XDG_CONFIG_HOME/opencode` and `~/.config/opencode`, writing to whichever exists. If both exist, both get the theme.

If the Desktop Flatpak (`ai.opencode.opencode` on Flathub) is installed, the themes are also written to `~/.var/app/ai.opencode.opencode/config/opencode/themes`. Flatpak points the sandbox's `XDG_CONFIG_HOME` there, so the app cannot see the native directory.

The plugin only writes files; it never deletes them. After switching formats, remove the files the new format no longer writes (for example `tinct-dark.json` and `tinct-light.json` once you are on V2), or the clients keep listing them. Run with `--verbose` to see which leftovers were found.

## Integration

**No manual configuration required to make the theme available.** OpenCode scans `~/.config/opencode/themes/` on startup and lists installed themes by filename. Generating the theme is enough to make it appear in the theme pickers.

### Terminal

Run `/theme` (V1) or `/themes` (V2) and select **tinct**, or set it in the config file for your version.

V1, in `~/.config/opencode/opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "theme": "tinct"
}
```

V2, in `~/.config/opencode/cli.json`:

```json
{
  "$schema": "https://opencode.ai/v2/cli.json",
  "theme": {
    "name": "tinct"
  }
}
```

### Desktop

Open **Settings > Appearance** and select **Tinct**. The Desktop app reads `tinct-desktop.json` from the same themes directory and ignores the terminal formats, so both files can sit side by side.

## Formats and detection

The plugin asks the installed clients what they can read and writes only that.

| Flag | Default | Values |
|------|---------|--------|
| `--opencode.format` | `auto` | `auto`, `v1` or `v2` for the terminal theme format |
| `--opencode.desktop` | `auto` | `auto`, `on` or `off` for the Desktop theme |
| `--opencode.output-dir` | auto-detected | Output directory |

With `auto`, the terminal format comes from `opencode --version`: major version 2 or newer writes V2, anything older writes V1. If no client answers, the plugin writes V1, because V2 clients still convert V1 themes while V1 clients cannot read V2 at all. The Desktop file is written when the Desktop app is installed, natively or as the Flatpak.

The V2 and Desktop themes are derived from the V1 template output, so a custom template changes every format at once. The V2 conversion reproduces the migration the terminal client applies to a V1 theme by default (its `new-designs` mapping, which stays on unless `experimental["new-designs"]` is set to `false` in `cli.json`), so a native V2 theme renders the same colours the client derives from the V1 file. The `opencode mini` interface migrates V1 themes with an older mapping and reads the V2 file as written, so its colours differ from the V1 file's.

The Desktop app requires both a light and a dark variant. In dual-theme mode each variant comes from its own palette. With a single palette, the opposite variant is derived by swapping the background and ink, which is a stand-in rather than a designed theme.

Each variant carries both `seeds` and `palette`. Current Desktop versions use the palette and ignore the seeds, which keeps tinct's own background and ink; the seeds remain for older versions that do not know the palette field.

## Reload behaviour

### Automatic

None. OpenCode does not currently support theme hot-reload. After regenerating the theme, the file on disk is up to date but a running OpenCode session will keep using the previously loaded copy. See the [upstream feature request](https://github.com/anomalyco/opencode/issues/815).

### Manual fallback

Re-select the theme in OpenCode to pick up changes:

```
/theme
```

then choose **tinct** again. Or restart OpenCode.

**Tip:** If you also theme your terminal with tinct, set OpenCode's theme to `system` (built-in) instead — it adapts to your terminal's ANSI colours in real time, so terminal regenerations propagate automatically.

The Desktop app rescans the themes directory when you open Settings > Appearance or the theme picker, so a regenerated `tinct-desktop.json` is picked up without a restart.

## Uninstall / revert

1. **Remove the config line** from `~/.config/opencode/opencode.json` (V1) or `~/.config/opencode/cli.json` (V2) if you set the theme there. OpenCode falls back to its default theme.

2. **Delete the generated file(s)**:

   ```bash
   rm ~/.config/opencode/themes/tinct.json
   rm -f ~/.config/opencode/themes/tinct-dark.json ~/.config/opencode/themes/tinct-light.json
   rm -f ~/.config/opencode/themes/tinct-desktop.json
   ```

3. **Reload to drop the theme**: restart OpenCode, or use `/theme` (V1) or `/themes` (V2) to select a different theme.

4. **External state**: this plugin only writes to `~/.config/opencode/themes/`. To also remove the plugin binary:

   ```bash
   tinct plugins delete opencode
   # or, for a source build:
   rm ~/.local/bin/tinct-plugin-opencode
   ```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--opencode.output-dir` | auto-detected (`~/.config/opencode/themes`) | Override the output directory |
| `--opencode.format` | `auto` | Terminal theme format: `auto`, `v1` or `v2` |
| `--opencode.desktop` | `auto` | Write the Desktop theme: `auto`, `on` or `off` |

## Colour role mapping

OpenCode's V1 theme uses a `defs` section for reusable colour references and a `theme` section that maps UI tokens to those defs. The V2 theme derives its hue scales and token tree from the same tokens, and the Desktop theme maps the background, text, primary, accent, semantic and diff colours onto its own variant fields.

### Colour definitions (`defs`)

| Definition | Tinct role |
|---|---|
| `background` | `background` |
| `foreground` | `foreground` |
| `surface` | `surface` |
| `accent1`–`accent4` | `accent1`–`accent4` |
| `danger` | `danger` |
| `warning` | `warning` |
| `success` | `success` |
| `info` | `info` |

### UI tokens

| OpenCode token | Tinct role |
|---|---|
| `primary` | `accent1` |
| `secondary` | `accent2` |
| `accent` | `accent3` |
| `error` | `danger` |
| `warning` | `warning` |
| `success` | `success` |
| `info` | `info` |
| `text` | `foreground` |
| `textMuted` | `foregroundMuted` |
| `background` | `background` |
| `backgroundPanel` | `surfaceContainerLow` |
| `backgroundElement` | `surfaceContainer` |
| `border` | `outline` |
| `borderActive` | `accent1` |
| `borderSubtle` | `outlineVariant` |

### Diff colours

| OpenCode token | Tinct role |
|---|---|
| `diffAdded` | `success` |
| `diffRemoved` | `danger` |
| `diffContext` | `onSurfaceVariant` |
| `diffHunkHeader` | `accent2` |
| `diffAddedBg` | `success` @ 15% alpha |
| `diffRemovedBg` | `danger` @ 15% alpha |

### Markdown rendering

| OpenCode token | Tinct role |
|---|---|
| `markdownHeading` | `accent1` |
| `markdownLink` | `accent2` |
| `markdownCode` | `success` |
| `markdownEmph` | `accent4` |
| `markdownStrong` | `accent1` |

### Syntax highlighting

| OpenCode token | Tinct role |
|---|---|
| `syntaxComment` | `foregroundMuted` |
| `syntaxKeyword` | `accent4` |
| `syntaxFunction` | `accent1` |
| `syntaxString` | `success` |
| `syntaxNumber` | `accent3` |
| `syntaxType` | `accent2` |
| `syntaxVariable` | `foreground` |
| `syntaxOperator` | `onSurface` |
| `syntaxPunctuation` | `onSurfaceVariant` |

## Customising the template

```bash
mkdir -p ~/.config/tinct/templates/opencode
cp templates/theme.json.tmpl ~/.config/tinct/templates/opencode/
$EDITOR ~/.config/tinct/templates/opencode/theme.json.tmpl
```

Tinct prefers your version over the embedded default. See the [templating reference](https://jmylchreest.github.io/tinct/docs/templating) for available functions.

The V2 and Desktop themes are generated from this template's output, so your changes apply to every format. Keep the tokens the V2 conversion reads: `primary`, `error`, `success`, `warning`, `info`, `border`, `borderActive`, the `diff*`, `syntax*` and `markdown*` tokens, and the background, panel, element, text and muted text colours. A missing token fails the run with a list of what to add.

## Troubleshooting

### Plugin not found by tinct

```bash
which tinct-plugin-opencode
tinct plugins list | grep opencode
```

If the binary isn't on `$PATH`, either reinstall via `tinct plugins install opencode` or symlink the source build into `~/.local/bin/`.

### Theme not appearing in the terminal theme picker

```bash
ls -l ~/.config/opencode/themes/tinct.json
jq . ~/.config/opencode/themes/tinct.json | head
```

If the file exists and is valid JSON, restart OpenCode — the theme list is scanned at startup. If the file is missing, the plugin was skipped: this usually means tinct couldn't find an OpenCode config directory. Run with `--verbose` to see the detection log:

```bash
tinct generate -i image -p ~/wallpaper.jpg -o opencode --verbose
```

### Theme not appearing in the Desktop app

```bash
ls -l ~/.config/opencode/themes/tinct-desktop.json
jq '.light, .dark' ~/.config/opencode/themes/tinct-desktop.json
```

The Desktop app reads only `tinct-desktop.json`, ignores the terminal themes, and requires both a light and a dark variant. If the file is missing, the app was not detected: force it with `--opencode.desktop=on`.

### JSON parse errors in OpenCode

Validate the generated file:

```bash
jq . ~/.config/opencode/themes/tinct.json
```

A template syntax error from a custom override is the usual cause. Remove or fix the override; if you didn't customise the template, file an issue with the verbose output.

## Related plugins

- [neovim](../../../../internal/plugin/output/neovim/README.md) — Neovim colourscheme.
- [ghostty](../../../../internal/plugin/output/ghostty/README.md) — terminal theme that pairs well with OpenCode's `system` theme.
