package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Reputação de Agentes — núcleo determinístico e local.
// SIMULAÇÃO ROTULADA: os agentes e eventos são fictícios. O que o
// programa calcula de verdade é o escore a partir do histórico dado:
// ponderação entrega/prazo/nota, decaimento temporal por meia-vida e
// detecção simples de manipulação (autoavaliação, rajada de notas
// máximas de um avaliador só, notas idênticas em sequência).

const avisoSimulacao = "⚠ Simulação: agentes fictícios, histórico fictício — reputação calculada localmente, sem rede e sem IA."

const meiaVidaPadraoDias = 90.0

// Pesos do evento: cumprir e cumprir no prazo vale mais que a nota.
const (
	pesoEntrega = 0.6
	pesoNota    = 0.4
)

// Desconto por alerta de manipulação (teto de 15 pontos).
const (
	descontoPorAlerta = 5.0
	descontoMaximo    = 15.0
)

type AgenteEntrada struct {
	Nome string `json:"nome"`
}

// Evento é uma entrega avaliada no histórico fictício.
// Resultado: "no_prazo", "atrasada" ou "falha".
// Nota: 1–5; 0 (ou ausente) significa "sem nota".
type Evento struct {
	Agente    string `json:"agente"`
	Avaliador string `json:"avaliador"`
	Data      string `json:"data"` // AAAA-MM-DD
	Resultado string `json:"resultado"`
	Nota      int    `json:"nota,omitempty"`
	Tarefa    string `json:"tarefa,omitempty"`
}

type HistoricoEntrada struct {
	DataReferencia string          `json:"data_referencia"` // AAAA-MM-DD
	MeiaVidaDias   float64         `json:"meia_vida_dias,omitempty"`
	Agentes        []AgenteEntrada `json:"agentes"`
	Eventos        []Evento        `json:"eventos"`
}

type Alerta struct {
	Tipo    string `json:"tipo"`
	Agente  string `json:"agente"`
	Detalhe string `json:"detalhe"`
}

type Ficha struct {
	Posicao        int     `json:"posicao"`
	Nome           string  `json:"nome"`
	Escore         float64 `json:"escore"` // 0–100, já com desconto
	EscoreBruto    float64 `json:"escore_bruto"`
	Desconto       float64 `json:"desconto_manipulacao"`
	Carimbo        string  `json:"carimbo"`
	Eventos        int     `json:"eventos"`
	EventosValidos int     `json:"eventos_validos"`
	Autoavaliacoes int     `json:"autoavaliacoes"`
	NoPrazo        int     `json:"entregas_no_prazo"`
	Atrasadas      int     `json:"entregas_atrasadas"`
	Falhas         int     `json:"falhas"`
	TaxaNoPrazoPct float64 `json:"taxa_no_prazo_pct"`
	NotaMedia      float64 `json:"nota_media"`
	Avaliadores    int     `json:"avaliadores_distintos"`
	UltimoEvento   string  `json:"ultimo_evento,omitempty"`
	Alertas        int     `json:"alertas"`
}

type Resultado struct {
	Simulacao      bool     `json:"simulacao"`
	Aviso          string   `json:"aviso"`
	DataReferencia string   `json:"data_referencia"`
	MeiaVidaDias   float64  `json:"meia_vida_dias"`
	Ranking        []Ficha  `json:"ranking"`
	Alertas        []Alerta `json:"alertas"`
}

func arred1(x float64) float64 { return math.Round(x*10) / 10 }

// CarimboDe traduz o escore no carimbo da caderneta.
func CarimboDe(escore float64, eventosValidos int) string {
	if eventosValidos == 0 {
		return "SEM HISTÓRICO"
	}
	switch {
	case escore >= 85:
		return "CONFIO"
	case escore >= 70:
		return "PODE FIAR"
	case escore >= 50:
		return "DE OLHO"
	default:
		return "NÃO FIO"
	}
}

// valorEntrega: cumprir no prazo vale 1; atrasar ainda entrega algo;
// falhar não vale nada.
func valorEntrega(resultado string) (float64, bool) {
	switch resultado {
	case "no_prazo":
		return 1.0, true
	case "atrasada":
		return 0.55, true
	case "falha":
		return 0.0, true
	}
	return 0, false
}

// PesoDecaimento: 1 hoje, 0,5 após uma meia-vida, 0,25 após duas…
func PesoDecaimento(idadeDias, meiaVidaDias float64) float64 {
	return math.Pow(0.5, idadeDias/meiaVidaDias)
}

type eventoValidado struct {
	Evento
	data  time.Time
	idade float64 // dias até a referência
}

