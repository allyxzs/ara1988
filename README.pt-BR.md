# ara1988 · Kids Cooking Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Crianças na cozinha, planejado por idade — com um adulto supervisionando, sempre.**

## O que faz

Planeja uma sessão de culinária infantil a partir de idade, número de crianças e adultos, duração e receita: faixa etária, tarefas da criança, tarefas só do adulto (facas afiadas, forno e fogão, líquidos quentes), proporção de crianças por adulto, duração máxima sugerida e blocos com tempo para lavar, cozinhar, provar e limpar. Sessão sem pelo menos um adulto é recusada de cara.

## Demo (determinística, offline)

```bash
./bin/ara1988 demo
./bin/ara1988 plan exemplo/plan.json
```

```json
{
  "recipe": "pancakes",
  "age_band": "6-8",
  "kid_tasks": [
    "wash",
    "tear",
    "stir_cold",
    "measure",
    "spread"
  ],
  "adult_tasks": [
    "sharp_knife",
    "use_heat",
    "flip"
  ],
  "kids_per_adult": 2,
  "recommended_max_min": 45,
  "blocks": {
    "cleanup": 7,
    "cook": 20,
    "taste": 9,
    "wash_prep": 9
  },
  "warnings": [
    "adult_supervision",
    "allergies",
    "heat_adult"
  ]
}
```

![Print](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1988 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1988 serve        # http://127.0.0.1:19880
./bin/ara1988 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1988","porta":19880}` |
| `GET /api/demo` | resultado da demo determinística |
| `POST /api/plan` | cálculo principal, corpo JSON como `exemplo/plan.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: só escuta em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

As faixas etárias são apenas orientação geral — cada criança é diferente, e nenhuma tabela substitui um adulto supervisionando a sessão inteira, sempre. Calor, facas afiadas e escorrer líquidos quentes são só do adulto; confira alergias e risco de engasgo (uvas inteiras, castanhas) antes, prenda o cabelo e lave as mãos. Isto não é orientação de cuidado infantil nem certificação de segurança.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
