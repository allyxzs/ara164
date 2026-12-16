# ARA 164 — Gestão do Tempo

![Demonstração do ARA 164](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: matriz de Eisenhower teal com neon ciano">

**Priorização e planejamento semanal realista — a matriz de Eisenhower que monta a sua semana sem fingir que o dia tem 30 horas.**

O ARA 164 classifica cada tarefa por impacto e urgência (1–5) nos quatro
quadrantes — fazer, agendar, delegar, eliminar — e distribui o que é
importante pelos dias úteis respeitando a capacidade que **você** declara.
É uma ferramenta local e determinística em Go (só biblioteca padrão).

## O que ele faz

- **Matriz de Eisenhower** — importante = impacto ≥ 4; urgente = urgência ≥ 4.
  Minutos somados por quadrante para enxergar onde o tempo vai.
- **Semana montada com capacidade real** — Q1 (fazer) entra primeiro, no
  primeiro dia que cabe; Q2 (agendar) se espalha pelo dia mais livre, para
  a semana respirar em vez de lotar a segunda.
- **Delegar e eliminar explícitos** — Q3 e Q4 saem da sua semana com nome
  e sobrenome, não somem em silêncio.
- **O que não coube, aparece** — tarefa importante sem espaço vira alerta
  para renegociar, não hora extra invisível.
- **Percentual no importante** — o número grande do painel: quanto do seu
  tempo vai para impacto ≥ 4.
- **Interface web escura premium** — matriz teal/vidro como herói, cartões
  **arrastáveis entre quadrantes**, neon ciano e a semana em colunas com
  barra de carga por dia.

## Demonstração (valores conferidos)

A demo embutida planeja uma semana fictícia de 11 tarefas com capacidade de
240 min/dia (referência 2026-12-16, simulação local):

```console
$ ./bin/ara164 demo
```

Resultado: **Q1 fazer = 240 min** (relatório trimestral, apresentação de
sexta e cliente insatisfeito — tudo na segunda, que fecha em 240/240),
**Q2 agendar = 160 min** espalhados de terça a sexta (metas, exames,
finanças, inglês), **Q3 delegar = 30 min**, **Q4 eliminar = 110 min** e
**74% do tempo no importante**, sem nada fora da semana.

![Interface: matriz de Eisenhower teal com neon ciano](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara164 demo                        # demonstração offline
./bin/ara164 planejar exemplo/tarefas.json # sua semana a partir do JSON
./bin/ara164 grafico                     # regenera assets/grafico.svg
./bin/ara164 serve                       # http://127.0.0.1:1640
./bin/ara164 --version
```

Entrada: `{"capacidade_dia_min": 240, "tarefas": [{"titulo": "...",
"impacto": 5, "urgencia": 2, "minutos": 60}]}`.

## Interface web

`./bin/ara164 serve` sobe o painel em **http://127.0.0.1:1640** (somente
local): **arraste os cartões** entre os quadrantes para repriorizar, ajuste
a capacidade diária e clique em **Montar minha semana** — as colunas de
segunda a sexta mostram tarefas, carga e minutos livres, com o alerta da
semana embaixo.

## API JSON (local)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara164", "porta": 1640}` |
| `GET /api/demo` | plano da demonstração determinística |
| `POST /api/planejar` | corpo `{capacidade_dia_min, tarefas}` → quadrantes, semana, alertas |

## Testes

```bash
make check   # vet + testes + gráfico byte a byte + demo + exemplo
```

11 testes cobrem quadrantes, demo conferida, capacidade/não-coube,
validação, gráfico determinístico e o servidor (health, página com
arrastar, demo, POST válido e inválido).

## Privacidade

Tudo roda em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria.
Sua agenda não vira dado de ninguém.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
