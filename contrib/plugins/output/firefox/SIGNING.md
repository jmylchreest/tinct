# Publishing Tinct for Firefox

Use `make bump`, `make bump-minor` or `make bump-major` from the repository root. When the tracked contents of `extension/` have changed since the previous stable tag, the target commits the new Tinct version to the extension manifest before tagging. Push both the release commit and tag. Creating a tag directly skips this step.

Only submit releases that changed the extension. For example, an add-on released with Tinct 0.6.6 stays at 0.6.6 through a host-only 0.6.7 release. If the extension changes for Tinct 0.6.8, submit version 0.6.8. Keep the Gecko ID stable because the native host allows only this extension.

From this directory, use [Mozilla web-ext](https://extensionworkshop.com/documentation/develop/getting-started-with-web-ext/) to validate and package the two source files.

```sh
web-ext lint --source-dir extension
web-ext build --source-dir extension --artifacts-dir ../../../../dist/firefox
```

Sign in to the [AMO Developer Hub](https://addons.mozilla.org/developers/) with two-factor authentication, accept the developer agreement and submit the ZIP. Choose distribution on AMO for a public listing and automatic updates. Choose desktop Firefox only. The ZIP contains the readable source as written, with no bundling or minification. The manifest declares no data collection.

Publish the native plugin first so users and reviewers can install it. Include its release URL and the setup steps from the README with the submission. Add the listing URL to the README once Mozilla approves it.

## Suggested listing

Match Firefox to the colours of your wallpaper with Tinct. The extension updates the tabs, toolbar, sidebar, menus and new tab page whenever Tinct generates a Firefox palette. Requires Tinct and its Firefox output plugin on Linux, macOS or FreeBSD. Install both and generate a palette before installing this add-on. No account or settings are needed to use the extension.

## Reviewer notes

The native messaging permission connects to the local Tinct Firefox plugin. The extension receives colours and a light or dark appearance. It sends no messages to the host. The theme permission applies the palette. The alarms permission retries a disconnected host after one minute. There are no site permissions, network requests, analytics or remote scripts.

To test, install the native plugin and run `tinct generate -i image -p /path/to/image.jpg -o firefox --theme dark` with a local image. Install the extension, then repeat with `--theme light` and observe the toolbar change without restarting Firefox. The plugin registers itself on generation and Firefox manages its lifetime.
