package main

// Pagina: dashboard escuro teal, vidro, neon ciano; matriz de Eisenhower
// como herói, com cartões arrastáveis entre quadrantes.
const Pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 164 — Gestão do Tempo</title>
<style>
:root{--fundo:#051517;--vidro:rgba(45,212,191,.08);--borda:rgba(45,212,191,.28);
--neon:#2dd4bf;--ciano:#22d3ee;--texto:#e9fbf7;--suave:#84a8a3}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,sans-serif;color:var(--texto);
background:radial-gradient(900px 520px at 90% -10%,#0b4f4a 0,transparent 60%),
radial-gradient(700px 500px at -10% 110%,#07333d 0,transparent 55%),var(--fundo);min-height:100vh}
header{display:flex;align-items:center;gap:16px;padding:22px 34px;flex-wrap:wrap}
.logo{width:46px;height:46px;border-radius:14px;background:linear-gradient(145deg,#2dd4bf,#0e7490);
display:grid;place-items:center;font-weight:800;color:#04211d;box-shadow:0 0 24px rgba(45,212,191,.5)}
h1{font-size:22px;margin:0}header p{margin:2px 0 0;color:var(--suave);font-size:13px}
.grande{margin-left:auto;text-align:right}.grande b{font-size:44px;line-height:1;
background:linear-gradient(90deg,#5eead4,#2dd4bf,#22d3ee);-webkit-background-clip:text;
background-clip:text;color:transparent}.grande span{display:block;color:var(--suave);font-size:12px}
main{padding:4px 34px 30px;max-width:1240px;margin:auto}
.matriz{display:grid;grid-template-columns:1fr 1fr;gap:16px}
@media(max-width:760px){.matriz{grid-template-columns:1fr}}
.quadrante{border:1px solid var(--borda);border-radius:22px;padding:18px;min-height:210px;
background:var(--vidro);backdrop-filter:blur(12px);transition:box-shadow .15s}
.quadrante.sobre{box-shadow:0 0 0 2px var(--neon),0 0 28px rgba(45,212,191,.45)}
.quadrante h2{margin:0 0 4px;font-size:17px;display:flex;justify-content:space-between}
.quadrante h2 b{color:var(--neon)}
.quadrante small{color:var(--suave);display:block;margin-bottom:12px}
.q1{background:linear-gradient(150deg,rgba(45,212,191,.18),rgba(45,212,191,.05))}
.q4{opacity:.75}
.cartao{background:rgba(4,24,26,.7);border:1px solid rgba(45,212,191,.25);border-radius:14px;
padding:10px 13px;margin-bottom:9px;font-size:14px;cursor:grab;display:flex;justify-content:space-between;gap:10px}
.cartao:active{cursor:grabbing}.cartao span{color:var(--ciano);font-weight:700;white-space:nowrap}
.barra{display:flex;gap:12px;align-items:center;flex-wrap:wrap;margin:20px 0 14px}
button{background:linear-gradient(90deg,#14b8a6,#0891b2);border:0;color:#fff;font-weight:700;
padding:12px 24px;border-radius:999px;cursor:pointer;box-shadow:0 0 20px rgba(45,212,191,.45)}
.barra label{color:var(--suave);font-size:14px}
.barra input{width:76px;background:rgba(4,24,26,.7);border:1px solid var(--borda);
border-radius:10px;color:var(--texto);padding:9px;font:inherit}
.semana{display:grid;grid-template-columns:repeat(5,1fr);gap:12px}
@media(max-width:900px){.semana{grid-template-columns:repeat(2,1fr)}}
.dia{border:1px solid var(--borda);border-radius:18px;padding:14px;background:var(--vidro)}
.dia h3{margin:0 0 10px;font-size:13px;letter-spacing:.08em;text-transform:uppercase;color:var(--suave)}
.dia .item{font-size:13px;padding:7px 0;border-bottom:1px solid rgba(45,212,191,.12)}
.dia .carga{margin-top:10px;height:8px;border-radius:4px;background:rgba(4,24,26,.8)}
.dia .carga i{display:block;height:100%;border-radius:4px;background:linear-gradient(90deg,#2dd4bf,#22d3ee)}
.dia p{color:var(--suave);font-size:12px;margin:6px 0 0}
#alerta{margin-top:16px;border:1px solid var(--borda);border-radius:16px;padding:14px 18px;
background:linear-gradient(90deg,rgba(20,184,166,.16),rgba(34,211,238,.07));font-size:14px}
footer{padding:0 34px 26px;color:var(--suave);font-size:12px;max-width:1240px;margin:auto}
</style></head><body>
<header><div class="logo">164</div>
<div><h1>Gestão do Tempo</h1><p>priorização e planejamento semanal realista — arraste os cartões entre quadrantes</p></div>
<div class="grande"><b id="pct">–</b><span>do tempo no importante</span></div></header>
<main>
<section class="matriz" id="matriz"></section>
<div class="barra">
<button id="montar">Montar minha semana</button>
<label>capacidade por dia <input type="number" id="capacidade" value="240" min="30" step="30"> min</label>
<span style="color:var(--suave);font-size:13px">Q1 e Q2 entram na semana; Q3 delega; Q4 sai.</span>
</div>
<section class="semana" id="semana"></section>
<div id="alerta">Arraste um cartão para outro quadrante e monte a semana de novo.</div>
</main>
<footer>ARA 164 · 127.0.0.1:1640 · importante ≥ 4 de impacto · urgente ≥ 4 de urgência · nada sai da máquina</footer>
<script>
const QUADRANTES=[
 {chave:"fazer",titulo:"1 · Fazer",sub:"importante + urgente — agora",impacto:5,urgencia:5},
 {chave:"agendar",titulo:"2 · Agendar",sub:"importante, sem pressa — marque hora",impacto:5,urgencia:2},
 {chave:"delegar",titulo:"3 · Delegar",sub:"urgente, pouco impacto — passe adiante",impacto:2,urgencia:5},
 {chave:"eliminar",titulo:"4 · Eliminar",sub:"nem importante, nem urgente — solte",impacto:1,urgencia:1}];
let tarefas=[
 {titulo:"Entregar relatório trimestral",impacto:5,urgencia:5,minutos:120},
 {titulo:"Responder cliente insatisfeito",impacto:4,urgencia:5,minutos:30},
 {titulo:"Preparar apresentação de sexta",impacto:5,urgencia:4,minutos:90},
 {titulo:"Planejar metas do próximo trimestre",impacto:5,urgencia:2,minutos:60},
 {titulo:"Estudar inglês (sessão da semana)",impacto:4,urgencia:1,minutos:45},
 {titulo:"Revisar finanças pessoais",impacto:4,urgencia:2,minutos:40},
 {titulo:"Agendar exames de rotina",impacto:4,urgencia:3,minutos:15},
 {titulo:"Remarcar reunião recorrente",impacto:2,urgencia:4,minutos:10},
 {titulo:"Comprar material de escritório",impacto:1,urgencia:4,minutos:20},
 {titulo:"Rolar rede social sem rumo",impacto:1,urgencia:1,minutos:50},
 {titulo:"Reorganizar pastas antigas",impacto:2,urgencia:1,minutos:60}];
function quadrante(t){const i=t.impacto>=4,u=t.urgencia>=4;
 return i&&u?"fazer":i?"agendar":u?"delegar":"eliminar";}
function desenharMatriz(){
 document.getElementById("matriz").innerHTML=QUADRANTES.map((q,qi)=>{
  const lista=tarefas.map((t,i)=>[t,i]).filter(([t])=>quadrante(t)===q.chave);
  const min=lista.reduce((s,[t])=>s+t.minutos,0);
  return '<div class="quadrante q'+(qi+1)+'" data-q="'+q.chave+'">'+
   '<h2>'+q.titulo+'<b>'+min+' min</b></h2><small>'+q.sub+'</small>'+
   lista.map(([t,i])=>'<div class="cartao" draggable="true" data-i="'+i+'">'+t.titulo+'<span>'+t.minutos+' min</span></div>').join("")+
   "</div>";}).join("");
 document.querySelectorAll(".cartao").forEach(c=>{
  c.ondragstart=e=>e.dataTransfer.setData("text/plain",c.dataset.i);});
 document.querySelectorAll(".quadrante").forEach(z=>{
  z.ondragover=e=>{e.preventDefault();z.classList.add("sobre");};
  z.ondragleave=()=>z.classList.remove("sobre");
  z.ondrop=e=>{e.preventDefault();z.classList.remove("sobre");
   const i=Number(e.dataTransfer.getData("text/plain"));
   const q=QUADRANTES.find(x=>x.chave===z.dataset.q);
   tarefas[i].impacto=q.impacto;tarefas[i].urgencia=q.urgencia;
   desenharMatriz();montar();};});
}
async function montar(){
 const r=await fetch("/api/planejar",{method:"POST",headers:{"Content-Type":"application/json"},
  body:JSON.stringify({capacidade_dia_min:Number(document.getElementById("capacidade").value),tarefas})});
 const d=await r.json(); if(!r.ok){document.getElementById("alerta").textContent=d.erro;return;}
 document.getElementById("pct").textContent=d.percentual_importante+"%";
 document.getElementById("semana").innerHTML=d.semana.map(dia=>
  '<div class="dia"><h3>'+dia.dia+'</h3>'+
  (dia.tarefas.map(t=>'<div class="item">'+t+'</div>').join("")||'<div class="item">—</div>')+
  '<div class="carga"><i style="width:'+Math.min(100,100*dia.minutos/dia.capacidade)+'%"></i></div>'+
  '<p>'+dia.minutos+'/'+dia.capacidade+' min · '+dia.livre+' livres</p></div>').join("");
 document.getElementById("alerta").textContent=d.alertas.join(" ");
}
document.getElementById("montar").onclick=montar;
desenharMatriz();montar();
</script></body></html>
`
