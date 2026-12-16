package main

import (
	"math"
	"strings"
	"testing"
)

func historico(agentes []string, eventos []Evento) HistoricoEntrada {
	ags := make([]AgenteEntrada, len(agentes))
	for i, n := range agentes {
		ags[i] = AgenteEntrada{Nome: n}
	}
	return HistoricoEntrada{
		DataReferencia: "2026-12-15", MeiaVidaDias: 90,
		Agentes: ags, Eventos: eventos,
	}
}

func TestDecaimentoMeiaVida(t *testing.T) {
	if PesoDecaimento(0, 90) != 1 || math.Abs(PesoDecaimento(90, 90)-0.5) > 1e-9 ||
		math.Abs(PesoDecaimento(180, 90)-0.25) > 1e-9 {
		t.Error("peso de decaimento errado")
	}
	// Falha recente pesa mais que glória antiga: mesmo par de eventos,
	// ordens trocadas, escores diferentes.
	recente := historico([]string{"A"}, []Evento{
		{Agente: "A", Avaliador: "x", Data: "2026-06-18", Resultado: "no_prazo", Nota: 5}, // 180 dias
		{Agente: "A", Avaliador: "y", Data: "2026-12-15", Resultado: "falha", Nota: 1},
	})
	antiga := historico([]string{"A"}, []Evento{
		{Agente: "A", Avaliador: "x", Data: "2026-06-18", Resultado: "falha", Nota: 1},
		{Agente: "A", Avaliador: "y", Data: "2026-12-15", Resultado: "no_prazo", Nota: 5},
	})
	r1, err := Avaliar(recente)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Avaliar(antiga)
	if err != nil {
		t.Fatal(err)
	}
	if !(r2.Ranking[0].Escore > r1.Ranking[0].Escore) {
		t.Errorf("decaimento não favoreceu o recente: %v vs %v",
			r1.Ranking[0].Escore, r2.Ranking[0].Escore)
	}
	// Valor exato: (0.25*1 + 1*0)/1.25 = 20.
	if r1.Ranking[0].Escore != 20.0 {
		t.Errorf("escore = %v, esperado 20.0", r1.Ranking[0].Escore)
	}
}

