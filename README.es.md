<p align="center"><img src="assets/logo.svg" width="120" alt="ara1672 logo"></p>

# ara1672 — Cuaderno de Ecología Forestal

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Cuaderno de capas forestales, sucesión y carbono — local, private, trilingual.

## Qué hace

Cuaderno de capas forestales, sucesión y carbono local y privado. Panel oscuro premium con héroe «canopy layer profile», interfaz trilingüe EN/PT/ES (inglés por defecto, elección guardada), cero dependencias, solo biblioteca estándar.

- Records: **Canopy cover (%)** × **Basal area (m²/ha)**, with totals, average, top record and share.
- Built-in calculator: **Carbon stock index** (pts).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make check
make demo
make serve
```

Abre http://127.0.0.1:16720 tras `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [ruta]`, `serve`, `--version`, `--lang en|pt|es`.

## Ejemplo (salida real de la demo)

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

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` con `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Pruebas

`make check` ejecuta todas las pruebas (incluidas las trilingües), regenera el gráfico y verifica el diff, y corre demo + analyze en el ejemplo.

## Privacidad

Funciona solo en 127.0.0.1. Sin nube, sin telemetría, sin peticiones externas; tus datos no salen de esta máquina.

## Límites honestos

Las cifras de carbono son estimaciones educativas, no un inventario certificado ni un cálculo de créditos.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
