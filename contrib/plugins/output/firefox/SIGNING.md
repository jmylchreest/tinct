# Publishing Tinct for Firefox

## Firefox-only revisions

Start on an up-to-date main branch with a clean checkout and all release tags. Commit your fixes first. To resubmit the current add-on for review, run the following command from the repository root.

```sh
make release-firefox NOTES="Explain the change requested by the reviewer"
```

The target commits the fourth version component and creates a local annotated tag such as `firefox-v0.6.6.1`. It also works without a code change. The next revision is `0.6.6.2`. The checked-in manifest and tags track submissions, including versions still under review. If you upload a different version manually, reconcile the manifest and tags before releasing again.

**Notes are optional and public.** The tag message supplies the reviewer notes. Keep private correspondence and credentials out of it.

Inspect the commit, then use the atomic push command printed by Make. Pushing the tag starts the Firefox workflow. This creates no Tinct release.

## Tinct releases

Use `make bump`, `make bump-minor` or `make bump-major` as usual. Push the release commit and tag together. Changes to the extension directory or root licence since the last tagged package reset the Firefox version to the new Tinct version. For example, a host-only release of Tinct 0.6.7 leaves Firefox at 0.6.6.2. A change to the extension in Tinct 0.6.8 produces Firefox 0.6.8.

## GitHub Actions

The release workflow calls `firefox.yml` after the stable release job succeeds. It checks that the tag matches the manifest and the published release includes a Firefox host. Version 0.6.6 was submitted manually and is skipped. Firefox revision tags trigger the same workflow independently.

The workflow includes the MIT licence in the ZIP and runs Mozilla’s linter. Pull requests stop after validation. [Publish Firefox Add-on](https://github.com/wdzeng/firefox-addon) submits updates to the existing listing with the repository secrets `AMO_JWT_ISSUER` and `AMO_JWT_SECRET`. Keep the Gecko ID stable so Firefox can connect to the native host.

## Retry or resubmit

Check the [Developer Hub](https://addons.mozilla.org/developers/) after a failure. If Mozilla has no record of the upload, rerun the failed job or dispatch the workflow for the same tag, for example `gh workflow run firefox.yml --ref firefox-v0.6.6.1`. A submission awaiting review needs no retry. If Mozilla asks for a revised package, commit the correction and run `make release-firefox` again.

## Suggested listing

Match Firefox to the colours of your wallpaper with Tinct. The extension updates the tabs, toolbar, sidebar, menus and new tab page whenever Tinct generates a Firefox palette. Requires Tinct and its Firefox output plugin on Linux, macOS or FreeBSD. Install both and generate a palette before installing this add-on. No account or settings are needed to use the extension.

## Reviewer notes

The native messaging permission connects to the local Tinct Firefox plugin. The extension receives colours and a light or dark appearance. It sends no messages to the host. The theme permission applies the palette. The alarms permission retries a disconnected host after one minute. There are no site permissions, network requests, analytics or remote scripts.

To test, install the native plugin and run `tinct generate -i image -p /path/to/image.jpg -o firefox --theme dark` with a local image. Install the extension, then repeat with `--theme light` and observe the toolbar change without restarting Firefox. The plugin registers itself on generation and Firefox manages its lifetime.
