# Tinct

> An extensible colour palette generator and theme manager for unified theming across your entire environment

Generate colour palettes from images, AI, remote themes, or manual specifications. Apply them consistently to terminals, desktop environments, window managers, and external devices.

[![Go Version](https://img.shields.io/badge/Go-1.26.12%2B-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Documentation](https://img.shields.io/badge/docs-jmylchreest.github.io%2Ftinct-blue)](https://jmylchreest.github.io/tinct/)

## Installation

**Arch Linux (AUR):**
```bash
yay -S tinct-bin
```

**From Go:**
```bash
go install github.com/jmylchreest/tinct/cmd/tinct@latest
```

**From source:**
```bash
git clone https://github.com/jmylchreest/tinct.git
cd tinct && go build -o tinct ./cmd/tinct
```

## Using Tinct alongside another theme manager

During generation, Tinct asks the running Noctalia Shell which templates and greeter sync settings are enabled. It also reads Matugen's configured template destinations from `$XDG_CONFIG_HOME/matugen/config.toml` (use `--matugen-config PATH` for another config). Installing Matugen alone has no effect. Discovery failures leave generation available and appear with `--verbose`.

Tinct reports overlaps and continues by default. Add `--skip-managed luciole,noctalia-greeter` to defer those outputs, or `--skip-managed all` for every managed output. The flag can be repeated. Qt's sibling colour schemes can coexist and only produce an advisory. Matugen matches actual file destinations, including arbitrarily named templates. External output plugins can advertise literal destinations using `metadata.default_output_dir` and `metadata.generated_files`, and alternate application IDs using `metadata.theme_targets` in `--plugin-info`.

## Quick start

### From an image

```bash
# Apply theme to all configured applications
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o all
```

### From AI (Google Gemini)

Generate a unique wallpaper and theme from a text prompt:

```bash
# Set your API key (get one at https://aistudio.google.com/apikey)
export GOOGLE_API_KEY="your-api-key"

# Or retrieve it from a secret manager
export GOOGLE_API_KEY=$(secret-tool lookup service google-genai)  # GNOME Keyring
export GOOGLE_API_KEY=$(bw get password google-genai)             # Bitwarden CLI

# Generate a wallpaper and apply the extracted palette
tinct generate -i google-genai --ai.prompt "sunset over rolling hills of tuscany" -o all
```

Direct OpenAI and compatible local image servers are supported with `-i openai` and generic `--ai.params` JSON overrides; see the [OpenAI plugin](internal/plugin/input/openai/README.md). OpenRouter is also supported as an alternative (`-i openrouter`), giving access to multiple AI models. See the [AI generation docs](https://jmylchreest.github.io/tinct/docs/plugins/input/google-genai) for details.

### From a popular theme

```bash
# Catppuccin Mocha
tinct generate -i remote-json \
  --remote-json.url "https://raw.githubusercontent.com/catppuccin/palette/main/palette.json" \
  --remote-json.query "colors.mocha" \
  -o all
```

### Recolour a wallpaper

```bash
tinct extract -i image -p sunset.jpg | tinct recolour mountains.png --both
```

Print the primary and alternate wallpaper paths, or add `--recolour` to
`tinct generate` to pass matching wallpapers to your theme plugins.
The US spelling works too: `tinct recolor` and `--recolor`.
See [recolour](docs/docs/commands/recolour.md) and [palette output and hand-written input](docs/docs/commands/extract.md#output-formats) for shell pipelines and the text and JSON formats.

## Features

- **Multiple input sources** - Images, AI generation (Google Gemini, OpenRouter, MiniMax), remote themes (JSON/CSS), manual specification
- **25+ applications** - Terminals, desktops, window managers, bars, editors
- **Smart categorisation** - Auto-assigns semantic colours with WCAG contrast checking
- **Plugin ecosystem** - Extend with external plugins from repositories or build your own in any language
- **Theme portability** - Save and share complete themes as markdown files

## Supported applications

| Category | Applications |
|----------|-------------|
| Terminals | Alacritty, Foot, Ghostty, Kitty, Konsole, Ptyxis |
| Desktop | GNOME Shell, KDE Plasma, GTK3/4, Libadwaita, Qt5/6, niri |
| Hyprland | Hyprland, Hyprpaper, Hyprlock |
| Bars & Launchers | Waybar, Dunst, SwayNC, SwayOSD, Fuzzel, Walker, Wofi |
| Editors | Neovim, Zellij |

Need more? Install external plugins from the [plugin repository](https://github.com/jmylchreest/tinct-plugins):

```bash
tinct plugins repo add official https://raw.githubusercontent.com/jmylchreest/tinct-plugins/refs/heads/main/repository/repository.json
tinct plugins search
tinct plugins install <plugin-name>
```

## Documentation

Full documentation is available at **[jmylchreest.github.io/tinct](https://jmylchreest.github.io/tinct/)**

- [Getting started](https://jmylchreest.github.io/tinct/docs/quickstart)
- [Plugin reference](https://jmylchreest.github.io/tinct/docs/plugins/overview)
- [Templating guide](https://jmylchreest.github.io/tinct/docs/templating)
- [Plugin development](https://jmylchreest.github.io/tinct/docs/plugin-development)

## Telemetry

Since v0.1.25, tinct collects anonymous usage telemetry to help prioritise plugin development and maintenance. Only basic event data is sent: OS name, app version, plugin names/versions used, and feature flags (theme type, seed mode, backend, dry-run, etc.). No personal information, file paths, prompts, API keys, or colour data is ever collected. Telemetry can be disabled by setting `TINCT_TELEMETRY=off` or `{"enabled": false}` in `~/.local/share/tinct/telemetry.json`. See the [telemetry docs](https://jmylchreest.github.io/tinct/docs/telemetry) for full details.

## Contributing

Contributions welcome! See the [documentation](https://jmylchreest.github.io/tinct/) for development guides.

## License

MIT License - see [LICENSE](LICENSE)

## Application validation

The [sandbox validators](tests/sandbox/README.md) run real SwayNC, Waybar, Fuzzel and Foot instances in isolated headless desktops. GitHub CI checks rendered colours, contrast and OCR alongside the Go tests. Other applications do not yet have visual coverage.
