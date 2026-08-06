# imag CLI contract (agents)

Compatible CLI: **>= v0.2.3** (see repo root `VERSION` and skill `metadata.imag_cli_min`).

## Flags (high value)

| Flag | Purpose |
|---|---|
| `-format auto\|webp\|avif\|png\|jpeg\|jpg` | Target mode (`auto` = SEO WebP/AVIF; `png`/`jpeg`/`jpg` = classic export) |
| `-to webp\|avif\|png\|jpeg\|jpg` | Legacy force format (same set as `-format` except `auto`) |
| `-input` | File or directory (prefer explicit paths) |
| `-output` | Destination file or directory |
| `-preset seo\|ecommerce\|thumbnail` | Quality + max dimensions |
| `-quality 1-100` | Overrides preset quality (lossy: webp/avif/jpeg; PNG ignores loss) |
| `-max-width` / `-max-height` | Cap size, no upscale |
| `-overwrite` | Replace existing outputs |
| `-dry-run` | No writes; items `status=simulated` |
| `-json` | **Stdout = JSON only** |
| `-quiet` | Hide banner |
| `-verbose` | Per-file log (stderr when `-json`) |
| `-include` / `-exclude` | Extension filters |
| `-ignore-dirs` | Skip directory basenames |
| `-version` | Print version |
| `-check-path` | PATH status |
| `-install-path` | Register on PATH (needs auth) |
| `-yes` | Confirm prompts (with `-install-path`) |

## Output formats

| Mode | Behavior |
|---|---|
| `auto` | png/gif/bmp → webp; photos → avif; already webp/avif → skip |
| `webp` / `avif` | Force modern web encode |
| `png` | Force PNG (lossless, alpha kept) |
| `jpeg` / `jpg` | Force JPEG (`.jpeg` vs `.jpg` extension only); alpha flattened on white |

## JSON top-level

`ok`, `version`, `dry_run`, `target_mode`, `input`, `output`,  
`converted`, `overwritten`, `skipped`, `failed`, `simulated`,  
`bytes_in_total`, `bytes_out_total`, `bytes_saved_total`, `items[]`

Optional (only when a newer **stable** GitHub Release exists and the check finishes):

| Field | Meaning |
|---|---|
| `update_available` | `true` if installed CLI ≠ `releases/latest` |
| `latest_version` | remote tag (e.g. `v0.2.1`) |

With `-json`, also one **stderr** line:  
`update available: <installed> → <latest> (https://github.com/…/releases/latest)`

**Agent policy:** notify the user; ask if they want to update themselves or want the agent to do it; **never** upgrade without an explicit decision. Update hints never change exit codes.

`target_mode` is `auto` or a dotted ext: `.webp`, `.avif`, `.png`, `.jpeg`, `.jpg`.

## JSON item

`source`, `target`, `status` (`converted|skipped|failed|simulated`),  
`reason`, `error`, `bytes_in`, `bytes_out`, `bytes_saved`,  
`width_in`, `height_in`, `width_out`, `height_out`, `format_out`, `quality`

`bytes_saved` / totals may be **negative**.

## Known limitations

- HEIC/HEIF decode often fails
- Animated GIF → first frame only
- Tiny images may grow after encode
- JPEG export flattens transparency on white
- No dedicated `info` / `list` yet