func TestPonderacaoEntregaENota(t *testing.T) {
	// Atrasada nota 5: 0.6*0.55 + 0.4*1 = 0.73 → 73. Sem nota, só entrega.
	r, err := Avaliar(historico([]string{"A", "B"}, []Evento{
		{Agente: "A", Avaliador: "x", Data: "2026-12-15", Resultado: "atrasada", Nota: 5},
		{Agente: "B", Avaliador: "x", Data: "2026-12-15", Resultado: "atrasada"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	porNome := map[string]Ficha{}
	for _, f := range r.Ranking {
		porNome[f.Nome] = f
	}
	if porNome["A"].Escore != 73.0 || porNome["B"].Escore != 55.0 {
		t.Errorf("ponderação errada: A=%v B=%v", porNome["A"].Escore, porNome["B"].Escore)
	}
	if porNome["A"].Carimbo != "PODE FIAR" || porNome["B"].Carimbo != "DE OLHO" {
		t.Errorf("carimbos errados: %s / %s", porNome["A"].Carimbo, porNome["B"].Carimbo)
	}
}

func TestRankingEOrdenacao(t *testing.T) {
	r, err := Avaliar(HistoricoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Ranking) != 5 || r.Ranking[0].Nome != "Prumo" {
		t.Fatalf("ranking inesperado: %+v", r.Ranking)
	}
	for i := 1; i < len(r.Ranking); i++ {
		if r.Ranking[i-1].Escore < r.Ranking[i].Escore {
			t.Errorf("ranking fora de ordem na posição %d", i+1)
		}
		if r.Ranking[i].Posicao != i+1 {
			t.Errorf("posição errada: %d", r.Ranking[i].Posicao)
		}
	}
	if r.Ranking[0].Carimbo != "CONFIO" {
		t.Errorf("Prumo deveria ter carimbo CONFIO, veio %s (%.1f)",
			r.Ranking[0].Carimbo, r.Ranking[0].Escore)
	}
	if r.Ranking[4].Nome != "Torno" || r.Ranking[4].Carimbo != "NÃO FIO" {
		t.Errorf("último inesperado: %+v", r.Ranking[4])
	}
	if !r.Simulacao || !strings.Contains(r.Aviso, "fictícios") {
		t.Error("resultado sem rótulo de simulação")
	}
}

func TestManipulacaoDemo(t *testing.T) {
	r, err := Avaliar(HistoricoDemo())
	if err != nil {
		t.Fatal(err)
	}
	tipos := map[string]bool{}
	for _, a := range r.Alertas {
		if a.Agente != "Espelho" {
			t.Errorf("alerta inesperado para %s: %s", a.Agente, a.Tipo)
		}
		tipos[a.Tipo] = true
	}
	for _, esperado := range []string{"autoavaliacao", "rajada_notas_maximas", "notas_identicas_em_sequencia"} {
		if !tipos[esperado] {
			t.Errorf("alerta %s não detectado", esperado)
		}
	}
	for _, f := range r.Ranking {
		if f.Nome == "Espelho" {
			if f.Autoavaliacoes != 3 || f.EventosValidos != 10 || f.Desconto != 15 {
				t.Errorf("ficha do Espelho errada: %+v", f)
			}
			if f.Escore != arred1(f.EscoreBruto-15) {
				t.Errorf("desconto não aplicado: bruto %v escore %v", f.EscoreBruto, f.Escore)
			}
		}
	}
}

func TestAutoavaliacaoForaDoEscore(t *testing.T) {
	r, err := Avaliar(historico([]string{"A"}, []Evento{
		{Agente: "A", Avaliador: "A", Data: "2026-12-15", Resultado: "no_prazo", Nota: 5},
		{Agente: "A", Avaliador: "x", Data: "2026-12-15", Resultado: "falha", Nota: 1},
	}))
	if err != nil {
		t.Fatal(err)
	}
	f := r.Ranking[0]
	if f.EscoreBruto != 0 || f.EventosValidos != 1 || f.Autoavaliacoes != 1 {
		t.Errorf("autoavaliação vazou para o escore: %+v", f)
	}
}

func TestSemHistorico(t *testing.T) {
	r, err := Avaliar(historico([]string{"Novo"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if r.Ranking[0].Carimbo != "SEM HISTÓRICO" || r.Ranking[0].Escore != 0 {
		t.Errorf("ficha vazia errada: %+v", r.Ranking[0])
	}
}

func TestValidacao(t *testing.T) {
	casos := []HistoricoEntrada{
		{Agentes: []AgenteEntrada{{Nome: "A"}}}, // sem referência
		historico(nil, nil),
		historico([]string{"A", "A"}, nil),
		historico([]string{"A"}, []Evento{{Agente: "B", Avaliador: "x", Data: "2026-12-01", Resultado: "no_prazo", Nota: 5}}),
		historico([]string{"A"}, []Evento{{Agente: "A", Avaliador: "x", Data: "2026-12-01", Resultado: "mais_ou_menos", Nota: 5}}),
		historico([]string{"A"}, []Evento{{Agente: "A", Avaliador: "x", Data: "2026-12-01", Resultado: "no_prazo", Nota: 6}}),
		historico([]string{"A"}, []Evento{{Agente: "A", Avaliador: "x", Data: "2026-12-20", Resultado: "no_prazo", Nota: 5}}),
		historico([]string{"A"}, []Evento{{Agente: "A", Avaliador: "", Data: "2026-12-01", Resultado: "no_prazo", Nota: 5}}),
		historico([]string{"A"}, []Evento{{Agente: "A", Avaliador: "x", Data: "01/12/2026", Resultado: "no_prazo", Nota: 5}}),
	}
	for i, c := range casos {
		if _, err := Avaliar(c); err == nil {
			t.Errorf("caso %d deveria falhar", i)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	r1, _ := Avaliar(HistoricoDemo())
	r2, _ := Avaliar(HistoricoDemo())
	for i := range r1.Ranking {
		if r1.Ranking[i] != r2.Ranking[i] {
			t.Fatalf("demo não determinística na posição %d", i+1)
		}
	}
	if len(r1.Alertas) != len(r2.Alertas) {
		t.Fatal("alertas não determinísticos")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 {
		t.Fatal("grafico não determinístico")
	}
	for _, trecho := range []string{"<svg", "Prumo", "CONFIO", "simulação", "ARA 936"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}
