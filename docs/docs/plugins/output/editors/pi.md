---
title: pi
sidebar_position: 6
plugin:
  type: output
  name: pi
  category: editors
  source: external
  app: Pi
  app_url: 'https://pi.dev/'
  version: 0.1.0
  protocol_version: 0.3.0
  repository: 'https://github.com/jmylchreest/tinct'
  install: tinct plugins install pi
  requires: []
  optional: []
  pattern: single-file
  default_output_dir: ~/.pi/agent/themes
  generated_files:
    - tinct.json
  reload:
    method: watch
    user_action_required: false
---

# pi

Generate a user theme for the [Pi coding agent](https://pi.dev/) and its HTML exports.

## Quick start

```bash
tinct plugins install pi
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o pi
```

In Pi, open `/settings` and select **tinct** as the theme. If the new theme is missing, run `/reload` first. Pi watches the active user theme and picks up later writes automatically. Tinct leaves your settings alone.

## Generated files

Tinct writes `~/.pi/agent/themes/tinct.json`. The file uses the active palette for messages, tool results, Markdown, syntax highlighting, diffs, thinking levels and HTML export backgrounds. Pi uses your terminal's background for the main conversation. Generate a matching terminal theme alongside Pi, for example with `-o pi,kitty`.

If you set `PI_CODING_AGENT_DIR`, the file goes in its `themes` directory. Tinct checks for the `pi` executable or the agent directory before writing to the default location.

## Flags

Use `--pi.output-dir` to export a theme without installing Pi, or to target a different themes directory. Pi automatically watches only the active user theme in its agent directory.

## Customisation

Run `tinct plugins templates dump -o pi -l ~/.config/tinct/templates` to customise the template. Keep the theme name and filename in sync so [Pi can reload the theme](https://pi.dev/docs/latest/themes). Pi checks the keys against its [theme schema](https://pi.dev/schemas/theme.schema.json).
