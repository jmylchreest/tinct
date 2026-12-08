---
title: luciole
sidebar_position: 5

plugin:
  type: output
  name: luciole
  category: desktop
  source: builtin
  app: Luciole
  app_url: https://docs.noctalia.dev/luciole/
  requires: []
  optional: []
  pattern: single-file
  default_output_dir: ~/.config/luciole
  generated_files: [colors.toml]
  reload:
    method: none
    user_action_required: false
---

# luciole

Generate a palette for the standalone Luciole file manager.

```bash
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o luciole
```

Preflight accepts either the installed `luciole` executable or `$XDG_CONFIG_HOME/luciole/config.toml` (normally `~/.config/luciole/config.toml`).

The plugin writes `colors.toml` alongside the config by default. Use `--luciole.output-dir` to redirect the palette. Automatic mode uses the primary palette, and dual-theme generation also supplies the opposite variant. Luciole reloads colour changes in open windows. When the running Noctalia Shell reports that its built-in Luciole template is enabled, Tinct skips the default destination and reports why. An export to a separate directory still runs.
