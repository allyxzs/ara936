package main

// Página-caderneta de fiado: papel pautado creme, margem vermelha,
// furos e espiral à esquerda, anotações "à mão" e carimbos tortos de
// confiança (CONFIO / PODE FIAR / DE OLHO / NÃO FIO). Os dados vêm da
// API local (/api/demo ou /api/avaliar) — sem CDN, sem fonte externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 936 — Caderneta de Fiado dos Agentes</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;background:#5b4632;color:#3a2e1c;
    font-family:Georgia,'Times New Roman',serif;
    background-image:repeating-linear-gradient(93deg,rgba(0,0,0,.14) 0 3px,transparent 3px 90px),
                     repeating-linear-gradient(2deg,rgba(255,235,200,.05) 0 2px,transparent 2px 70px)}
  .capa{max-width:920px;margin:30px auto;padding:14px 14px 14px 0;background:#7a2e2a;
    border-radius:6px 14px 14px 6px;box-shadow:0 20px 55px rgba(0,0,0,.55)}
  .pagina{position:relative;border-radius:3px 10px 10px 3px;padding:26px 34px 30px 92px;
    background-color:#f7efdb;
    background-image:linear-gradient(90deg,transparent 70px,#d98a80 70px 72px,transparent 72px),
      repeating-linear-gradient(180deg,transparent 0 30px,#b9cbe0 30px 31px);
    box-shadow:inset 6px 0 14px rgba(120,90,40,.25)}
  .espiral{position:absolute;left:16px;top:0;bottom:0;width:40px;
    background-image:radial-gradient(circle at 20px 26px,#e9dcbc 9px,#c9b98d 10px,transparent 11px);
    background-size:40px 62px;background-repeat:repeat-y}
  .espiral::after{content:"";position:absolute;inset:0;
    background-image:radial-gradient(ellipse 22px 13px at 20px 18px,transparent 12px,#8a7a52 13px 15px,transparent 16px);
    background-size:40px 62px;background-repeat:repeat-y}
  h1{margin:0;font-size:29px;letter-spacing:1px}
  .sub{font-style:italic;color:#7a6a4a;margin:4px 0 0}
  .aviso{font-family:ui-monospace,Menlo,monospace;font-size:12.5px;color:#8a5a12;
    border:1.5px dashed #b07d1e;border-radius:4px;padding:8px 12px;margin:16px 0;background:rgba(255,248,220,.7)}
  .linha{display:grid;grid-template-columns:1fr 190px 150px;gap:14px;align-items:center;
    padding:12px 0 10px;border-bottom:1px dotted #c9b98d}
  .nome{font-size:21px}
  .nome .pos{color:#b03a2e;font-weight:bold}
  .ficha{font-family:'Segoe Print','Bradley Hand','Comic Sans MS',cursive;font-size:14.5px;color:#33507a}
  .barra{height:14px;background:rgba(120,90,40,.15);border:1px solid #c9b98d;border-radius:3px;overflow:hidden}
  .barra i{display:block;height:100%}
  .escore{font-family:ui-monospace,monospace;font-size:13px;color:#7a6a4a;margin-top:4px}
  .carimbo{justify-self:end;font-family:ui-monospace,monospace;font-weight:bold;font-size:16px;
    letter-spacing:2px;padding:7px 12px;border:3px solid;border-radius:5px;transform:rotate(-6deg);
    text-transform:uppercase;opacity:.88;mix-blend-mode:multiply}
  .c-CONFIO{color:#2e7d46;border-color:#2e7d46}
  .c-PODEFIAR{color:#4a7d2e;border-color:#4a7d2e}
  .c-DEOLHO{color:#b07d1e;border-color:#b07d1e;transform:rotate(4deg)}
  .c-NAOFIO{color:#b03a2e;border-color:#b03a2e;transform:rotate(-9deg)}
  .c-SEMHISTRICO{color:#777;border-color:#777}
  .alertas{margin-top:20px}
  .alertas h2,.nova h2{font-size:17px;letter-spacing:2px;text-transform:uppercase;color:#7a2e2a;margin:0 0 8px}
  .alerta{font-family:'Segoe Print','Bradley Hand','Comic Sans MS',cursive;color:#b03a2e;
    font-size:15.5px;margin:6px 0;transform:rotate(-.4deg)}
  .nova{margin-top:28px}
  textarea{width:100%;min-height:180px;background:rgba(255,252,240,.85);color:#33507a;
    border:1px solid #c9b98d;border-radius:4px;font-family:ui-monospace,monospace;font-size:12.5px;padding:10px}
  button{margin-top:12px;background:#7a2e2a;color:#f7efdb;border:2px solid #5d201c;border-radius:5px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:9px 22px;cursor:pointer;
    box-shadow:0 3px 0 #5d201c}
  button:active{transform:translateY(2px);box-shadow:0 1px 0 #5d201c}
  .erro{color:#b03a2e;font-family:ui-monospace,monospace;font-size:13px;margin-top:8px;white-space:pre-wrap}
  footer{margin-top:26px;font-size:12.5px;color:#7a6a4a;font-style:italic}
  @media(max-width:640px){.linha{grid-template-columns:1fr}.carimbo{justify-self:start}
    .pagina{padding-left:76px}}
</style>
</head>
<body>
<div class="capa"><div class="pagina">
  <div class="espiral"></div>
  <h1>Caderneta de Fiado · ARA 936</h1>
  <p class="sub">Reputação de Agentes — quem entregou, quem atrasou, em quem se pode fiar.</p>
  <div class="aviso">⚠ Simulação: agentes fictícios, histórico fictício. O escore é calculado de
  verdade nesta máquina (127.0.0.1:9360) — decaimento temporal, ponderação entrega/prazo/nota e
  olho aberto para manipulação — mas ninguém aqui existe.</div>
  <div id="linhas"></div>
  <div class="alertas" id="alertas"></div>

  <div class="nova">
    <h2>Anotar outro histórico</h2>
    <p style="color:#7a6a4a;font-size:14.5px">Edite o JSON (agentes; eventos com avaliador, data,
    resultado no_prazo/atrasada/falha e nota 1–5) e anote na caderneta:</p>
    <textarea id="historico" spellcheck="false"></textarea>
    <button id="anotar">Anotar na caderneta</button>
    <div class="erro" id="erro"></div>
  </div>
  <footer>Carimbos: CONFIO ≥85 · PODE FIAR ≥70 · DE OLHO ≥50 · NÃO FIO &lt;50 ·
  autoavaliação não entra no escore · página gerada localmente, sem rede</footer>
</div></div>
<script>
const exemplo={data_referencia:'2026-12-15',meia_vida_dias:90,
 agentes:[{nome:'Prumo'},{nome:'Vela'},{nome:'Espelho'}],
 eventos:[
  {agente:'Prumo',avaliador:'balcao',data:'2026-11-20',resultado:'no_prazo',nota:5},
  {agente:'Prumo',avaliador:'cliente',data:'2026-12-10',resultado:'no_prazo',nota:4},
  {agente:'Vela',avaliador:'balcao',data:'2026-11-28',resultado:'atrasada',nota:3},
  {agente:'Vela',avaliador:'entregas',data:'2026-12-05',resultado:'no_prazo',nota:4},
  {agente:'Espelho',avaliador:'Comparsa',data:'2026-12-09',resultado:'no_prazo',nota:5},
  {agente:'Espelho',avaliador:'Comparsa',data:'2026-12-11',resultado:'no_prazo',nota:5},
  {agente:'Espelho',avaliador:'Comparsa',data:'2026-12-12',resultado:'no_prazo',nota:5},
  {agente:'Espelho',avaliador:'Comparsa',data:'2026-12-13',resultado:'no_prazo',nota:5},
  {agente:'Espelho',avaliador:'Espelho',data:'2026-12-14',resultado:'no_prazo',nota:5}]};
document.getElementById('historico').value=JSON.stringify(exemplo,null,1);
function esc(s){return String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
const cores={'CONFIO':'#2e7d46','PODE FIAR':'#4a7d2e','DE OLHO':'#b07d1e','NÃO FIO':'#b03a2e','SEM HISTÓRICO':'#999'};
function desenhar(r){
  document.getElementById('linhas').innerHTML=r.ranking.map(f=>
    '<div class="linha"><div><div class="nome"><span class="pos">'+f.posicao+'.</span> '+esc(f.nome)+'</div>'+
    '<div class="ficha">'+f.eventos_validos+' entregas anotadas · '+f.entregas_no_prazo+' no prazo, '+
    f.entregas_atrasadas+' atrasadas, '+f.falhas+' falhas · nota média '+f.nota_media.toFixed(1)+
    ' · '+f.avaliadores_distintos+' avaliadores'+(f.autoavaliacoes?' · '+f.autoavaliacoes+' autoavaliação(ões) riscada(s)':'')+'</div></div>'+
    '<div><div class="barra"><i style="width:'+f.escore+'%;background:'+(cores[f.carimbo]||'#999')+'"></i></div>'+
    '<div class="escore">escore '+f.escore.toFixed(1)+' / 100'+(f.desconto_manipulacao?' (−'+f.desconto_manipulacao+' de desconto)':'')+'</div></div>'+
    '<div class="carimbo c-'+f.carimbo.replace(/[^A-Z]/g,'')+'">'+esc(f.carimbo)+'</div></div>').join('');
  document.getElementById('alertas').innerHTML=r.alertas.length?
    '<h2>Anotações de desconfiança</h2>'+r.alertas.map(a=>
      '<div class="alerta">✎ '+esc(a.agente)+': '+esc(a.detalhe)+'</div>').join(''):'';
}
async function carregar(){const r=await fetch('/api/demo');desenhar(await r.json());}
document.getElementById('anotar').onclick=async()=>{
  const erro=document.getElementById('erro');erro.textContent='';
  let corpo;
  try{corpo=JSON.parse(document.getElementById('historico').value);}
  catch(e){erro.textContent='JSON inválido: '+e.message;return;}
  const r=await fetch('/api/avaliar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  const dados=await r.json();
  if(!r.ok){erro.textContent='A caderneta recusou: '+(dados.erro||r.status);return;}
  desenhar(dados);
};
carregar();
</script>
</body>
</html>
`
