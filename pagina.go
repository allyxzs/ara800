package main

// A interface é uma MESA DE LUZ de fotógrafo: sala escura, tampo
// luminoso no centro com a imagem sobre ele, tiras de filme com
// perfurações nas laterais, lupa que segue o mouse e a paleta como
// tiras de teste de laboratório. Sem CDN, sem fonte externa.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 800 — Estúdio de Imagens · mesa de luz</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; background:#100e0c; color:#e8dfc9;
         font-family: Georgia, "Times New Roman", serif; }
  .sala { max-width:1180px; margin:0 auto; padding:18px 14px 30px; }
  .placa { display:flex; justify-content:space-between; align-items:baseline;
           border-bottom:1px solid #3a332a; padding-bottom:8px; }
  .placa h1 { font-size:24px; margin:0; letter-spacing:.04em; }
  .placa h1 b { color:#f2c14e; }
  .placa span { font-family:ui-monospace, Menlo, monospace; font-size:12px; color:#a99a7d; }
  .bancada { display:grid; grid-template-columns:64px 1fr 64px; gap:12px; margin-top:16px; }
  /* tiras de filme */
  .filme { background:#1c1915; border:1px solid #332c22; border-radius:6px;
           padding:10px 0; display:flex; flex-direction:column; align-items:center; gap:14px; }
  .quadro { width:40px; height:30px; border-radius:2px; cursor:pointer;
            border:2px solid transparent; background-size:cover; }
  .quadro.ativo { border-color:#f2c14e; }
  .quadro small { display:block; margin-top:32px; text-align:center;
                  font-family:ui-monospace, monospace; font-size:9px; color:#a99a7d; }
  .perfuracao { width:44px; display:flex; justify-content:space-between; }
  .perfuracao i { width:8px; height:6px; background:#0a0908; border-radius:2px; display:block; }
  /* tampo luminoso */
  .mesa { background:radial-gradient(ellipse at 50% 42%, #fdf6df 0%, #f1e5c4 62%, #d9c89e 100%);
          border:10px solid #2a251e; border-radius:14px; padding:26px 30px 18px;
          box-shadow:0 0 64px rgba(242,193,78,.28), inset 0 0 40px rgba(160,130,70,.35);
          position:relative; }
  .mesa::before,.mesa::after { content:""; position:absolute; top:8px; width:64px; height:18px;
          background:rgba(230,220,190,.75); transform:rotate(-3deg); }
  .mesa::before { left:22px; } .mesa::after { right:22px; transform:rotate(3deg); }
  #palco { position:relative; width:640px; max-width:100%; margin:0 auto; }
  #tela { width:100%; display:block; border:1px solid #b7a67f; cursor:crosshair;
          box-shadow:0 6px 22px rgba(90,70,30,.35); }
  #lupa { position:absolute; width:150px; height:150px; border-radius:50%;
          border:7px solid #3a332a; box-shadow:0 10px 26px rgba(0,0,0,.45), inset 0 0 0 2px #c9b98d;
          pointer-events:none; display:none; background-repeat:no-repeat; }
  #lupa::after { content:""; position:absolute; right:-34px; bottom:-30px; width:52px; height:12px;
          background:#3a332a; border-radius:6px; transform:rotate(42deg); }
  .legenda { text-align:center; color:#5d4f33; font-style:italic; margin:12px 0 2px; font-size:15px; }
  /* controles de laboratório */
  .controles { display:grid; grid-template-columns:1fr 1fr 1.2fr; gap:14px; margin-top:16px; }
  .caixa { background:#1a1712; border:1px solid #332c22; border-radius:8px; padding:12px 16px; }
  .caixa h2 { font-size:13px; letter-spacing:.18em; text-transform:uppercase;
              color:#cbbfa3; margin:0 0 10px; font-weight:normal; }
  .caixa label { display:flex; justify-content:space-between; font-size:14px; margin:8px 0 2px; }
  .caixa output { font-family:ui-monospace, monospace; color:#f2c14e; }
  input[type=range] { width:100%; accent-color:#f2c14e; }
  .filtros { display:flex; flex-wrap:wrap; gap:7px; }
  .filtros button { background:#26211a; color:#e8dfc9; border:1px solid #4a4032;
          border-radius:20px; padding:6px 13px; font-family:inherit; font-size:14px; cursor:pointer; }
  .filtros button:hover, .filtros button.ativo { background:#f2c14e; color:#241d10; border-color:#f2c14e; }
  /* tiras de teste da paleta */
  .tiras { display:flex; gap:6px; }
  .tira { flex:1; height:64px; border-radius:3px; cursor:pointer; position:relative;
          border:1px solid rgba(0,0,0,.4); }
  .tira span { position:absolute; left:0; right:0; bottom:-20px; text-align:center;
          font-family:ui-monospace, monospace; font-size:10px; color:#a99a7d; }
  .caixa .tiras { margin-bottom:22px; }
  #parecer { font-family:ui-monospace, monospace; font-size:12.5px; line-height:1.75; color:#d8cbae; }
  #aviso { min-height:20px; color:#f2c14e; font-style:italic; margin-top:10px; }
  footer { margin-top:18px; font-size:13px; color:#8d7f63; text-align:center; }
  @media (max-width:820px){ .controles{grid-template-columns:1fr;} .bancada{grid-template-columns:44px 1fr 44px;} }
</style>
</head>
<body>
<div class="sala">
  <div class="placa">
    <h1>ARA <b>800</b> — Estúdio de Imagens</h1>
    <span>mesa de luz · 127.0.0.1:8000 · nada sai da máquina</span>
  </div>

  <div class="bancada">
    <div class="filme" id="filme-esq"></div>
    <div class="mesa">
      <div id="palco">
        <canvas id="tela" width="640" height="480"></canvas>
        <div id="lupa"></div>
      </div>
      <p class="legenda" id="legenda">paisagem procedural da demo — passe a lupa sobre a imagem</p>
    </div>
    <div class="filme" id="filme-dir"></div>
  </div>

  <div class="controles">
    <div class="caixa">
      <h2>Revelação</h2>
      <label>Brilho <output id="o-brilho">0</output></label>
      <input type="range" id="brilho" min="-100" max="100" value="0">
      <label>Contraste <output id="o-contraste">0</output></label>
      <input type="range" id="contraste" min="-100" max="100" value="0">
      <div id="aviso"></div>
    </div>
    <div class="caixa">
      <h2>Banhos (filtros do servidor)</h2>
      <div class="filtros" id="filtros"></div>
      <h2 style="margin-top:16px">Parecer da mesa</h2>
      <div id="parecer">revelando…</div>
    </div>
    <div class="caixa">
      <h2>Tiras de teste — paleta dominante</h2>
      <div class="tiras" id="paleta"></div>
      <p style="font-size:13.5px;color:#a99a7d;margin:0">Clique numa tira para copiar o hexadecimal.
      A paleta vem da quantização de 4 bits por canal feita pelo código Go.</p>
    </div>
  </div>
  <footer>Criação e edição de imagens com direção de arte — local e privado, Go só com a biblioteca padrão.</footer>
</div>

<script>
"use strict";
const tela = document.getElementById("tela"), ctx = tela.getContext("2d");
const lupa = document.getElementById("lupa"), palco = document.getElementById("palco");
const aviso = document.getElementById("aviso"), legenda = document.getElementById("legenda");
let original = null; // ImageData da imagem atual sem ajustes

function desenhar(img) {
  ctx.drawImage(img, 0, 0, tela.width, tela.height);
  original = ctx.getImageData(0, 0, tela.width, tela.height);
  lupa.style.backgroundImage = "url(" + tela.toDataURL() + ")";
}
function carregar(url, rotulo) {
  const img = new Image();
  img.onload = () => { desenhar(img); aplicarAjustes(); legenda.textContent = rotulo; };
  img.src = url;
}
// brilho/contraste no cliente, mesma fórmula do núcleo Go
function aplicarAjustes() {
  if (!original) return;
  const brilho = +document.getElementById("brilho").value;
  const contraste = +document.getElementById("contraste").value;
  document.getElementById("o-brilho").textContent = brilho;
  document.getElementById("o-contraste").textContent = contraste;
  const fator = contraste === 0 ? 1 : (259 * (contraste + 255)) / (255 * (259 - contraste));
  const dados = new ImageData(new Uint8ClampedArray(original.data), tela.width, tela.height);
  const d = dados.data;
  for (let i = 0; i < d.length; i += 4) {
    for (let k = 0; k < 3; k++) d[i + k] = fator * (d[i + k] - 128) + 128 + brilho * 2.55;
  }
  ctx.putImageData(dados, 0, 0);
  lupa.style.backgroundImage = "url(" + tela.toDataURL() + ")";
}
document.getElementById("brilho").addEventListener("input", aplicarAjustes);
document.getElementById("contraste").addEventListener("input", aplicarAjustes);

// lupa que segue o mouse, ampliando 2,4×
palco.addEventListener("mousemove", (e) => {
  const r = tela.getBoundingClientRect();
  const x = e.clientX - r.left, y = e.clientY - r.top;
  const zoom = 2.4;
  lupa.style.display = "block";
  lupa.style.left = (x - 75) + "px";
  lupa.style.top = (y - 75) + "px";
  lupa.style.backgroundSize = (r.width * zoom) + "px " + (r.height * zoom) + "px";
  lupa.style.backgroundPosition = (-(x * zoom - 75)) + "px " + (-(y * zoom - 75)) + "px";
});
palco.addEventListener("mouseleave", () => lupa.style.display = "none");

// tiras de filme + botões de filtro chamando a API local
const FILTROS = ["original","cinza","sepia","inverter","brilho","contraste","desfoque","bordas"];
const esq = document.getElementById("filme-esq"), dir = document.getElementById("filme-dir");
const botoes = document.getElementById("filtros");
function perf() { const p = document.createElement("div"); p.className = "perfuracao";
  p.innerHTML = "<i></i><i></i>"; return p; }
FILTROS.forEach((nome, i) => {
  const url = nome === "original" ? "/api/imagem.png" : "/api/filtro/" + nome + ".png";
  const q = document.createElement("div");
  q.className = "quadro" + (i === 0 ? " ativo" : "");
  q.style.backgroundImage = "url(" + url + ")";
  q.title = nome; q.innerHTML = "<small>" + nome + "</small>";
  q.onclick = () => escolher(nome, url, q);
  (i % 2 ? dir : esq).append(perf(), q);
  const b = document.createElement("button");
  b.textContent = nome; if (i === 0) b.className = "ativo";
  b.onclick = () => escolher(nome, url, q);
  botoes.appendChild(b);
});
function escolher(nome, url, quadro) {
  document.querySelectorAll(".quadro").forEach(q => q.classList.toggle("ativo", q === quadro));
  document.querySelectorAll("#filtros button").forEach(b =>
    b.classList.toggle("ativo", b.textContent === nome));
  carregar(url, nome === "original" ? "paisagem procedural da demo (320×240)"
                                   : "banho de " + nome + " — filtro aplicado pelo servidor Go");
}

// parecer + paleta vindos da API
fetch("/api/demo").then(r => r.json()).then(d => {
  const a = d.analise;
  document.getElementById("parecer").innerHTML =
    a.largura + "×" + a.altura + " · " + a.coresUnicas + " cores únicas<br>" +
    "médias RGB " + a.mediaR + " / " + a.mediaG + " / " + a.mediaB + "<br>" +
    "luminância média " + a.luminanciaMedia + " · picos R" + a.picoR + " G" + a.picoG + " B" + a.picoB + "<br>" +
    "assinatura " + a.assinatura;
  const paleta = document.getElementById("paleta");
  a.paleta.forEach(amostra => {
    const tira = document.createElement("div");
    tira.className = "tira";
    tira.style.background = amostra.hex;
    tira.title = amostra.hex + " · " + amostra.percentual + "% dos pixels";
    tira.innerHTML = "<span>" + amostra.hex + "<br>" + amostra.percentual + "%</span>";
    tira.onclick = () => {
      if (navigator.clipboard) navigator.clipboard.writeText(amostra.hex);
      aviso.textContent = amostra.hex + " copiado para a área de transferência.";
    };
    paleta.appendChild(tira);
  });
}).catch(() => aviso.textContent = "não consegui falar com a API local.");

carregar("/api/imagem.png", "paisagem procedural da demo — passe a lupa sobre a imagem");
</script>
</body>
</html>
`
