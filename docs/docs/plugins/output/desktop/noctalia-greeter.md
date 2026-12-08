---
title: noctalia-greeter
sidebar_position: 5

plugin:
  type: output
  name: noctalia-greeter
  category: desktop
  source: builtin
  app: Noctalia Greeter
  app_url: https://docs.noctalia.dev/greeter/
  requires: []
  optional: []
  pattern: single-file
  default_output_dir: ~/.config/tinct/noctalia-greeter
  generated_files: [tinct-greeter.toml]
  reload:
    method: none
    user_action_required: true
---

# noctalia-greeter

Generate a declarative appearance for Noctalia Greeter, including all 16 required palette colours.

```bash
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o noctalia-greeter
```

**Noctalia Settings → Lock Screen → Greeter → Auto-Sync Greeter** controls whether the shell copies its appearance to the login screen. Turn it **off** for `-o noctalia-greeter`. While it is **on**, the standalone plugin skips generation and the shell may request authorization when it syncs. **Sync App Color Scheme** is a separate preference and can stay enabled.

Tinct stages `tinct-greeter.toml` under `$XDG_CONFIG_HOME/tinct/noctalia-greeter` (normally `~/.config/tinct/noctalia-greeter`). Merge its appearance keys and palette into the greeter's declarative `/var/lib/noctalia-greeter/greeter.toml` using your existing deployment process. Preserve any other appearance keys and tables. The greeter reads the resulting Synced scheme at login. A deployed declarative palette takes precedence over synced colours. Remove that palette if you later switch to shell-managed sync. [Upstream configuration](https://docs.noctalia.dev/greeter/configuration/)

Use `--noctalia-greeter.output-dir DIR` to stage elsewhere, including on a machine without the greeter installed. With the shell offline the output works independently.
