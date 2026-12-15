package main

// Núcleo do ARA 553 Mercados de Bairro: estoque, validade, promoções e
// fiado controlado. Só biblioteca padrão, 100% local.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)

const versao = "1.0.0"
const validadeAlertaDias = 7
const fiadoAtrasoDias = 30

type Produto struct {
	Nome     string  `json:"nome"`
	Estoque  int     `json:"estoque"`
	Minimo   int     `json:"minimo"`
	Validade string  `json:"validade"`
	Preco    float64 `json:"preco"`
	Custo    float64 `json:"custo"`
}

type Promocao struct {
	Produto     string  `json:"produto"`
	DescontoPct float64 `json:"desconto_pct"`
}

type Fiado struct {
	Cliente string  `json:"cliente"`
	Saldo   float64 `json:"saldo"`
	Limite  float64 `json:"limite"`
	Dias    int     `json:"dias"`
}

type Mercado struct {
	Nome      string     `json:"mercado"`
	Hoje      string     `json:"hoje"`
	Produtos  []Produto  `json:"produtos"`
	Promocoes []Promocao `json:"promocoes"`
	Fiado     []Fiado    `json:"fiado"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

func dadosDemo() Mercado {
	return Mercado{
		Nome: "Mercadinho Boa Praça (fictício)",
		Hoje: "2026-12-15",
		Produtos: []Produto{
			{"Arroz branco 5 kg", 18, 12, "2027-03-01", 24.90, 17.50},
			{"Leite integral 1 L", 42, 30, "2026-12-19", 5.49, 3.90},
			{"Queijo muçarela kg", 7, 10, "2026-12-20", 42.90, 31.00},
			{"Iogurte natural", 25, 20, "2026-12-17", 4.29, 2.60},
			{"Café torrado 500 g", 9, 12, "2027-01-15", 21.90, 14.80},
			{"Biscoito recheado", 60, 24, "2026-12-14", 3.99, 2.20},
			{"Azeite 500 ml", 5, 6, "2027-06-01", 39.90, 28.40},
			{"Ovos (dúzia)", 33, 18, "2026-12-23", 13.50, 8.70},
		},
		Promocoes: []Promocao{
			{"Queijo muçarela kg", 15},
			{"Café torrado 500 g", 10},
			{"Iogurte natural", 20},
		},
		Fiado: []Fiado{
			{"Dona Marta", 186.40, 200, 12},
			{"Seu Jorge", 243.90, 200, 41},
			{"Paula", 58.20, 150, 5},
			{"Rafael", 129.00, 120, 18},
		},
	}
}

type ProdutoAnalise struct {
	Nome              string  `json:"nome"`
	Estoque           int     `json:"estoque"`
	Minimo            int     `json:"minimo"`
	Validade          string  `json:"validade"`
	DiasValidade      int     `json:"dias_validade"`
	SituacaoValidade  string  `json:"situacao_validade"` // vencido | vence_em_breve | ok
	EstoqueBaixo      bool    `json:"estoque_baixo"`
	ReposicaoSugerida int     `json:"reposicao_sugerida"`
	Preco             float64 `json:"preco"`
	ValorEstoque      float64 `json:"valor_estoque_custo"`
}

type PromocaoAnalise struct {
	Produto     string  `json:"produto"`
	DescontoPct float64 `json:"desconto_pct"`
	PrecoDe     float64 `json:"preco_de"`
	PrecoPor    float64 `json:"preco_por"`
}

type FiadoAnalise struct {
	Cliente     string  `json:"cliente"`
	Saldo       float64 `json:"saldo"`
	Limite      float64 `json:"limite"`
	Dias        int     `json:"dias"`
	AcimaLimite bool    `json:"acima_do_limite"`
	Atrasado    bool    `json:"atrasado"`
	Disponivel  float64 `json:"disponivel"`
}

type Resumo struct {
	Mercado          string            `json:"mercado"`
	Hoje             string            `json:"hoje"`
	Produtos         []ProdutoAnalise  `json:"produtos"`
	Vencidos         []string          `json:"vencidos"`
	VencemEmBreve    []string          `json:"vencem_em_breve"`
	EstoqueBaixo     []string          `json:"estoque_baixo"`
	ValorEstoque     float64           `json:"valor_estoque_custo"`
	Promocoes        []PromocaoAnalise `json:"promocoes"`
	Fiado            []FiadoAnalise    `json:"fiado"`
	FiadoTotal       float64           `json:"fiado_total"`
	FiadoAcimaLimite []string          `json:"fiado_acima_do_limite"`
	Alertas          []string          `json:"alertas"`
}

func analisar(m Mercado) (Resumo, error) {
	hoje, err := time.Parse("2006-01-02", m.Hoje)
	if err != nil {
		return Resumo{}, fmt.Errorf("campo 'hoje' precisa ser AAAA-MM-DD: %q", m.Hoje)
	}
	if len(m.Produtos) == 0 {
		return Resumo{}, fmt.Errorf("lista 'produtos' vazia")
	}
	resumo := Resumo{Mercado: m.Nome, Hoje: m.Hoje,
		Vencidos: []string{}, VencemEmBreve: []string{}, EstoqueBaixo: []string{},
		FiadoAcimaLimite: []string{}, Alertas: []string{}}
	precos := map[string]float64{}
	for _, p := range m.Produtos {
		if p.Nome == "" || p.Estoque < 0 || p.Minimo < 0 || p.Preco <= 0 {
			return Resumo{}, fmt.Errorf("produto inválido: %+v", p)
		}
		validade, err := time.Parse("2006-01-02", p.Validade)
		if err != nil {
			return Resumo{}, fmt.Errorf("validade inválida em %q: %q", p.Nome, p.Validade)
		}
		dias := int(validade.Sub(hoje).Hours() / 24)
		situacao := "ok"
		switch {
		case dias < 0:
			situacao = "vencido"
			resumo.Vencidos = append(resumo.Vencidos, p.Nome)
			resumo.Alertas = append(resumo.Alertas,
				fmt.Sprintf("VENCIDO há %d dia(s): %s (%d un na prateleira)", -dias, p.Nome, p.Estoque))
		case dias <= validadeAlertaDias:
			situacao = "vence_em_breve"
			resumo.VencemEmBreve = append(resumo.VencemEmBreve, p.Nome)
			resumo.Alertas = append(resumo.Alertas,
				fmt.Sprintf("vence em %d dia(s): %s (%d un)", dias, p.Nome, p.Estoque))
		}
		baixo := p.Estoque < p.Minimo
		reposicao := 0
		if baixo {
			reposicao = 2*p.Minimo - p.Estoque
			resumo.EstoqueBaixo = append(resumo.EstoqueBaixo, p.Nome)
		}
		valor := r2(float64(p.Estoque) * p.Custo)
		resumo.ValorEstoque = r2(resumo.ValorEstoque + valor)
		precos[p.Nome] = p.Preco
		resumo.Produtos = append(resumo.Produtos, ProdutoAnalise{
			Nome: p.Nome, Estoque: p.Estoque, Minimo: p.Minimo,
			Validade: p.Validade, DiasValidade: dias, SituacaoValidade: situacao,
			EstoqueBaixo: baixo, ReposicaoSugerida: reposicao,
			Preco: r2(p.Preco), ValorEstoque: valor,
		})
	}
	for _, promo := range m.Promocoes {
		preco, existe := precos[promo.Produto]
		if !existe {
			return Resumo{}, fmt.Errorf("promoção de produto inexistente: %q", promo.Produto)
		}
		if promo.DescontoPct <= 0 || promo.DescontoPct >= 100 {
			return Resumo{}, fmt.Errorf("desconto inválido para %q: %v%%", promo.Produto, promo.DescontoPct)
		}
		resumo.Promocoes = append(resumo.Promocoes, PromocaoAnalise{
			Produto: promo.Produto, DescontoPct: promo.DescontoPct,
			PrecoDe: r2(preco), PrecoPor: r2(preco * (1 - promo.DescontoPct/100)),
		})
	}
	for _, f := range m.Fiado {
		if f.Cliente == "" || f.Saldo < 0 || f.Limite <= 0 {
			return Resumo{}, fmt.Errorf("fiado inválido: %+v", f)
		}
		acima := f.Saldo > f.Limite
		atrasado := f.Dias > fiadoAtrasoDias
		if acima {
			resumo.FiadoAcimaLimite = append(resumo.FiadoAcimaLimite, f.Cliente)
			resumo.Alertas = append(resumo.Alertas,
				fmt.Sprintf("fiado acima do limite: %s deve R$ %.2f (limite R$ %.2f)", f.Cliente, f.Saldo, f.Limite))
		}
		if atrasado {
			resumo.Alertas = append(resumo.Alertas,
				fmt.Sprintf("fiado atrasado: %s há %d dias sem acertar", f.Cliente, f.Dias))
		}
		resumo.FiadoTotal = r2(resumo.FiadoTotal + f.Saldo)
		resumo.Fiado = append(resumo.Fiado, FiadoAnalise{
			Cliente: f.Cliente, Saldo: r2(f.Saldo), Limite: r2(f.Limite), Dias: f.Dias,
			AcimaLimite: acima, Atrasado: atrasado,
			Disponivel: r2(math.Max(0, f.Limite-f.Saldo)),
		})
	}
	sort.Slice(resumo.Fiado, func(i, j int) bool { return resumo.Fiado[i].Saldo > resumo.Fiado[j].Saldo })
	return resumo, nil
}

func carregarMercado(caminho string) (Mercado, error) {
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		return Mercado{}, err
	}
	var m Mercado
	if err := json.Unmarshal(conteudo, &m); err != nil {
		return Mercado{}, fmt.Errorf("JSON inválido em %s: %w", caminho, err)
	}
	return m, nil
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

// graficoSVG: estoque atual (barra) contra o mínimo (marca), por produto.
func graficoSVG(m Mercado) (string, error) {
	resumo, err := analisar(m)
	if err != nil {
		return "", err
	}
	itens := resumo.Produtos
	largura, altura := 760, 76+36*len(itens)
	maximo := 1.0
	for _, i := range itens {
		maximo = math.Max(maximo, math.Max(float64(i.Estoque), float64(i.Minimo)))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", largura, altura, largura, altura)
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#fdf8ec\"/>\n")
	b.WriteString("<text x=\"24\" y=\"34\" font-family=\"Georgia,serif\" font-size=\"20\" fill=\"#4a3620\">Estoque atual x mínimo (marca vermelha)</text>\n")
	for idx, item := range itens {
		y := 54 + idx*36
		barra := 320 * float64(item.Estoque) / maximo
		marca := 280 + 320*float64(item.Minimo)/maximo
		cor := "#5b8c5a"
		if item.SituacaoValidade == "vencido" {
			cor = "#b3402e"
		} else if item.EstoqueBaixo {
			cor = "#e8a13a"
		}
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#4a3620\">%s</text>\n", y+16, esc(item.Nome))
		fmt.Fprintf(&b, "<rect x=\"280\" y=\"%d\" width=\"%.1f\" height=\"20\" fill=\"%s\"/>\n", y, barra, cor)
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%d\" x2=\"%.1f\" y2=\"%d\" stroke=\"#b3402e\" stroke-width=\"3\"/>\n", marca, y-3, marca, y+23)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#4a3620\">%d un (mín. %d)</text>\n", 288+barra, y+16, item.Estoque, item.Minimo)
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}
