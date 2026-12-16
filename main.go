package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 936 — Reputação de Agentes (caderneta de fiado da mercearia)
Histórico e confiança mensuráveis entre agentes: entregas, prazos e
avaliações com decaimento temporal e detecção de manipulação simples.
Simulação local rotulada — agentes fictícios, sem rede, nada sai da máquina.

Uso:
  ./bin/ara936 demo                       caderneta fictícia (5 agentes)
  ./bin/ara936 avaliar arquivo.json       avalia o histórico do arquivo (JSON)
  ./bin/ara936 grafico [arquivo]          ranking SVG da demo (padrão: stdout)
  ./bin/ara936 serve [--porta N]          caderneta web em 127.0.0.1:9360
  ./bin/ara936 --version                  versão
  ./bin/ara936 --help                     esta ajuda

Formato do histórico (veja exemplo/historico.json):
  {"data_referencia":"2026-12-15","meia_vida_dias":90,
   "agentes":[{"nome":"Prumo"}],
   "eventos":[{"agente":"Prumo","avaliador":"balcao","data":"2026-12-01",
               "resultado":"no_prazo","nota":5}]}
  resultado: no_prazo | atrasada | falha · nota: 1–5 (0 = sem nota)
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara936", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "avaliar":
		if len(args) < 2 {
			return fmt.Errorf("uso: avaliar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada HistoricoEntrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Avaliar(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
