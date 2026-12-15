package main

import (
	"strings"
	"testing"
)

func TestValidadeEEstoque(t *testing.T) {
	resumo, err := analisar(dadosDemo())
	if err != nil {
		t.Fatal(err)
	}
	if len(resumo.Vencidos) != 1 || resumo.Vencidos[0] != "Biscoito recheado" {
		t.Errorf("vencidos inesperados: %v", resumo.Vencidos)
	}
	if len(resumo.VencemEmBreve) != 3 {
		t.Errorf("vencem em breve: %v", resumo.VencemEmBreve)
	}
	if len(resumo.EstoqueBaixo) != 3 {
		t.Errorf("estoque baixo: %v", resumo.EstoqueBaixo)
	}
	for _, p := range resumo.Produtos {
		if p.Nome == "Queijo muçarela kg" && p.ReposicaoSugerida != 13 {
			t.Errorf("reposição do queijo = %d, esperado 13", p.ReposicaoSugerida)
		}
		if p.Nome == "Iogurte natural" && p.DiasValidade != 2 {
			t.Errorf("dias do iogurte = %d, esperado 2", p.DiasValidade)
		}
	}
	if resumo.ValorEstoque != 1455.10 {
		t.Errorf("valor do estoque = %.2f, esperado 1455.10", resumo.ValorEstoque)
	}
}

func TestPromocoes(t *testing.T) {
	resumo, _ := analisar(dadosDemo())
	esperado := map[string]float64{
		"Queijo muçarela kg": 36.46,
		"Café torrado 500 g": 19.71,
		"Iogurte natural":    3.43,
	}
	for _, promo := range resumo.Promocoes {
		if promo.PrecoPor != esperado[promo.Produto] {
			t.Errorf("%s: preço promo %.2f, esperado %.2f",
				promo.Produto, promo.PrecoPor, esperado[promo.Produto])
		}
	}
	m := dadosDemo()
	m.Promocoes = []Promocao{{"Produto fantasma", 10}}
	if _, err := analisar(m); err == nil {
		t.Error("promoção de produto inexistente devia dar erro")
	}
}

func TestFiado(t *testing.T) {
	resumo, _ := analisar(dadosDemo())
	if resumo.FiadoTotal != 617.50 {
		t.Errorf("fiado total = %.2f, esperado 617.50", resumo.FiadoTotal)
	}
	if len(resumo.FiadoAcimaLimite) != 2 {
		t.Errorf("acima do limite: %v", resumo.FiadoAcimaLimite)
	}
	if resumo.Fiado[0].Cliente != "Seu Jorge" || !resumo.Fiado[0].Atrasado {
		t.Errorf("maior fiado devia ser Seu Jorge atrasado: %+v", resumo.Fiado[0])
	}
	alertas := strings.Join(resumo.Alertas, " | ")
	for _, trecho := range []string{"VENCIDO", "Seu Jorge", "Rafael"} {
		if !strings.Contains(alertas, trecho) {
			t.Errorf("alerta %q não encontrado em: %s", trecho, alertas)
		}
	}
}

func TestDemoGraficoDeterministicos(t *testing.T) {
	a, err := graficoSVG(dadosDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := graficoSVG(dadosDemo())
	if a != b {
		t.Error("gráfico não é determinístico")
	}
	if !strings.Contains(a, "Biscoito recheado") {
		t.Error("gráfico sem o biscoito vencido")
	}
}
