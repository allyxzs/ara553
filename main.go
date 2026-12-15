package main

// CLI do ARA 553 Mercados de Bairro.

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func imprimirJSON(valor any) {
	saida, _ := json.MarshalIndent(valor, "", "  ")
	fmt.Println(string(saida))
}

func main() {
	args := os.Args[1:]
	comando := "demo"
	if len(args) > 0 {
		comando = args[0]
	}
	var err error
	switch comando {
	case "--version", "-V":
		fmt.Println("ara553 " + versao)
	case "demo":
		var resumo Resumo
		resumo, err = analisar(dadosDemo())
		if err == nil {
			imprimirJSON(resumo)
		}
	case "analisar":
		if len(args) < 2 {
			err = fmt.Errorf("uso: ara553 analisar <arquivo.json>")
			break
		}
		var mercado Mercado
		mercado, err = carregarMercado(args[1])
		if err == nil {
			var resumo Resumo
			resumo, err = analisar(mercado)
			if err == nil {
				imprimirJSON(resumo)
			}
		}
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		var svg string
		svg, err = graficoSVG(dadosDemo())
		if err == nil {
			err = os.WriteFile(caminho, []byte(svg), 0o644)
		}
		if err == nil {
			fmt.Println("gráfico gravado em " + caminho)
		}
	case "serve":
		porta := portaPadrao
		for i, a := range args {
			if a == "--porta" && i+1 < len(args) {
				porta, _ = strconv.Atoi(args[i+1])
			}
		}
		err = servir(porta)
	default:
		err = fmt.Errorf("comando desconhecido %q (use demo, analisar, grafico, serve ou --version)", comando)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
