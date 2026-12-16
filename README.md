<p align="center">
  <img src="assets/demo.gif" width="820" alt="Caderneta de fiado: as linhas dos agentes são anotadas e cada uma recebe seu carimbo de confiança">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Página de caderneta com espiral, anotações e carimbo CONFIO">
</p>

<h1 align="center">ARA 936 — Reputação de Agentes</h1>

<p align="center"><em>Na caderneta da mercearia, confiança se anota — e quem tenta se carimbar sozinho fica de olho.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Página da caderneta com ranking, escores e carimbos CONFIO, PODE FIAR, DE OLHO e NÃO FIO">
</p>

A **Reputação de Agentes** torna histórico e confiança entre agentes
**mensuráveis**: você anota as entregas de cada agente (cumpriu no
prazo, atrasou, falhou; nota de 1 a 5; quem avaliou; quando) e a
caderneta calcula um **escore de 0 a 100** com **decaimento temporal**,
monta o **ranking**, a **ficha** de cada agente e carimba a confiança:
**CONFIO**, **PODE FIAR**, **DE OLHO** ou **NÃO FIO**. De quebra, ela
fareja **manipulação simples** — autoavaliação, rajada de notas
máximas de um avaliador só e notas idênticas em sequência. Tudo **100%
na sua máquina**, em Go só com a biblioteca padrão: sem rede, sem
nuvem, sem conta, sem telemetria.

> **Ressalva de simulação:** os agentes e eventos da demonstração são
> **fictícios** e o resultado vem rotulado como **simulação** na CLI,
> na página, na API e aqui. O cálculo é real e determinístico sobre o
> histórico que você fornecer, mas nenhum agente de verdade é avaliado
> e as regras de manipulação são heurísticas simples — um alerta é um
> convite a conferir, não uma prova de fraude.

É o agente **936** da família ARA (9xx — Inteligência & Pesquisa).

## A demonstração

`./bin/ara936 demo` abre a caderneta fictícia de 5 agentes (referência
fixa em 2026-12-15, meia-vida de 90 dias), sempre com os mesmos
valores, em qualquer máquina ou clone:

```
ARA 936 — Reputação de Agentes (caderneta de fiado)
⚠ Simulação: agentes fictícios, histórico fictício — reputação calculada localmente, sem rede e sem IA.
data_referencia: 2026-12-15 · meia_vida_dias: 90

1. Prumo    escore  93.9 carimbo CONFIO       eventos 10 validos 10 no_prazo  90.0% nota_media 4.6 alertas 0
2. Vela     escore  80.6 carimbo PODE FIAR    eventos  9 validos  9 no_prazo  66.7% nota_media  4.0 alertas 0
3. Espelho  escore  65.7 carimbo DE OLHO      eventos 13 validos 10 no_prazo  60.0% nota_media  3.9 alertas 3
4. Leme     escore  59.3 carimbo DE OLHO      eventos 10 validos 10 no_prazo  60.0% nota_media  3.8 alertas 0
5. Torno    escore  29.5 carimbo NÃO FIO      eventos  8 validos  8 no_prazo  12.5% nota_media  2.0 alertas 0

Anotações de desconfiança (manipulação simples detectada):
alerta autoavaliacao Espelho: 3 autoavaliação(ões) ignorada(s) no escore — ninguém carimba a própria página
alerta notas_identicas_em_sequencia Espelho: 5 notas 5 seguidas sem variar — anotação com cara de cópia
alerta rajada_notas_maximas Espelho: 4+ notas 5 de Comparsa em 5 dia(s) (2026-12-07 a 2026-12-12) — fiado bom demais, conferir

carimbos: CONFIO ≥85 · PODE FIAR ≥70 · DE OLHO ≥50 · NÃO FIO <50
```

A história que a página conta: **Prumo** entrega no prazo e ganha o
CONFIO; **Espelho** tentou inflar a própria ficha (rajada de notas 5
do Comparsa + autoavaliação) e caiu para DE OLHO com desconto;
**Leme** vive de glória antiga — o decaimento temporal cobrou os
tropeços recentes; **Torno** não se fia.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Ranking em página de caderneta pautada: barras de escore e carimbos de confiança por agente">
</p>

## Como a caderneta calcula

1. **Valor do evento:** cumprir vale mais que a nota —
   `0,6 × entrega + 0,4 × nota`, onde entrega é 1 (no prazo), 0,55
   (atrasada) ou 0 (falha) e a nota 1–5 vira 0–1. Evento sem nota usa
   só a entrega.
