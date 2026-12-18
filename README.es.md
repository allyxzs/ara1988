# ara1988 · Kids Cooking Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Niños en la cocina, planificado por edad — con un adulto supervisando, siempre.**

## Qué hace

Planifica una sesión de cocina infantil desde la edad, número de niños y adultos, duración y receta: franja de edad, tareas del niño, tareas solo del adulto (cuchillos afilados, horno y cocina, líquidos calientes), proporción de niños por adulto, duración máxima sugerida y bloques con tiempo para lavar, cocinar, probar y limpiar. Una sesión sin al menos un adulto se rechaza de plano.

## Demo (determinista, sin conexión)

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

![Captura](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1988 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1988 serve        # http://127.0.0.1:19880
./bin/ara1988 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1988","porta":19880}` |
| `GET /api/demo` | resultado de la demo determinista |
| `POST /api/plan` | cálculo principal, cuerpo JSON como `exemplo/plan.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: solo escucha en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Las franjas de edad son solo orientación general — cada niño es distinto, y ninguna tabla reemplaza a un adulto supervisando toda la sesión, siempre. El calor, los cuchillos afilados y escurrir líquidos calientes son solo del adulto; verifica alergias y riesgo de atragantamiento (uvas enteras, frutos secos) antes, recoge el pelo y lava las manos. Esto no es asesoría de cuidado infantil ni certificación de seguridad.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
