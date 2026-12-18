<p align="center"><img src="assets/logo.svg" width="120" alt="ara1672 logo"></p>

# ara1672 — Caderno de Ecologia Florestal

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Caderno de camadas florestais, sucessão e carbono — local, private, trilingual.

## O que faz

Caderno de camadas florestais, sucessão e carbono local e privado. Dashboard escuro premium com herói “canopy layer profile”, interface trilíngue EN/PT/ES (inglês padrão, escolha salva), zero dependências, só biblioteca padrão.

- Records: **Canopy cover (%)** × **Basal area (m²/ha)**, with totals, average, top record and share.
- Built-in calculator: **Carbon stock index** (pts).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Como rodar

```sh
make check
make demo
make serve
```

Abra http://127.0.0.1:16720 após `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [caminho]`, `serve`, `--version`, `--lang en|pt|es`.

## Exemplo (saída real da demo)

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

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` com `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Testes

`make check` roda todos os testes (incluindo os trilíngues), regenera o gráfico e confere o diff, e executa demo + analyze no exemplo.

## Privacidade

Roda só em 127.0.0.1. Sem nuvem, sem telemetria, sem requisições externas; seus dados não saem desta máquina.

## Limites honestos

Números de carbono são estimativas educativas, não inventário certificado nem cálculo de créditos.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