func Avaliar(entrada HistoricoEntrada) (Resultado, error) {
	if strings.TrimSpace(entrada.DataReferencia) == "" {
		return Resultado{}, fmt.Errorf("data_referencia é obrigatória (AAAA-MM-DD)")
	}
	ref, err := time.Parse("2006-01-02", entrada.DataReferencia)
	if err != nil {
		return Resultado{}, fmt.Errorf("data_referencia inválida %q (use AAAA-MM-DD)", entrada.DataReferencia)
	}
	meiaVida := entrada.MeiaVidaDias
	if meiaVida == 0 {
		meiaVida = meiaVidaPadraoDias
	}
	if meiaVida < 1 || meiaVida > 3650 {
		return Resultado{}, fmt.Errorf("meia_vida_dias fora do intervalo 1–3650: %v", entrada.MeiaVidaDias)
	}
	if len(entrada.Agentes) == 0 {
		return Resultado{}, fmt.Errorf("nenhum agente no histórico")
	}
	conhecidos := map[string]bool{}
	for _, a := range entrada.Agentes {
		nome := strings.TrimSpace(a.Nome)
		if nome == "" {
			return Resultado{}, fmt.Errorf("agente sem nome")
		}
		if conhecidos[nome] {
			return Resultado{}, fmt.Errorf("agente duplicado: %s", nome)
		}
		conhecidos[nome] = true
	}

	porAgente := map[string][]eventoValidado{}
	for i, ev := range entrada.Eventos {
		if !conhecidos[ev.Agente] {
			return Resultado{}, fmt.Errorf("evento %d: agente desconhecido %q", i+1, ev.Agente)
		}
		if strings.TrimSpace(ev.Avaliador) == "" {
			return Resultado{}, fmt.Errorf("evento %d: avaliador vazio", i+1)
		}
		if _, ok := valorEntrega(ev.Resultado); !ok {
			return Resultado{}, fmt.Errorf("evento %d: resultado inválido %q (use no_prazo, atrasada ou falha)", i+1, ev.Resultado)
		}
		if ev.Nota < 0 || ev.Nota > 5 {
			return Resultado{}, fmt.Errorf("evento %d: nota fora de 1–5: %d", i+1, ev.Nota)
		}
		data, err := time.Parse("2006-01-02", ev.Data)
		if err != nil {
			return Resultado{}, fmt.Errorf("evento %d: data inválida %q (use AAAA-MM-DD)", i+1, ev.Data)
		}
		idade := ref.Sub(data).Hours() / 24
		if idade < 0 {
			return Resultado{}, fmt.Errorf("evento %d: data %s depois da referência %s", i+1, ev.Data, entrada.DataReferencia)
		}
		porAgente[ev.Agente] = append(porAgente[ev.Agente],
			eventoValidado{Evento: ev, data: data, idade: idade})
	}

	var fichas []Ficha
	var alertas []Alerta
	for _, a := range entrada.Agentes {
		nome := strings.TrimSpace(a.Nome)
		eventos := porAgente[nome]
		sort.SliceStable(eventos, func(i, j int) bool {
			if !eventos[i].data.Equal(eventos[j].data) {
				return eventos[i].data.Before(eventos[j].data)
			}
			return eventos[i].Avaliador < eventos[j].Avaliador
		})

		ficha := Ficha{Nome: nome, Eventos: len(eventos)}
		avaliadores := map[string]bool{}
		var somaPesos, somaValores, somaNotas float64
		var comNota int
		var validos []eventoValidado
		for _, ev := range eventos {
			if ev.Avaliador == nome {
				// Autoavaliação não entra no escore — e vira alerta.
				ficha.Autoavaliacoes++
				continue
			}
			validos = append(validos, ev)
			avaliadores[ev.Avaliador] = true
			entrega, _ := valorEntrega(ev.Resultado)
			valor := entrega
			if ev.Nota > 0 {
				valor = pesoEntrega*entrega + pesoNota*float64(ev.Nota-1)/4
				somaNotas += float64(ev.Nota)
				comNota++
			}
			peso := PesoDecaimento(ev.idade, meiaVida)
			somaPesos += peso
			somaValores += peso * valor
			switch ev.Resultado {
			case "no_prazo":
				ficha.NoPrazo++
			case "atrasada":
				ficha.Atrasadas++
			case "falha":
				ficha.Falhas++
			}
			if ev.Data > ficha.UltimoEvento {
				ficha.UltimoEvento = ev.Data
			}
		}
		ficha.EventosValidos = len(validos)
		ficha.Avaliadores = len(avaliadores)
		if ficha.EventosValidos > 0 {
			ficha.TaxaNoPrazoPct = arred1(100 * float64(ficha.NoPrazo) / float64(ficha.EventosValidos))
		}
		if comNota > 0 {
			ficha.NotaMedia = arred1(somaNotas / float64(comNota))
		}
		if somaPesos > 0 {
			ficha.EscoreBruto = arred1(100 * somaValores / somaPesos)
		}

		meus := detectarManipulacao(nome, validos, ficha.Autoavaliacoes)
		ficha.Alertas = len(meus)
		alertas = append(alertas, meus...)
		ficha.Desconto = math.Min(descontoMaximo, descontoPorAlerta*float64(len(meus)))
		ficha.Escore = arred1(math.Max(0, ficha.EscoreBruto-ficha.Desconto))
		ficha.Carimbo = CarimboDe(ficha.Escore, ficha.EventosValidos)
		fichas = append(fichas, ficha)
	}

	sort.SliceStable(fichas, func(i, j int) bool {
		if fichas[i].Escore != fichas[j].Escore {
			return fichas[i].Escore > fichas[j].Escore
		}
		if fichas[i].EventosValidos != fichas[j].EventosValidos {
			return fichas[i].EventosValidos > fichas[j].EventosValidos
		}
		return fichas[i].Nome < fichas[j].Nome
	})
	for i := range fichas {
		fichas[i].Posicao = i + 1
	}
	sort.SliceStable(alertas, func(i, j int) bool {
		if alertas[i].Agente != alertas[j].Agente {
			return alertas[i].Agente < alertas[j].Agente
		}
		return alertas[i].Tipo < alertas[j].Tipo
	})
	if alertas == nil {
		alertas = []Alerta{}
	}

	return Resultado{
		Simulacao:      true,
		Aviso:          avisoSimulacao,
		DataReferencia: entrada.DataReferencia,
		MeiaVidaDias:   meiaVida,
		Ranking:        fichas,
		Alertas:        alertas,
	}, nil
}

