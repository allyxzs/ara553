<p align="center"><img src="assets/demo.gif" alt="ARA 553 Mercados de Bairro em ação" width="760"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo ARA 553" width="110"></p>

# ARA 553 · Mercados de Bairro

**A prateleira e a caderneta do mercadinho: estoque, validade, promoções e fiado controlado.**

Um assistente completo e privado para mercados de bairro. A interface é uma **prateleira de mercearia de madeira com etiquetas amarelas de preço** (rosa nas promoções, selo vermelho no vencido) e, ao lado, a **caderneta de fiado pautada** com lombada vermelha — quem estourou o limite aparece em vermelho, como no papel.

Família ARA 5xx (Agentes de Domínio) · roda 100% na sua máquina, em
`127.0.0.1:5530`, sem mandar nada para a nuvem, sem conta e sem telemetria.

## O que faz

- **Estoque e validade** — dias para vencer por produto, vencidos e "vence em breve" (até 7 dias) em alerta, valor do estoque a custo.
- **Reposição sugerida** — estoque abaixo do mínimo ganha sugestão de compra (dobro do mínimo menos o atual).
- **Promoções** — desconto % aplicado ao preço, com preço de/por na etiqueta.
- **Fiado controlado** — saldo, limite, disponível, acima do limite e atrasado (mais de 30 dias) por cliente, total da caderneta.
- **CLI + API JSON** — `demo`, `analisar arquivo.json`, `grafico`, `serve`, `--version`; `GET /api/health`, `GET /api/demo`, `POST /api/analisar`. Go só com stdlib.

## Exemplo conferido (demo determinística)

Saída real de `./bin/ara553 demo` com os dados fictícios fixos de
15/12/2026 (resumida):

```text
valor do estoque (custo)  R$ 1.455,10
vencido ................... Biscoito recheado (60 un, venceu há 1 dia)
vencem em breve ........... Leite 1 L (4d) · Queijo muçarela (5d) · Iogurte (2d)
estoque baixo ............. Queijo (repor 13) · Café (repor 15) · Azeite (repor 7)
promoções ................. Queijo -15% → R$ 36,46 · Iogurte -20% → R$ 3,43
fiado total ............... R$ 617,50 · acima do limite: Seu Jorge e Rafael
```

## A interface

<p align="center"><img src="assets/print.png" alt="Print da interface do ARA 553" width="760"></p>

## Gráfico gerado pelo próprio código

<p align="center"><img src="assets/grafico.svg" alt="Gráfico do ARA 553" width="700"></p>

## Como rodar

```bash
./bin/ara553 demo                          # demonstração offline
./bin/ara553 analisar exemplo/mercado.json
./bin/ara553 serve                         # prateleira em 127.0.0.1:5530
```

Depois abra <http://127.0.0.1:5530> no navegador.

## API JSON (só localhost)

- `GET /api/health` → `{"ok":true,"agente":"ara553","porta":5530,...}`
- `GET /api/demo` → dados fictícios + resumo analisado
- `POST /api/analisar` → corpo JSON com `hoje`, `produtos`, `promocoes`, `fiado`

## Testes

```bash
make check        # 5 testes (go test) + vet + demo + gráfico byte a byte
```

`make check` roda os testes, a demo, o comando principal no arquivo de
exemplo e confere o `assets/grafico.svg` byte a byte contra o comando
`grafico`.

## Privacidade

Tudo local: o servidor escuta só em `127.0.0.1`, não há chamadas de rede,
CDN, fontes externas nem telemetria. Seus dados ficam no arquivo JSON que
você apontar.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
