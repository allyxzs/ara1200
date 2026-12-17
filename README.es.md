<p align="center"><img src="assets/demo.gif" alt="ARA 1200 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1200 logo" width="120"></p>

# ARA 1200 — Gestor de Ventas

**Una oficina de ventas azul acero para tu embudo — etapas, previsión ponderada, tasa de cierre y alertas de negocios estancados.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1200/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1200 abre la familia ARA 12xx (trabajo, negocios y producción) organizando procesos e indicadores de ventas: los negocios pasan por lead → calificado → propuesta → negociación → ganado/perdido, cada uno con valor, probabilidad (predeterminadas por etapa 10/30/55/80%), responsable y días en la etapa.

- Indicadores: valor del embudo, embudo ponderado, previsión (ganados + ponderado), tasa de cierre, ticket medio, participación por etapa
- Alertas: negocios estancados (abiertos más de 30 días en la etapa), tasa de cierre baja, embudo concentrado, embudo vacío
- Trilingüe EN (predeterminado) / PT / ES con preferencia guardada; CLI + API JSON local; demo determinista sin conexión; gráfico del embudo en SVG del propio código

## Interfaz

![ARA 1200](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar de Go.

```bash
./bin/ara1200 demo
./bin/ara1200 analyze exemplo/vendas.json
./bin/ara1200 grafico assets/grafico.svg
./bin/ara1200 serve   # http://127.0.0.1:12000
make check
```

## Demo determinista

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

## Pruebas

```bash
go test ./... -count=1
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:12000`, sin red externa, sin CDN, sin telemetría. Tus negocios nunca salen de tu máquina.

## Límites honestos

Organizador local de los negocios y probabilidades que ingresas. La previsión es aritmética sobre tus estimaciones, no una garantía de ingresos, y no sustituye tu CRM, contabilidad ni asesoría financiera.

## Licencia

MIT — ver [LICENSE](LICENSE).
