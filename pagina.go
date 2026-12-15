package main

// UI-objeto do ARA 553: prateleira de mercearia com etiquetas amarelas de
// preço e, ao lado, a caderneta de fiado pautada.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 553 — Mercados de Bairro · prateleira e caderneta</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#4a3620;
background:repeating-linear-gradient(90deg,#e8dcc4 0 70px,#e0d0ae 70px 140px);
min-height:100vh;padding:26px 14px 44px}
h1{text-align:center;margin:0;font-size:30px;letter-spacing:2px}
.sub{text-align:center;margin:6px 0 20px;font-style:italic;color:#7a5f3d}
.balcao{max-width:1020px;margin:0 auto;display:grid;grid-template-columns:1.5fr 1fr;gap:22px}
@media(max-width:840px){.balcao{grid-template-columns:1fr}}
.prateleiras{background:linear-gradient(#a67c52,#966f45);border:8px solid #7a5636;
border-radius:8px;padding:16px 18px 6px;box-shadow:0 16px 38px rgba(74,54,32,.4)}
.prateleiras h2{color:#fdf8ec;margin:0 0 6px;font-size:19px;letter-spacing:2px}
.prateleira{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;
border-bottom:12px solid #7a5636;padding:12px 2px 14px;margin-bottom:10px;
background:linear-gradient(rgba(0,0,0,.18),transparent 30%)}
.produto{background:#fdf8ec;border-radius:4px;padding:10px 10px 8px;text-align:center;
box-shadow:2px 3px 0 rgba(0,0,0,.25);position:relative}
.produto .nome{font-size:15px;font-weight:bold;min-height:38px}
.etiqueta{display:inline-block;background:#ffd23f;border:1.5px dashed #b8860b;border-radius:3px;
padding:2px 12px;font-size:18px;font-weight:bold;transform:rotate(-2deg);margin:4px 0}
.etiqueta.promo{background:#ff8fa3;border-color:#b3402e}
.produto small{display:block;color:#7a5f3d;font-size:12.5px;line-height:1.45}
.produto .selo{position:absolute;top:-9px;right:-6px;background:#b3402e;color:#fff;
font-size:11px;font-weight:bold;padding:3px 9px;border-radius:10px;transform:rotate(6deg)}
.produto .selo.breve{background:#e8a13a}
.caderneta{background:repeating-linear-gradient(#fffdf4 0 27px,#cfdff0 27px 28px);
border:3px solid #8a6a45;border-left:14px solid #b3402e;border-radius:4px;
padding:16px 18px 18px 22px;box-shadow:0 16px 38px rgba(74,54,32,.35)}
.caderneta h2{margin:0 0 4px;font-size:19px;letter-spacing:2px}
.linha-fiado{display:flex;justify-content:space-between;gap:10px;padding:5px 0;
font-size:15px;border-bottom:1px dotted #b9a888}
.linha-fiado .vermelho{color:#b3402e;font-weight:bold}
.linha{display:flex;justify-content:space-between;gap:12px;padding:6px 2px;
border-bottom:1px dashed #d9c9a3;font-size:15px}
.resumo{max-width:1020px;margin:20px auto 0;background:#fdf8ec;border:3px solid #8a6a45;
border-radius:8px;padding:16px 22px;box-shadow:0 12px 30px rgba(74,54,32,.3)}
textarea{width:100%;height:150px;margin-top:14px;background:#fffdf4;color:#4a3620;
border:1.5px dashed #b9a888;border-radius:4px;padding:10px;font:13px/1.5 monospace}
button{font:inherit;font-size:15px;margin-top:10px;padding:8px 20px;cursor:pointer;
background:#5b8c5a;color:#fdf8ec;border:2px solid #41663f;border-radius:20px;font-weight:bold}
.erro{color:#b3402e}
</style></head><body>
<h1>ARA 553 · MERCADOS DE BAIRRO</h1>
<p class="sub">a prateleira com etiquetas e a caderneta de fiado — só nesta máquina</p>
<div class="balcao">
  <section class="prateleiras">
    <h2>PRATELEIRAS</h2>
    <div class="prateleira" id="produtos">arrumando a prateleira…</div>
  </section>
  <section class="caderneta">
    <h2>CADERNETA DE FIADO</h2>
    <div id="fiado"></div>
  </section>
</div>
<div class="resumo">
  <div id="fechamento"></div>
  <div id="alertas"></div>
  <textarea id="entrada" aria-label="JSON do mercado"></textarea>
  <button id="analisar">Rearrumar a prateleira</button>
  <p id="erro" class="erro"></p>
</div>
<script>
const fmt = v => "R$ " + Number(v).toFixed(2).replace(".", ",");
function desenhar(r) {
  const promos = Object.fromEntries(r.promocoes.map(p => [p.produto, p]));
  document.getElementById("produtos").innerHTML = r.produtos.map(p => {
    const promo = promos[p.nome];
    const selo = p.situacao_validade === "vencido" ? '<span class="selo">VENCIDO</span>'
      : p.situacao_validade === "vence_em_breve" ? '<span class="selo breve">vence já</span>' : "";
    return '<div class="produto">' + selo + '<div class="nome">' + p.nome + '</div>' +
      '<span class="etiqueta' + (promo ? " promo" : "") + '">' + fmt(promo ? promo.preco_por : p.preco) + '</span>' +
      (promo ? '<small>de ' + fmt(promo.preco_de) + ' · -' + promo.desconto_pct + '%</small>' : '') +
      '<small>estoque ' + p.estoque + ' un (mín. ' + p.minimo + ')' +
      (p.estoque_baixo ? ' · repor ' + p.reposicao_sugerida : '') + '</small>' +
      '<small>validade ' + p.validade + ' (' + (p.dias_validade < 0 ? "venceu há " + (-p.dias_validade) + "d" : p.dias_validade + "d") + ')</small></div>';
  }).join("");
  document.getElementById("fiado").innerHTML = r.fiado.map(f =>
    '<div class="linha-fiado"><span>' + f.cliente + ' <small>(' + f.dias + ' dias)</small></span>' +
    '<span class="' + (f.acima_do_limite || f.atrasado ? "vermelho" : "") + '">' + fmt(f.saldo) +
    ' <small>/ ' + fmt(f.limite) + '</small></span></div>').join("") +
    '<div class="linha-fiado"><b>total na caderneta</b><b>' + fmt(r.fiado_total) + '</b></div>';
  document.getElementById("fechamento").innerHTML =
    '<div class="linha"><span>valor do estoque (custo)</span><b>' + fmt(r.valor_estoque_custo) + '</b></div>' +
    '<div class="linha"><span>estoque baixo</span><span>' + (r.estoque_baixo.join(", ") || "nenhum") + '</span></div>' +
    '<div class="linha"><span>promoções ativas</span><span>' + r.promocoes.map(p => p.produto + " -" + p.desconto_pct + "%").join(" · ") + '</span></div>';
  document.getElementById("alertas").innerHTML = r.alertas.map(a =>
    '<div class="linha" style="color:#b3402e"><span>⚠ ' + a + '</span></div>').join("");
}
fetch("/api/demo").then(r => r.json()).then(d => {
  document.getElementById("entrada").value = JSON.stringify(d.dados, null, 2);
  desenhar(d.resumo);
});
document.getElementById("analisar").onclick = async () => {
  const erro = document.getElementById("erro");
  try {
    const dados = JSON.parse(document.getElementById("entrada").value);
    const r = await fetch("/api/analisar", {method: "POST",
      headers: {"Content-Type": "application/json"}, body: JSON.stringify(dados)});
    const corpo = await r.json();
    if (!r.ok) throw new Error(corpo.erro || "erro");
    erro.textContent = "";
    desenhar(corpo);
  } catch (e) { erro.textContent = "Não deu para arrumar: " + e.message; }
};
</script></body></html>
`
