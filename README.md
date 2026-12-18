<p align="center"><img src="assets/logo.svg" width="120" alt="ara1672 logo"></p>

# ara1672 — Forest Ecology Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Forest layers, succession and carbon notebook — local, private, trilingual.

## What it does

Local-first forest layers, succession and carbon notebook. Dark premium dashboard with a canopy layer profile hero, trilingual EN/PT/ES interface (English by default, choice saved), zero dependencies, standard library only.

- Records: **Canopy cover (%)** × **Basal area (m²/ha)**, with totals, average, top record and share.
- Built-in calculator: **Carbon stock index** (pts).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Quick start

```sh
make check
make demo
make serve
```

Open http://127.0.0.1:16720 after `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [path]`, `serve`, `--version`, `--lang en|pt|es`.

## Example (real demo output)

```json
{
  "agent": "ara1672",
  "name": "Forest Ecology Notebook",
  "reference_date": "2026-12-18",
  "items": [
    {
      "name": "Emergent layer",
      "value": 38,
      "secondary": 18
    },
    {
      "name": "Main canopy",
      "value": 82,
      "secondary": 34
    },
    {
      "name": "Understory",
      "value": 55,
      "secondary": 12
    },
    {
      "name": "Shrub layer",
      "value": 44,
      "secondary": 4
    },
    {
      "name": "Forest floor",
      "value": 28,
      "secondary": 1
    },
    {
      "name": "Pioneer clearing",
      "value": 22,
      "secondary": 6
    }
  ],
  "summary": {
    "agent": "ara1672",
    "count": 6,
    "total": 269,
    "average": 44.83,
    "top": "Main canopy",
    "top_value": 82,
    "top_share_pct": 30.5,
    "secondary_average": 12.5,
    "reference_date": "2026-12-18"
  }
}
```

## API

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` with `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Tests

`make check` runs the full test suite (including trilingual checks), regenerates the chart and diffs it, and runs demo + analyze on the example.

## Privacy

Runs only on 127.0.0.1. No cloud, no telemetry, no external requests; your data never leaves this machine.

## Honest limits

Carbon figures are educational estimates, not a certified carbon inventory or credit calculation.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
