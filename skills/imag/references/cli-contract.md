# imag CLI contract (agents)

Compatible CLI: **>= v0.2.0-beta** (see repo root `VERSION` and skill `metadata.imag_cli_min`).

## Flags (high value)

| Flag | Purpose |
|---|---|
| `-format auto\|webp\|avif` | Target mode (`auto` recommended for agents) |
| `-to webp\|avif` | Legacy force format |
| `-input` | File or directory (prefer explicit paths) |
| `-output` | Destination file or directory |
| `-preset seo\|ecommerce\|thumbnail` | Quality + max dimensions |
| `-quality 1-100` | Overrides preset quality |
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

## JSON top-level

`ok`, `version`, `dry_run`, `target_mode`, `input`, `output`,  
`converted`, `overwritten`, `skipped`, `failed`, `simulated`,  
`bytes_in_total`, `bytes_out_total`, `bytes_saved_total`, `items[]`

## JSON item

`source`, `target`, `status` (`converted|skipped|failed|simulated`),  
`reason`, `error`, `bytes_in`, `bytes_out`, `bytes_saved`,  
`width_in`, `height_in`, `width_out`, `height_out`, `format_out`, `quality`

`bytes_saved` / totals may be **negative**.

## Known limitations

- HEIC/HEIF decode often fails
- Animated GIF → first frame only
- Tiny images may grow after encode
- No dedicated `info` / `list` yet
