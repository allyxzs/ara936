package main

import (
	"fmt"
	"time"
)

// HistoricoDemo é a caderneta fictícia da demonstração: 5 agentes
// inventados, referência fixa em 2026-12-15, sempre o mesmo resultado.
// Um deles (Espelho) tenta inflar a própria página — a caderneta percebe.
func HistoricoDemo() HistoricoEntrada {
	ref := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	ev := func(agente, avaliador string, diasAtras int, resultado string, nota int) Evento {
		return Evento{
			Agente:    agente,
			Avaliador: avaliador,
			Data:      ref.AddDate(0, 0, -diasAtras).Format("2006-01-02"),
			Resultado: resultado,
			Nota:      nota,
		}
	}
	return HistoricoEntrada{
		DataReferencia: "2026-12-15",
		MeiaVidaDias:   90,
		Agentes: []AgenteEntrada{
			{Nome: "Prumo"}, {Nome: "Vela"}, {Nome: "Leme"},
			{Nome: "Espelho"}, {Nome: "Torno"},
		},
		Eventos: []Evento{
			// Prumo: entrega no prazo, notas altas de avaliadores variados.
			ev("Prumo", "balcao", 118, "no_prazo", 5),
			ev("Prumo", "entregas", 104, "no_prazo", 4),
			ev("Prumo", "revisao", 91, "no_prazo", 5),
			ev("Prumo", "cliente", 77, "atrasada", 4),
			ev("Prumo", "balcao", 63, "no_prazo", 5),
			ev("Prumo", "estoque", 49, "no_prazo", 4),
			ev("Prumo", "entregas", 35, "no_prazo", 5),
			ev("Prumo", "revisao", 21, "no_prazo", 5),
			ev("Prumo", "cliente", 9, "no_prazo", 4),
			ev("Prumo", "balcao", 3, "no_prazo", 5),
			// Vela: boa, com atrasos ocasionais.
			ev("Vela", "balcao", 110, "no_prazo", 4),
			ev("Vela", "cliente", 95, "atrasada", 3),
			ev("Vela", "entregas", 82, "no_prazo", 5),
			ev("Vela", "revisao", 68, "no_prazo", 4),
			ev("Vela", "estoque", 54, "atrasada", 4),
			ev("Vela", "balcao", 40, "no_prazo", 4),
			ev("Vela", "cliente", 26, "no_prazo", 5),
			ev("Vela", "entregas", 12, "no_prazo", 4),
			ev("Vela", "revisao", 5, "atrasada", 3),
			// Leme: glória antiga, tropeços recentes (o decaimento cobra).
			ev("Leme", "balcao", 300, "no_prazo", 5),
			ev("Leme", "cliente", 272, "no_prazo", 4),
			ev("Leme", "entregas", 245, "no_prazo", 5),
			ev("Leme", "revisao", 218, "no_prazo", 5),
			ev("Leme", "estoque", 190, "no_prazo", 4),
			ev("Leme", "balcao", 160, "no_prazo", 5),
			ev("Leme", "cliente", 38, "atrasada", 3),
			ev("Leme", "entregas", 24, "atrasada", 3),
			ev("Leme", "revisao", 11, "atrasada", 2),
			ev("Leme", "balcao", 4, "atrasada", 2),
			// Espelho: rajada de notas 5 do Comparsa + autoavaliação.
			ev("Espelho", "estoque", 95, "falha", 2),
			ev("Espelho", "entregas", 78, "atrasada", 3),
			ev("Espelho", "balcao", 60, "atrasada", 3),
			ev("Espelho", "cliente", 45, "no_prazo", 4),
			ev("Espelho", "revisao", 18, "atrasada", 2),
			ev("Espelho", "Comparsa", 8, "no_prazo", 5),
			ev("Espelho", "Comparsa", 6, "no_prazo", 5),
			ev("Espelho", "Comparsa", 5, "no_prazo", 5),
			ev("Espelho", "Comparsa", 3, "no_prazo", 5),
			ev("Espelho", "Comparsa", 2, "no_prazo", 5),
			ev("Espelho", "Espelho", 7, "no_prazo", 5),
			ev("Espelho", "Espelho", 4, "no_prazo", 5),
			ev("Espelho", "Espelho", 1, "no_prazo", 5),
			// Torno: histórico fraco, falhas e atrasos.
			ev("Torno", "balcao", 96, "falha", 2),
			ev("Torno", "entregas", 81, "atrasada", 3),
			ev("Torno", "cliente", 66, "falha", 1),
			ev("Torno", "revisao", 52, "atrasada", 2),
			ev("Torno", "estoque", 39, "no_prazo", 3),
			ev("Torno", "balcao", 25, "falha", 2),
			ev("Torno", "cliente", 13, "atrasada", 2),
			ev("Torno", "entregas", 6, "falha", 1),
		},
	}
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 936 — Reputação de Agentes (caderneta de fiado)")
	fmt.Println(avisoSimulacao)
	fmt.Printf("data_referencia: %s · meia_vida_dias: %.0f\n", r.DataReferencia, r.MeiaVidaDias)
	fmt.Println()
	for _, f := range r.Ranking {
		fmt.Printf("%d. %-8s escore %5.1f carimbo %-12s eventos %2d validos %2d no_prazo %5.1f%% nota_media %.1f alertas %d\n",
			f.Posicao, f.Nome, f.Escore, f.Carimbo, f.Eventos, f.EventosValidos,
			f.TaxaNoPrazoPct, f.NotaMedia, f.Alertas)
	}
	if len(r.Alertas) > 0 {
		fmt.Println()
		fmt.Println("Anotações de desconfiança (manipulação simples detectada):")
		for _, a := range r.Alertas {
			fmt.Printf("alerta %s %s: %s\n", a.Tipo, a.Agente, a.Detalhe)
		}
	}
	fmt.Println()
	fmt.Println("carimbos: CONFIO ≥85 · PODE FIAR ≥70 · DE OLHO ≥50 · NÃO FIO <50")
}

func rodarDemo() error {
	r, err := Avaliar(HistoricoDemo())
	if err != nil {
		return err
	}
	imprimirResultado(r)
	return nil
}