// detectarManipulacao roda as três regras simples da caderneta sobre os
// eventos válidos (autoavaliações já fora do escore, mas contadas).
func detectarManipulacao(nome string, validos []eventoValidado, autoavaliacoes int) []Alerta {
	var alertas []Alerta
	if autoavaliacoes > 0 {
		alertas = append(alertas, Alerta{
			Tipo:   "autoavaliacao",
			Agente: nome,
			Detalhe: fmt.Sprintf("%d autoavaliação(ões) ignorada(s) no escore — ninguém carimba a própria página",
				autoavaliacoes),
		})
	}

	// Rajada: 4+ notas máximas do mesmo avaliador em até 14 dias.
	maximasPorAvaliador := map[string][]eventoValidado{}
	for _, ev := range validos {
		if ev.Nota == 5 {
			maximasPorAvaliador[ev.Avaliador] = append(maximasPorAvaliador[ev.Avaliador], ev)
		}
	}
	avaliadores := make([]string, 0, len(maximasPorAvaliador))
	for av := range maximasPorAvaliador {
		avaliadores = append(avaliadores, av)
	}
	sort.Strings(avaliadores)
	for _, av := range avaliadores {
		evs := maximasPorAvaliador[av] // já em ordem de data
		for i := 0; i+3 < len(evs); i++ {
			span := evs[i+3].data.Sub(evs[i].data).Hours() / 24
			if span <= 14 {
				alertas = append(alertas, Alerta{
					Tipo:   "rajada_notas_maximas",
					Agente: nome,
					Detalhe: fmt.Sprintf("4+ notas 5 de %s em %.0f dia(s) (%s a %s) — fiado bom demais, conferir",
						av, span, evs[i].Data, evs[i+3].Data),
				})
				break
			}
		}
	}

	// Sequência: 5+ notas idênticas seguidas (ordem cronológica).
	sequencia, notaSeq := 0, 0
	for _, ev := range validos {
		if ev.Nota == 0 {
			sequencia, notaSeq = 0, 0
			continue
		}
		if ev.Nota == notaSeq {
			sequencia++
		} else {
			sequencia, notaSeq = 1, ev.Nota
		}
		if sequencia == 5 {
			alertas = append(alertas, Alerta{
				Tipo:   "notas_identicas_em_sequencia",
				Agente: nome,
				Detalhe: fmt.Sprintf("5 notas %d seguidas sem variar — anotação com cara de cópia",
					notaSeq),
			})
			break
		}
	}
	return alertas
}
