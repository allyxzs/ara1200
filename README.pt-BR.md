<p align="center"><img src="assets/demo.gif" alt="ARA 1200 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1200 logo" width="120"></p>

# ARA 1200 — Gestor de Vendas

**Um escritório de vendas azul-aço para o seu funil — etapas, previsão ponderada, taxa de ganho e alertas de negócios parados.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1200/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1200 abre a família ARA 12xx (trabalho, negócios & produção) organizando processos e indicadores de vendas: negócios passam por lead → qualificado → proposta → negociação → ganho/perdido, cada um com valor, probabilidade (padrões por etapa 10/30/55/80%), responsável e dias na etapa.

- Indicadores: valor do funil, funil ponderado, previsão (ganhos + ponderado), taxa de ganho, ticket médio, participação por etapa
- Alertas: negócios parados (abertos há mais de 30 dias na etapa), taxa de ganho baixa, funil concentrado, funil vazio
- Trilíngue EN (padrão) / PT / ES com preferência salva; CLI + API JSON local; demo offline determinística; gráfico do funil em SVG do próprio código

## Interface

![ARA 1200](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão do Go.

```bash
./bin/ara1200 demo
./bin/ara1200 analyze exemplo/vendas.json
./bin/ara1200 grafico assets/grafico.svg
./bin/ara1200 serve   # http://127.0.0.1:12000
make check
```

## Demo determinística

```text
ARA 1200 — Sales Manager (demo, 2026-12-17)
- lead          2 deals  value     17300  (15.4%)
- qualified     2 deals  value     36500  (15.4%)
- proposal      2 deals  value     56600  (15.4%)
- negotiation   2 deals  value     76300  (15.4%)
- won           3 deals  value     26800  (23.1%)
- lost          2 deals  value      8500  (15.4%)
13 deals · open 8 · pipeline 186700 · weighted 110235 · won 26800 · forecast 137035
win rate 60.0% · avg ticket 8933 · stale 1 · alerts [stale_deals]
  top: Construtora Alicerce         negotiation      66500  p=85%  Mara
  top: Transportadora Vale          proposal         41200  p=60%  Mara
  top: Hotel Serra Azul             qualified        28900  p=30%  Mara
  top: Escola Saber Viver           proposal        15400  p=55%  Rui
  top: Farmácia Boa Praça           negotiation       9800  p=80%  Lia
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1200","porta":12000}`
- `GET /api/demo` — summary of the deterministic demo pipeline
- `POST /api/analyze` — `{"deals":[{"name":"…","stage":"proposal","value":15400,"probability":55,"owner":"Lia","days":7}]}`

## Testes

```bash
go test ./... -count=1
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:12000`, sem rede externa, sem CDN, sem telemetria. Seus negócios nunca saem da sua máquina.

## Limites honestos

Organizador local dos negócios e probabilidades que você informa. A previsão é aritmética sobre suas estimativas, não garantia de receita, e não substitui seu CRM, contabilidade ou orientação financeira.

## Licença

MIT — veja [LICENSE](LICENSE).
