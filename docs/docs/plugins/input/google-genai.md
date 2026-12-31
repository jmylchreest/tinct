---
title: google-genai
sidebar_position: 6
plugin:
  type: input
  name: google-genai
  source: builtin
  source_type: api
  description: Generate images with Google Gemini or Imagen and extract colours
  service: Google Gemini
  service_url: 'https://ai.google.dev/'
  requires: []
  optional: []
  requires_network: true
  requires_credentials:
    - GOOGLE_API_KEY
  produces_wallpaper: true
---

# google-genai

Generates an image with Google's Gemini and Imagen models, then extracts a colour palette from the result via k-means. The generated image is cached locally and exported as a wallpaper, so the same `tinct generate …` invocation produces both the palette and the wallpaper for output plugins like `hyprpaper`, `awww`, and `wbg`.

## Installation

Built into tinct — nothing to install separately.

## Quick start

```bash
export GOOGLE_API_KEY="…"
tinct generate -i google-genai \
  --ai.prompt "sunset over rolling tuscan hills" \
  -o hyprland,hyprpaper,kitty
```

The first run generates and caches the image; subsequent runs with the same prompt + model reuse the cached file unless you pass `--cache-overwrite`.

## Configuration / credentials

Create a Google API key in [Google AI Studio](https://aistudio.google.com/apikey) and export it.

```bash
export GOOGLE_API_KEY="…"
```

Rather than pasting the key into every shell session, pull it from a secret manager:

```bash
# GNOME Keyring / libsecret
export GOOGLE_API_KEY=$(secret-tool lookup service google-genai)

# Bitwarden CLI
export GOOGLE_API_KEY=$(bw get password google-genai)

# KDE Wallet
export GOOGLE_API_KEY=$(kwallet-query -r google-genai kdewallet)

# pass (password-store)
export GOOGLE_API_KEY=$(pass show google-genai)
```

Generated images are cached under `~/.cache/tinct/generated/google-genai/`. Each file is keyed by a hash of the prompt and model, so re-running the same prompt is free.

### Available models

| Model | Notes |
|-------|-------|
| `gemini-nano-banana-3` | **Default.** [Nano Banana 3](https://ai.google.dev/gemini-api/docs/image-generation) |
| `gemini-nano-banana-2.1` | Previous default. Pin this ID to keep using 2.1 and its cached images. |
| `gemini-3.1-flash-lite-image` | Nano Banana 2 Lite for faster, lower-cost generation |
| `gemini-3.1-flash-image` | Nano Banana 2 |
| `gemini-3-pro-image` | Nano Banana Pro |
| `gemini-2.5-flash-image` | Original Nano Banana (legacy) |
| `gemini-3-pro-image-preview`, `nano-banana-pro-preview` | Pro preview aliases |
| `gemini-3.1-flash-image-preview` | Nano Banana 2 preview |
| `imagen-4.0-ultra-generate-001` | Imagen 4 Ultra — _deprecated, earliest shutdown 2026-08-17_ |
| `imagen-4.0-generate-001` | Imagen 4 — _deprecated, earliest shutdown 2026-08-17_ |
| `imagen-4.0-fast-generate-001` | Imagen 4 Fast — _deprecated, earliest shutdown 2026-08-17_ |
| `imagen-3.0-generate-002` | Imagen 3 — _retired; shutdown date was 2025-11-10, calls may already fail_ |

The Imagen family is deprecated; Google recommends migrating to `gemini-3.1-flash-image`. Selecting one of these models prints a migration warning to stderr. The dates above are Google's [published shutdown dates](https://ai.google.dev/gemini-api/docs/deprecations), which are the *earliest possible* retirement dates rather than firm ones — a model may keep working past them. Run `tinct generate -i google-genai --ai.list-models` to print this list (works offline; no API key needed). Pricing is approximate — see the [Gemini API pricing page](https://ai.google.dev/gemini-api/docs/pricing).

## Flags

### Shared AI flags

| Flag | Default | Description |
|------|---------|-------------|
| `--ai.params` | _(none)_ | JSON request-body overrides; see Custom API parameters below |
| `--ai.prompt` | _(required)_ | Text description of the image to generate |
| `--ai.model` | `auto` | Model ID; `auto` resolves to `gemini-nano-banana-3` |
| `--ai.list-models` | `false` | List available models and exit |
| `--ai.no-extended-prompt` | `false` | Disable tinct's automatic wallpaper-orientation prompt enhancement |
| `--ai.no-negative-prompt` | `false` | Disable the default negative prompt |
| `--ai.negative-prompt` | _(none)_ | Custom negative prompt |

### Plugin-specific flags

| Flag | Default | Description |
|------|---------|-------------|
| `--googlegenai.backend` | `gemini-api` | Backend: `gemini-api` or `vertex-ai` |
| `--googlegenai.image-size` | `2K` | `1K` or `2K` — applies only to Imagen Standard/Ultra |

### Shared image flags

| Flag | Default | Description |
|------|---------|-------------|
| `--count` | `32` | Number of colours to extract |
| `--aspect-ratio` | `16:9` | `1:1`, `3:4`, `4:3`, `9:16`, `16:9`, `21:9` |
| `--cache` | `true` | Cache generated images |
| `--cache-dir` | `~/.cache/tinct/generated` | Override cache root |
| `--cache-filename` | _(prompt hash)_ | Override cached filename |
| `--cache-overwrite` | `false` | Re-generate even if a cache hit exists |
| `--extract-ambience` | `false` | Also sample edge/corner colours for ambient lighting |
| `--regions` | `8` | Edge region count (4, 8, 12, 16) |
| `--sample-percent` | `10` | Percent of each edge to sample |
| `--sample-method` | `average` | `average` or `dominant` |
| `--seed-mode` | `content` | Seed mode for k-means extraction |
| `--seed-value` | `0` | Seed value when `--seed-mode=manual` |
| `--trim-letterbox` | `true` | Trim solid letterbox borders baked into the generated image, then restore the requested aspect (`--trim-letterbox=false` to disable) |

## Output

A raw palette of `--count` colours (default 32) extracted from the generated image via k-means. Theme type is inferred from average luminance.

This plugin **provides a wallpaper**: the cached generated image is exported as `.WallpaperPath`, so wallpaper-aware output plugins install it automatically. With `--cache=false` a temporary file is used and `.WallpaperPath` still points at it for the duration of the run.

## Costs & rate limits

Check [Google pricing](https://ai.google.dev/gemini-api/docs/pricing) and your project quota before generating images. Model access, charges and rate limits vary by project and resolution.

## Troubleshooting

### `GOOGLE_API_KEY environment variable is required`

Export the variable in the same shell where you run `tinct`. Get a key at https://aistudio.google.com/apikey.

### `--ai.prompt is required`

Validation requires a prompt unless `--ai.list-models` is set. Even one word works; richer prompts produce richer palettes.

### `failed to generate image: …`

Common causes: API key lacks Gemini API access, quota exceeded, model name typo, or the prompt triggered Responsible AI filtering. Try `--ai.list-models` to confirm the model ID, then a simpler prompt to rule out filtering.

### Same prompt always returns the same image

Cache hits are intentional. Pass `--cache-overwrite` to force a fresh generation, or change the prompt/model so the cache key changes.

### Wallpaper-aware output plugins didn't install the image

Confirm `--cache` is enabled (default) so the file persists past the run. If you ran with `--cache=false`, the temp file is gone by the time a downstream tool tries to use it; re-run without that flag.

## Related plugins

- [`openrouter`](./openrouter.md) — same idea, but multi-provider via OpenRouter (often includes free image models)
- [`image`](./image.md) — use an existing image instead of generating one

## Custom API parameters

`--ai.params` accepts a JSON object merged recursively into the final provider request body. Explicit values override defaults; arrays and `null` replace their defaults. Unknown fields are forwarded to the server, and integer precision is preserved. For example:

```bash
--ai.params '{"generationConfig":{"imageConfig":{"aspectRatio":"21:9"}}}'
```

Use the backend REST body shape: `generationConfig` for Gemini, or `parameters` / `instances` for Imagen. Overrides run after SDK serialization, so new server fields do not require SDK struct changes.

Automatic cache keys include the parameters, model, prompt controls, aspect ratio, provider settings and letterbox processing. Existing cache entries using the old prompt/model-only hash are not reused. Custom `--cache-filename` values override this naming; use `--cache-overwrite` when changing settings. Metadata records explicit parameters. Credentials and endpoint configuration remain separate.
