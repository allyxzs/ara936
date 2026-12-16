package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha o ranking da demo como página de caderneta:
// papel pautado, margem vermelha, furos da espiral, barra de escore
// por agente e o carimbo de confiança. Determinístico byte a byte.
func GraficoSVG() string {
	r, err := Avaliar(HistoricoDemo())
	if err != nil {
		panic(err)
	}
	const largura, margemEsq, margemDir, topo, alturaLinha = 820, 190, 150, 96, 62
	altura := topo + len(r.Ranking)*alturaLinha + 64
	escala := float64(largura-margemEsq-margemDir) / 100.0
	corCarimbo := map[string]string{
		"CONFIO": "#2e7d46", "PODE FIAR": "#4a7d2e",
		"DE OLHO": "#b07d1e", "NÃO FIO": "#b03a2e", "SEM HISTÓRICO": "#777777",
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#f7efdb"/>` + "\n")
	// pautas azuis e margem vermelha da caderneta
	for y := 44; y < altura-20; y += 31 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="%d" y2="%d" stroke="#b9cbe0" stroke-width="1"/>`+"\n", y, largura, y)
	}
	fmt.Fprintf(&b, `<line x1="64" y1="0" x2="64" y2="%d" stroke="#d98a80" stroke-width="2"/>`+"\n", altura)
	// furos da espiral
	for y := 52; y < altura-30; y += 62 {
		fmt.Fprintf(&b, `<circle cx="30" cy="%d" r="10" fill="#e9dcbc" stroke="#c9b98d" stroke-width="2"/>`+"\n", y)
		fmt.Fprintf(&b, `<path d="M14 %d q16 -14 32 0" fill="none" stroke="#8a7a52" stroke-width="3"/>`+"\n", y)
	}
	fmt.Fprintf(&b, `<text x="84" y="40" font-family="Georgia,serif" font-size="23" fill="#3a2e1c">ARA 936 · Caderneta de fiado — reputação dos agentes</text>`+"\n")
	fmt.Fprintf(&b, `<text x="84" y="64" font-family="monospace" font-size="12" fill="#7a6a4a">referência %s · meia-vida %.0f dias · agentes fictícios, simulação</text>`+"\n",
		r.DataReferencia, r.MeiaVidaDias)
	// grade do escore
	for _, v := range []int{0, 25, 50, 70, 85, 100} {
		x := float64(margemEsq) + float64(v)*escala
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#d8c9a3" stroke-width="1" stroke-dasharray="3 4"/>`+"\n",
			x, topo-14, x, topo+len(r.Ranking)*alturaLinha)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="10" fill="#7a6a4a" text-anchor="middle">%d</text>`+"\n",
			x, topo+len(r.Ranking)*alturaLinha+20, v)
	}
	for i, f := range r.Ranking {
		y := topo + i*alturaLinha
		fmt.Fprintf(&b, `<text x="84" y="%d" font-family="Georgia,serif" font-size="17" fill="#3a2e1c">%d. %s</text>`+"\n",
			y+22, f.Posicao, f.Nome)
		fmt.Fprintf(&b, `<text x="84" y="%d" font-family="monospace" font-size="11" fill="#7a6a4a">%d entregas · %.1f%% no prazo</text>`+"\n",
			y+40, f.EventosValidos, f.TaxaNoPrazoPct)
		w := f.Escore * escala
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="20" rx="3" fill="%s" fill-opacity="0.75"/>`+"\n",
			margemEsq, y+4, w, corCarimbo[f.Carimbo])
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="13" fill="#3a2e1c">%.1f</text>`+"\n",
			float64(margemEsq)+w+8, y+20, f.Escore)
		// carimbo torto, como carimbo de verdade
		cx := largura - 82
		fmt.Fprintf(&b, `<g transform="rotate(-7 %d %d)"><rect x="%d" y="%d" width="128" height="30" rx="4" fill="none" stroke="%s" stroke-width="2.5"/>`+
			`<text x="%d" y="%d" font-family="monospace" font-size="15" font-weight="bold" fill="%s" text-anchor="middle">%s</text></g>`+"\n",
			cx, y+18, cx-64, y+3, corCarimbo[f.Carimbo], cx, y+24, corCarimbo[f.Carimbo], f.Carimbo)
		if f.Alertas > 0 {
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="11" fill="#b03a2e">⚠ %d alerta(s) · desconto %.0f</text>`+"\n",
				margemEsq, y+42, f.Alertas, f.Desconto)
		}
	}
	fmt.Fprintf(&b, `<text x="84" y="%d" font-family="monospace" font-size="11" fill="#7a6a4a">CONFIO ≥85 · PODE FIAR ≥70 · DE OLHO ≥50 · NÃO FIO &lt;50 · escore com decaimento temporal</text>`+"\n",
		altura-16)
	b.WriteString("</svg>\n")
	return b.String()
}
