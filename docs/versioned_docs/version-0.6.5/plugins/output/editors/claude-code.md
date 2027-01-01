---
title: claude-code
sidebar_position: 6
plugin:
  type: output
  name: claude-code
  category: editors
  source: external
  app: Claude Code
  app_url: 'https://code.claude.com/docs/en/terminal-config'
  version: 0.1.0
  protocol_version: 0.3.0
  repository: 'https://github.com/jmylchreest/tinct'
  install: tinct plugins install claude-code
  requires: []
  optional: []
  pattern: single-file
  default_output_dir: ~/.claude/themes
  generated_files:
    - tinct.json
  reload:
    method: watch
    user_action_required: false
---

# claude-code

Generate a custom theme for [Claude Code](https://code.claude.com/docs/en/terminal-config#create-a-custom-theme) using the active Tinct palette.

## Quick start

```bash
tinct plugins install claude-code
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o claude-code
```

Open `/theme` in Claude Code and select **Tinct**. If the first custom theme does not appear, restart Claude Code once. Subsequent writes update the active theme automatically.

## Generated files

The plugin writes `~/.claude/themes/tinct.json` or uses the `themes` directory under `CLAUDE_CONFIG_DIR` when set. It leaves your settings and terminal background unchanged.

The theme starts from the matching dark or light preset and overrides text, prompt and mode accents, message backgrounds, status colours and the usage meter. Diff backgrounds blend success and danger colours into the palette background. Word highlights use a stronger tint than whole lines.

## Flags

Use `--claude-code.output-dir` to export the file elsewhere, including on machines without Claude Code. The default location requires the `claude` executable or its configuration directory.

## Customisation

Run `tinct plugins templates dump -o claude-code -l ~/.config/tinct/templates` and edit `~/.config/tinct/templates/claude-code/templates/tinct.json.tmpl`. Regenerate the theme to apply your edits.
