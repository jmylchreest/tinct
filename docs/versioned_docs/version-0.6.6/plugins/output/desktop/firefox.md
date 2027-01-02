---
title: firefox
sidebar_position: 20
plugin:
  type: output
  name: firefox
  category: desktop
  source: external
  app: Firefox
  app_url: 'https://www.firefox.com/'
  version: 0.1.0
  protocol_version: 0.3.0
  repository: 'https://github.com/jmylchreest/tinct'
  install: tinct plugins install firefox
  requires: []
  optional: []
  pattern: drop-in
  default_output_dir: ~/.mozilla
  generated_files:
    - tinct/theme.json
    - native-messaging-hosts/io.github.jmylchreest.tinct.json
  reload:
    method: watch
    user_action_required: false
---

# firefox

Match Firefox tabs, toolbars, menus, the sidebar and new tab page to your active Tinct palette.

## Quick start

With the plugin available in the marketplace, run the following commands.

```bash
tinct plugins install firefox
tinct generate -i image -p ~/Pictures/wallpaper.jpg -o firefox
```

Install **Tinct for Firefox** in each Firefox profile you want to theme. Until the signed extension is available, use the temporary installation below. The extension has no settings. Include `firefox` in your usual outputs and Firefox picks up changes automatically.

Use a native desktop installation of Firefox 142 or later on Linux, macOS or FreeBSD. Sandboxed packages such as Snap and Flatpak may block access to the native host.

## Generated files

On Linux and FreeBSD, Tinct writes the palette to `~/.mozilla/tinct/theme.json`. Firefox discovers the plugin through `~/.mozilla/native-messaging-hosts/io.github.jmylchreest.tinct.json`. On macOS the base directory is `~/Library/Application Support/Mozilla` and the registration directory is `NativeMessagingHosts`.

Firefox starts the plugin as a [native messaging host](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_messaging). It sends the current colours and watches the palette directory until Firefox disconnects. If the host is unavailable, the extension retries after a minute. Regenerate after moving the plugin binary so Firefox can find it.

The extension uses the Firefox theme API. It has no access to browsing history or page contents and sends no data to a server.

## Temporary installation

From the repository root, build the plugin at a stable path and register it locally.

```bash
mkdir -p ~/.local/bin
(cd contrib/plugins/output/firefox && go build -o ~/.local/bin/tinct-plugin-firefox .)
tinct plugins add ~/.local/bin/tinct-plugin-firefox --no-copy
tinct generate -i image -p testdata/abstract-swirls.jpg -o firefox
```

Open `about:debugging#/runtime/this-firefox`, choose **Load Temporary Add-on** and select `contrib/plugins/output/firefox/extension/manifest.json`. Generate again with `--theme light` or `--theme dark` to check live updates. Firefox removes temporary extensions on restart.

## Removal

Remove the extension in `about:addons`, remove the two generated files and run `tinct plugins delete firefox`. No Firefox configuration lines need editing.
