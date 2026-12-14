package main

// A guarita: cena noturna desenhada à mão em CSS/SVG — telhado de zinco,
// parede de tábuas, janela acesa com a silhueta do vigia, lanterna que
// balança no poste e, ao lado, o livro de ocorrências de capa dura onde a
// ronda é registrada. Sem fontes nem CDN externos: tudo offline.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 471 — Vigia de Senhas</title>
<style>
  :root{
    --noite:#0d1626; --noite2:#16263f; --madeira:#6b4a2f; --madeira2:#54381f;
    --papel:#f6eed8; --tinta:#2c3550; --vermelho:#b03a2e; --ambar:#ffb84d;
    --brilho:.55; --cor-luz:#ffb84d;
  }
  *{box-sizing:border-box}
  body{
    margin:0; min-height:100vh; color:#e8eefb;
    font-family:Georgia,"Times New Roman",serif;
    background:
      radial-gradient(2px 2px at 8% 12%, #dfeaff 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 22% 6%, #cfe3ff 50%, transparent 51%),
      radial-gradient(2px 2px at 41% 16%, #fff3d6 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 63% 8%, #dfeaff 50%, transparent 51%),
      radial-gradient(2px 2px at 82% 20%, #cfe3ff 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 93% 9%, #fff3d6 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 55% 28%, #dfeaff 50%, transparent 51%),
      linear-gradient(180deg, var(--noite) 0%, var(--noite2) 62%, #1d2f1e 100%);
  }
  .lua{position:fixed; top:26px; right:38px; width:54px; height:54px; border-radius:50%;
    background:#f4ead2; box-shadow:-14px 6px 0 0 var(--noite) inset, 0 0 34px 6px rgba(244,234,210,.25)}
  header{max-width:1180px; margin:0 auto; padding:30px 22px 4px}
  .placa{
    display:inline-block; padding:12px 26px 10px; transform:rotate(-1.2deg);
    background:repeating-linear-gradient(0deg,#7a5636 0 14px,#6b4a2f 14px 28px);
    border:3px solid #3d2812; border-radius:4px;
    box-shadow:0 6px 18px rgba(0,0,0,.55), inset 0 0 0 2px rgba(255,230,190,.15);
  }
  .placa h1{margin:0; font-size:clamp(24px,4vw,38px); letter-spacing:.5px; color:#ffe9c4;
    text-shadow:0 2px 0 #3d2812}
  .placa p{margin:2px 0 0; font-style:italic; color:#f3d9ae; font-size:15px}
  main{max-width:1180px; margin:0 auto; padding:18px 22px 40px;
    display:grid; grid-template-columns:400px 1fr; gap:30px; align-items:start}
  @media (max-width:900px){ main{grid-template-columns:1fr} .lua{display:none} }

  /* ---------- a guarita ---------- */
  .cena{position:relative; padding-top:6px}
  .poste{position:absolute; right:6px; top:64px; width:10px; height:330px;
    background:linear-gradient(90deg,#4a3520,#5d4226,#3d2812);
    border-radius:3px}
  .braco{position:absolute; right:6px; top:64px; width:74px; height:9px;
    background:#4a3520; border-radius:3px}
  .lanterna{position:absolute; right:52px; top:72px; width:44px; text-align:center;
    transform-origin:50% 0; animation:balanco 4.6s ease-in-out infinite}
  @keyframes balanco{0%,100%{transform:rotate(4deg)}50%{transform:rotate(-4deg)}}
  .lanterna .argola{width:12px;height:12px;margin:0 auto;border:3px solid #222;border-radius:50%}
  .lanterna .corpo{width:40px;height:54px;margin:2px auto 0;position:relative;
    background:linear-gradient(180deg,#2b2b2b 0 8px,transparent 8px calc(100% - 8px),#2b2b2b calc(100% - 8px));
    border:3px solid #222;border-radius:6px;overflow:hidden}
  .lanterna .chama{position:absolute;left:50%;bottom:9px;transform:translateX(-50%);
    width:16px;height:26px;border-radius:50% 50% 50% 50%/62% 62% 38% 38%;
    background:radial-gradient(circle at 50% 78%,#fff6da 0 26%,var(--cor-luz) 55%,rgba(255,140,40,.15) 100%);
    filter:brightness(calc(.7 + var(--brilho)))}
  .halo{position:absolute; right:-8px; top:52px; width:170px; height:170px; border-radius:50%;
    background:radial-gradient(circle, var(--cor-luz) 0%, transparent 65%);
    opacity:calc(var(--brilho) * .5); pointer-events:none; transition:opacity .6s}
  .guarita{position:relative; width:300px; margin:96px 0 0 18px}
  .telhado{height:74px; margin:0 -22px; position:relative; z-index:2;
    background:repeating-linear-gradient(90deg,#8a4b38 0 26px,#7a4030 26px 52px);
    clip-path:polygon(50% 0,100% 100%,0 100%);
    filter:drop-shadow(0 5px 4px rgba(0,0,0,.5))}
  .parede{
    background:repeating-linear-gradient(90deg,var(--madeira) 0 34px,var(--madeira2) 34px 37px);
    border:3px solid #3d2812; border-top:none; padding:18px 16px 0;
    box-shadow:inset 0 -26px 30px rgba(0,0,0,.35)}
  .janela{width:150px;height:128px;margin:0 auto;position:relative;overflow:hidden;
    border:6px solid #3d2812; border-radius:3px;
    background:radial-gradient(circle at 50% 62%,#ffe3a8 0%,#f7b955 55%,#c97e2c 100%);
    box-shadow:0 0 calc(18px + var(--brilho)*46px) rgba(255,184,77,calc(.35 + var(--brilho)*.45))}
  .janela::before,.janela::after{content:"";position:absolute;background:#3d2812;z-index:2}
  .janela::before{left:50%;top:0;width:6px;height:100%;transform:translateX(-50%)}
  .janela::after{top:50%;left:0;height:6px;width:100%;transform:translateY(-50%)}
  .janela svg{position:absolute;inset:0;width:100%;height:100%}
  .numero{position:absolute; top:14px; right:14px; background:#f6eed8; color:#3d2812;
    font-weight:bold; padding:2px 9px; border:2px solid #3d2812; border-radius:3px; transform:rotate(2deg)}
  .porta{width:92px;height:150px;margin:16px auto 0;position:relative;
    background:repeating-linear-gradient(0deg,#5d4226 0 30px,#4e361e 30px 33px);
    border:3px solid #3d2812;border-bottom:none;border-radius:44px 44px 0 0}
  .porta::after{content:"";position:absolute;right:12px;top:74px;width:11px;height:11px;
    border-radius:50%;background:#d9a441;border:2px solid #3d2812}
  .chao{height:44px;margin:0 -6px;border-radius:50% 50% 0 0/100% 100% 0 0;
    background:radial-gradient(ellipse at 50% 0%,#2e4a2c 0%,#1d2f1e 78%)}
  .cerca{display:flex;gap:16px;justify-content:center;margin-top:-16px}
  .cerca i{width:9px;height:44px;background:#54381f;border-radius:4px 4px 0 0;
    box-shadow:inset -2px 0 0 rgba(0,0,0,.35)}
  .aviso-placa{margin:20px 6px 0;padding:12px 16px;transform:rotate(.6deg);
    background:#efe3c2;color:#43331c;border:2px solid #8a6d3f;border-radius:3px;
    font-size:14px;line-height:1.5;box-shadow:0 5px 14px rgba(0,0,0,.45)}
  .aviso-placa b{color:#7a2d20}

  /* ---------- o livro de ocorrências ---------- */
  .livro{position:relative;background:var(--papel);color:var(--tinta);
    border-radius:6px 14px 14px 6px;padding:26px 30px 28px 58px;
    box-shadow:0 18px 40px rgba(0,0,0,.55), inset 6px 0 12px rgba(120,90,40,.25);
    background-image:
      linear-gradient(90deg,transparent 44px,rgba(176,58,46,.55) 44px,rgba(176,58,46,.55) 46px,transparent 46px),
      repeating-linear-gradient(180deg,transparent 0 27px,rgba(90,110,160,.28) 27px 28px);
    background-color:var(--papel)}
  .livro::before{content:"";position:absolute;left:14px;top:22px;bottom:22px;width:16px;
    background:radial-gradient(circle 6px at 8px 12px,#0d1626 6px,#b9a678 7px,transparent 8px);
    background-size:16px 44px;background-repeat:repeat-y}
  .livro h2{margin:0;font-family:"Segoe Print","Bradley Hand","Comic Sans MS",cursive;
    font-size:26px;color:#333d5e}
  .livro .sub{margin:2px 0 14px;font-style:italic;color:#5a637e;font-size:14.5px}
  label.rotulo{display:block;font-family:"Segoe Print","Bradley Hand","Comic Sans MS",cursive;
    font-size:17px;margin:10px 0 4px}
  .linha-senha{display:flex;gap:10px;align-items:stretch;flex-wrap:wrap}
  #senha{flex:1;min-width:220px;font-size:19px;padding:9px 12px;color:var(--tinta);
    background:rgba(255,255,255,.55);border:none;border-bottom:3px dotted #8a6d3f;
    border-radius:4px 4px 0 0;font-family:"Courier New",monospace}
  #senha:focus{outline:2px solid #b03a2e;outline-offset:2px}
  button{cursor:pointer;font-family:inherit}
  .olho{background:none;border:2px solid #8a6d3f;border-radius:6px;padding:0 14px;
    color:#5d4226;font-size:14px}
  .rondar{margin-top:16px;background:#7a2d20;color:#ffe9c4;border:3px double #ffe9c4;
    border-radius:8px;padding:12px 22px;font-size:17px;letter-spacing:.4px;
    box-shadow:0 4px 0 #4c1a11}
  .rondar:active{transform:translateY(3px);box-shadow:0 1px 0 #4c1a11}
  .apagar{margin-left:10px;background:none;border:none;color:#7a2d20;
    text-decoration:underline;font-size:15px}
  .exemplos{margin-top:18px;font-size:14px;color:#5a637e}
  .exemplos button{background:#fff8e6;border:1px solid #c9b586;border-radius:20px;
    padding:4px 12px;margin:3px 2px;color:#5d4226;font-size:13.5px}
  .exemplos button:hover{background:#ffe9c4}
  #resultado{margin-top:22px}
  .carimbo{display:inline-block;transform:rotate(-4deg);border:4px double currentColor;
    border-radius:8px;padding:6px 18px;font-size:22px;font-weight:bold;letter-spacing:1.5px;
    text-transform:uppercase}
  .nota-linha{font-size:16.5px;margin:12px 0 4px;line-height:1.55}
  .medidor{height:16px;background:#e3d5ae;border:2px solid #8a6d3f;border-radius:9px;overflow:hidden;max-width:460px}
  .medidor i{display:block;height:100%;width:0;transition:width .7s ease;
    background:repeating-linear-gradient(45deg,var(--cor-luz) 0 12px,#e08a2e 12px 24px)}
  h3{font-family:"Segoe Print","Bradley Hand","Comic Sans MS",cursive;font-size:19px;
    margin:20px 0 6px;color:#333d5e}
  ul{margin:4px 0;padding-left:22px;line-height:1.6;font-size:15.5px}
  table{border-collapse:collapse;font-size:15px;margin-top:4px}
  td,th{padding:5px 14px 5px 0;text-align:left;border-bottom:1px dashed #c9b586}
  .erro{color:#7a2d20;font-weight:bold}
  footer{max-width:1180px;margin:0 auto;padding:0 22px 30px;color:#9fb4d8;font-size:13.5px}
  footer code{color:#ffe9c4}
</style>
</head>
<body>
<div class="lua" aria-hidden="true"></div>
<header>
  <div class="placa">
    <h1>ARA 471 · Vigia de Senhas</h1>
    <p>A lanterna acende, a senha não sai da guarita.</p>
  </div>
</header>
<main>
  <section class="cena" aria-label="Guarita do vigia noturno">
    <div class="halo" id="halo"></div>
    <div class="poste"></div><div class="braco"></div>
    <div class="lanterna" aria-hidden="true">
      <div class="argola"></div>
      <div class="corpo"><div class="chama" id="chama"></div></div>
    </div>
    <div class="guarita">
      <div class="telhado"></div>
      <div class="parede">
        <div class="numero">471</div>
        <div class="janela" aria-hidden="true">
          <svg viewBox="0 0 150 128">
            <ellipse cx="75" cy="58" rx="17" ry="19" fill="#4a2c14"/>
            <path d="M48 44 Q75 22 102 44 L108 50 L42 50 Z" fill="#33200e"/>
            <path d="M38 128 Q42 86 75 82 Q108 86 112 128 Z" fill="#4a2c14"/>
            <circle cx="112" cy="96" r="9" fill="#fff0c4" opacity=".9"/>
            <rect x="107" y="82" width="10" height="6" fill="#33200e"/>
          </svg>
        </div>
        <div class="porta"></div>
      </div>
      <div class="chao"></div>
      <div class="cerca" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i></div>
    </div>
    <p class="aviso-placa"><b>Regra da guarita:</b> a senha é examinada só na memória
    desta máquina. Não é gravada, não vai para log, não é devolvida pela API e
    não sai daqui — a ronda acontece em <b>127.0.0.1</b>, sem nuvem.</p>
  </section>

  <section class="livro" aria-label="Livro de ocorrências">
    <h2>Livro de ocorrências</h2>
    <p class="sub">Ronda da noite — registre a senha a examinar e o vigia anota o que encontrar.
    O registro guarda o parecer, nunca a senha.</p>

    <label class="rotulo" for="senha">Senha a rondar:</label>
    <div class="linha-senha">
      <input id="senha" type="password" autocomplete="off" autocapitalize="off"
             spellcheck="false" maxlength="256" placeholder="digite aqui, sem medo: fica nesta máquina">
      <button class="olho" id="olho" type="button">mostrar</button>
    </div>
    <button class="rondar" id="rondar" type="button">Acender a lanterna e rondar</button>
    <button class="apagar" id="apagar" type="button">apagar do livro</button>

    <div class="exemplos">Sem querer testar a sua? Use uma fictícia da ronda:
      <span id="chips"></span>
    </div>

    <div id="resultado" aria-live="polite"></div>
  </section>
</main>
<footer>ARA 471 · ferramenta local e privada · API em <code>POST /api/analisar</code> ·
demo em <code>GET /api/demo</code> · saúde em <code>GET /api/saude</code></footer>

<script>
"use strict";
const ficticias = ["senha123","Futebol2024!","qwertyuiop","01011990",
  "cavalo-bateria-grampo-rio-azul-nuvem-9","Xk9#mQ2$vL8!pR4&zN7"];
const campo = document.getElementById("senha");
const resultado = document.getElementById("resultado");
const chips = document.getElementById("chips");
ficticias.forEach(function(s){
  const b = document.createElement("button");
  b.type = "button"; b.textContent = s;
  b.addEventListener("click", function(){ campo.value = s; rondar(); });
  chips.appendChild(b);
});
document.getElementById("olho").addEventListener("click", function(){
  const mostrar = campo.type === "password";
  campo.type = mostrar ? "text" : "password";
  this.textContent = mostrar ? "esconder" : "mostrar";
});
document.getElementById("apagar").addEventListener("click", function(){
  campo.value = ""; resultado.innerHTML = "";
  document.documentElement.style.setProperty("--brilho", ".55");
  document.documentElement.style.setProperty("--cor-luz", "#ffb84d");
  campo.focus();
});
document.getElementById("rondar").addEventListener("click", rondar);
campo.addEventListener("keydown", function(e){ if(e.key === "Enter") rondar(); });

function corDaNota(nota){
  if(nota < 25) return "#e4572e";
  if(nota < 50) return "#f2a03d";
  if(nota < 75) return "#e8c33c";
  if(nota < 90) return "#9bc53d";
  return "#5bc0a7";
}
function esc(s){
  return String(s).replace(/[&<>"']/g, function(c){
    return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c];
  });
}
async function rondar(){
  const senha = campo.value;
  if(!senha){ resultado.innerHTML = '<p class="erro">O vigia precisa de uma senha para rondar.</p>'; return; }
  resultado.innerHTML = "<p>Acendendo a lanterna…</p>";
  try{
    const resp = await fetch("/api/analisar", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({senha: senha})
    });
    const dados = await resp.json();
    if(!resp.ok){ resultado.innerHTML = '<p class="erro">' + esc(dados.erro || "erro na ronda") + "</p>"; return; }
    desenhar(dados);
  }catch(e){
    resultado.innerHTML = '<p class="erro">A guarita não respondeu. O servidor local está de pé?</p>';
  }
}
function desenhar(a){
  const cor = corDaNota(a.nota);
  document.documentElement.style.setProperty("--brilho", String(0.15 + a.nota/100));
  document.documentElement.style.setProperty("--cor-luz", cor);
  let html = "";
  html += '<span class="carimbo" style="color:' + cor + '">' + esc(a.classificacao) + "</span>";
  html += '<p class="nota-linha">Nota <b>' + a.nota + "/100</b> · entropia efetiva <b>" +
    String(a.entropia_efetiva_bits).replace(".", ",") + " bits</b> (bruta " +
    String(a.entropia_bruta_bits).replace(".", ",") + ", penalidades " +
    String(a.penalidades_bits).replace(".", ",") + ") · comprimento " + a.comprimento +
    " · conjunto de " + a.tamanho_conjunto + " caracteres</p>";
  html += '<div class="medidor"><i style="width:' + a.nota + '%"></i></div>';
  html += "<h3>Ocorrências da ronda</h3>";
  if(a.ocorrencias.length === 0){
    html += "<p>Nenhuma. Noite tranquila, nenhum desenho previsível à vista.</p>";
  }else{
    html += "<ul>" + a.ocorrencias.map(function(o){
      const pen = o.penalidade_bits ? " (−" + String(Math.abs(o.penalidade_bits)).replace(".", ",") + " bits)" : "";
      return "<li><b>" + esc(o.tipo) + "</b> — " + esc(o.descricao) + pen + "</li>";
    }).join("") + "</ul>";
  }
  html += "<h3>Tempo estimado para arrombar</h3><table><tr><th>Cenário</th><th>Tempo médio</th></tr>" +
    a.tempos_quebra.map(function(t){
      return "<tr><td>" + esc(t.cenario) + "</td><td><b>" + esc(t.tempo) + "</b></td></tr>";
    }).join("") + "</table>";
  html += "<h3>Recado do vigia</h3><ul>" +
    a.sugestoes.map(function(s){ return "<li>" + esc(s) + "</li>"; }).join("") + "</ul>";
  html += '<p class="sub">' + esc(a.aviso_privacidade) + "</p>";
  resultado.innerHTML = html;
}
</script>
</body>
</html>
`
