<p align="center"><img src="assets/demo.gif" alt="ARA 1580 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1580 logo" width="120"></p>

# ARA 1580 — Subscription Cancellation Tracker

**Cada botón de cancelar pulsado a tiempo es dinero de vuelta en el libro.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1580/actions/workflows/ci.yml/badge.svg)

> ⚖️ Solo información general y planificación — no es asesoramiento legal. Las reglas varían según el lugar y cambian con el tiempo; verifica con organismos oficiales y busca un abogado calificado o la defensoría pública para tu caso.

## Qué hace

Sigue suscripciones con costo mensual, fecha de renovación, días de aviso y uso real: calcula la fecha límite de cancelación de cada una, marca mantener / revisar / cancelar por costo por uso y suma el ahorro anual de cancelar las no usadas.

- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demostración determinista sin conexión, gráfico SVG del propio código
- Solo biblioteca estándar, cero dependencias, escucha solo en 127.0.0.1

## Interfaz

![ARA 1580](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Go, standard library only.

```bash
./bin/ara1580 demo
./bin/ara1580 track exemplo/subscriptions.json
./bin/ara1580 grafico assets/grafico.svg
./bin/ara1580 serve   # http://127.0.0.1:15800
make check
```

## Demostración determinista (datos ficticios, fecha de referencia 2026-12-18)

```text
ARA 1580 — Subscription Cancellation Tracker (demo, 2026-12-18)
monthly total 152.50 · cancel 3 · annual saving 1436.40 · urgent cancel-by 2
CloudBox: cancel by 2026-12-19, saves 358.80/year
```

## Entrada de ejemplo

[`exemplo/subscriptions.json`](exemplo/subscriptions.json) — fictional, fixed data, fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1580","porta":15800}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/track` | main analysis (JSON body like the example) |

## Pruebas

```bash
make check
```

## Privacidad

Todo corre en tu máquina. Sin red externa, sin CDN, sin telemetría, sin cuenta. Tu entrada nunca sale de 127.0.0.1.

## Límites honestos

Las estimaciones y listas son ayudas de planificación basadas solo en los números que escribes; no leen contratos, recibos ni registros oficiales y no pueden confirmar lo que decidirá una empresa, un tribunal o un organismo. Solo información general y planificación — no es asesoramiento legal. Las reglas varían según el lugar y cambian con el tiempo; verifica con organismos oficiales y busca un abogado calificado o la defensoría pública para tu caso.

MIT — Copyright (c) 2026 allyxzs
