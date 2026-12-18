<p align="center"><img src="assets/demo.gif" alt="ARA 1580 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1580 logo" width="120"></p>

# ARA 1580 — Subscription Cancellation Tracker

**Cada botão de cancelar apertado no prazo é dinheiro de volta no livro-caixa.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1580/actions/workflows/ci.yml/badge.svg)

> ⚖️ Informação geral e planejamento apenas — não é aconselhamento jurídico. As regras variam por local e mudam com o tempo; verifique junto a órgãos oficiais e procure um advogado qualificado ou a defensoria pública para o seu caso.

## O que faz

Acompanha assinaturas com custo mensal, data de renovação, dias de aviso e uso real: calcula a data limite de cancelamento de cada uma, marca manter / revisar / cancelar pelo custo por uso e soma a economia anual de cancelar as não usadas.

- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demonstração determinística offline, gráfico SVG do próprio código
- Só biblioteca padrão, zero dependências, escuta só em 127.0.0.1

## Interface

![ARA 1580](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Go, standard library only.

```bash
./bin/ara1580 demo
./bin/ara1580 track exemplo/subscriptions.json
./bin/ara1580 grafico assets/grafico.svg
./bin/ara1580 serve   # http://127.0.0.1:15800
make check
```

## Demonstração determinística (dados fictícios, data de referência 2026-12-18)

```text
ARA 1580 — Subscription Cancellation Tracker (demo, 2026-12-18)
monthly total 152.50 · cancel 3 · annual saving 1436.40 · urgent cancel-by 2
CloudBox: cancel by 2026-12-19, saves 358.80/year
```

## Entrada de exemplo

[`exemplo/subscriptions.json`](exemplo/subscriptions.json) — fictional, fixed data, fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1580","porta":15800}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/track` | main analysis (JSON body like the example) |

## Testes

```bash
make check
```

## Privacidade

Tudo roda na sua máquina. Sem rede externa, sem CDN, sem telemetria, sem conta. Sua entrada nunca sai de 127.0.0.1.

## Limites honestos

Estimativas e listas são ajudas de planejamento baseadas só nos números que você digita; não leem contratos, recibos ou registros oficiais e não podem confirmar o que uma empresa, tribunal ou órgão decidirá. Informação geral e planejamento apenas — não é aconselhamento jurídico. As regras variam por local e mudam com o tempo; verifique junto a órgãos oficiais e procure um advogado qualificado ou a defensoria pública para o seu caso.

MIT — Copyright (c) 2026 allyxzs