2. **Decaimento temporal:** cada evento pesa `0,5^(idade ÷ meia-vida)`
   (meia-vida padrão de 90 dias, configurável). Glória de 6 meses
   atrás vale um quarto da de hoje.
3. **Escore:** média ponderada dos valores × 100, menos **5 pontos por
   alerta de manipulação** (teto de 15).
4. **Manipulação simples detectada:**
   - **autoavaliação** — avaliador igual ao agente: riscada do escore
     e anotada como alerta;
   - **rajada de notas máximas** — 4+ notas 5 do mesmo avaliador em
     até 14 dias;
   - **notas idênticas em sequência** — 5+ notas iguais seguidas.
5. **Carimbo:** CONFIO ≥85 · PODE FIAR ≥70 · DE OLHO ≥50 · NÃO FIO
   <50 · SEM HISTÓRICO para quem não tem evento válido.
6. **Ficha por agente:** totais, taxa no prazo, nota média, avaliadores
   distintos, último evento, desconto e alertas. Desempates do ranking
   sempre determinísticos (escore, volume, nome).

Validação com erros claros: agente desconhecido ou duplicado, nota
fora de 1–5, resultado inválido, data inválida ou depois da
referência.

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara936 demo                        # caderneta fictícia da demonstração
./bin/ara936 avaliar exemplo/historico.json  # avalia o seu histórico (JSON)
./bin/ara936 grafico assets/grafico.svg  # ranking SVG da demo
./bin/ara936 serve                       # caderneta web em http://127.0.0.1:9360
./bin/ara936 --help                      # ajuda completa
```

O lançador `bin/ara936` compila o binário na primeira chamada (e
quando o código muda). Também dá para usar o `Makefile`: `make demo`,
`make serve`, `make test`, `make check`.

Formato do histórico (veja `exemplo/historico.json`):

```json
{"data_referencia": "2026-12-15", "meia_vida_dias": 90,
 "agentes": [{"nome": "Prumo"}],
 "eventos": [{"agente": "Prumo", "avaliador": "balcao",
              "data": "2026-12-10", "resultado": "no_prazo", "nota": 5}]}
```

`resultado`: `no_prazo` | `atrasada` | `falha` · `nota`: 1–5 (0 ou
ausente = sem nota) · `meia_vida_dias` é opcional (padrão 90).

## A caderneta web

`./bin/ara936 serve` abre a caderneta em **http://127.0.0.1:9360** —
só nesta máquina, nunca na rede. A interface é a página de uma
caderneta de fiado de mercearia sobre o balcão de madeira: capa
vermelha, **papel pautado com margem**, **espiral e furos** à
esquerda, fichas anotadas "à mão", barras de escore e **carimbos
tortos** de confiança, com as anotações de desconfiança em vermelho.
Dá para editar o JSON do histórico na própria página e "anotar na
caderneta" para reavaliar. Tudo desenhado à mão em CSS, fontes do
sistema, zero CDN — funciona offline.

### API JSON

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a caderneta de fiado (HTML) |
| `/api/health` | GET | `{"ok":true,"agente":"ara936","porta":9360,...}` |
| `/api/demo` | GET | ranking da demo com fichas e alertas |
| `/api/avaliar` | POST | histórico JSON → ranking, fichas, alertas (`simulacao: true`) |

Respostas: `200` sucesso, `400` histórico inválido, `404` rota
desconhecida, `405` método errado. Corpo do POST limitado a 256 KB,
`Cache-Control: no-store`.

```sh
curl -s -X POST http://127.0.0.1:9360/api/avaliar \
  -H 'Content-Type: application/json' \
  -d @exemplo/historico.json
```

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + grafico byte a byte + demo + histórico de exemplo
```

Os testes cobrem o decaimento por meia-vida (valor exato e ordem
temporal), a ponderação entrega/nota, o ranking e os carimbos da demo,
as três detecções de manipulação, a exclusão da autoavaliação, agente
sem histórico, validação de entrada, determinismo de demo e gráfico e
o servidor (health, página, demo e avaliar via API).

## Privacidade

Local e privado por construção: o servidor escuta só em `127.0.0.1`,
não há chamadas de rede, CDN, fonte externa, conta ou telemetria. Sua
caderneta não sai da máquina.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
