# Test fixtures

These files pin the plugin's theme conversion to what an OpenCode client
produces, so a change in the port shows up as a test failure instead of a
silent visual drift.

| File | What it is |
|------|------------|
| `v1-dark.json` | V1 theme rendered by the plugin's own template from the dark test palette |
| `v1-light.json` | V1 theme rendered from the light test palette |
| `v2-dark.json` | `v1-dark.json` converted to V2 by the OpenCode 2.6.7 client's default (`new-designs`) migration |
| `v2-light.json` | `v1-light.json` converted to V2 by the OpenCode 2.6.7 client's default (`new-designs`) migration |
| `v2-dual.json` | Both V1 themes combined into one per-mode V1 document, then converted to V2 by the same client |

The V2 files are goldens for `TestConvertV2MatchesClient`. They were produced
by running the client's own V1 to V2 conversion over the V1 inputs, not by this
plugin, so the test fails if the port drifts from the client.

To regenerate them against a newer client, convert `v1-dark.json` and
`v1-light.json` with that client's converter, and build the dual input by
resolving each token in both files and writing `{"light": …, "dark": …}` per
token before converting it.
