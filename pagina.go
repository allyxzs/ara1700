package main

const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1700 — Football Strategist</title>
<style>
:root{--accent:#4ade80;--away:#38bdf8;--bg:#050f09;--card:rgba(255,255,255,.055);--line:rgba(74,222,128,.22);--text:#eafff2;--muted:#9fc7ae}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--text);background:radial-gradient(900px 500px at 15% -10%,rgba(74,222,128,.20),transparent 60%),radial-gradient(800px 480px at 95% 0%,rgba(56,189,248,.14),transparent 60%),var(--bg);min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:22px 16px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(145deg,#14532d,#052e16);border:1px solid var(--line);display:grid;place-items:center;font-weight:900;color:var(--accent);font-size:20px}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:-.02em}
.sub{color:var(--muted);margin-top:3px;max-width:560px}
.langs{display:flex;gap:6px;background:var(--card);border:1px solid var(--line);border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:var(--muted);padding:8px 16px;border-radius:999px;font-weight:800;cursor:pointer}
.langs button.on{background:var(--accent);color:#04150a}
.score{display:flex;flex-wrap:wrap;gap:10px;align-items:center;margin:20px 0 14px}
.pill{background:var(--card);border:1px solid var(--line);border-radius:999px;padding:8px 16px;font-weight:700}
.pill b{color:var(--accent);font-size:20px}
.grid{display:grid;grid-template-columns:minmax(0,1.7fr) minmax(0,1fr);gap:16px}
.card{background:var(--card);border:1px solid var(--line);border-radius:22px;padding:18px;backdrop-filter:blur(10px);box-shadow:0 18px 40px rgba(0,0,0,.35)}
.card h2{margin:0 0 12px;font-size:15px;text-transform:uppercase;letter-spacing:.14em;color:var(--accent)}
.row2{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:16px;margin-top:16px}
svg.pitch{width:100%;height:auto;display:block;border-radius:16px}
.controls{display:flex;flex-wrap:wrap;gap:12px;align-items:end;margin-top:14px}
.controls label{display:flex;flex-direction:column;gap:5px;font-size:12px;color:var(--muted);font-weight:700;text-transform:uppercase;letter-spacing:.08em}
.controls input,.controls select{background:#0a1f12;color:var(--text);border:1px solid var(--line);border-radius:10px;padding:8px 10px;font-size:15px;max-width:130px}
.controls button{background:var(--accent);color:#04150a;border:0;border-radius:999px;padding:10px 20px;font-weight:900;cursor:pointer}
.controls button.ghost{background:transparent;color:var(--accent);border:1px solid var(--line)}
.bar{margin:10px 0}.bar .lab{display:flex;justify-content:space-between;gap:10px;font-size:14px;flex-wrap:wrap}
.track{height:14px;background:rgba(255,255,255,.08);border-radius:999px;overflow:hidden;margin-top:5px}
.fill{height:100%;border-radius:999px;transition:width .5s ease}
.big{font-size:44px;font-weight:900;letter-spacing:-.03em}
.rec{display:flex;gap:12px;padding:12px 0;border-bottom:1px solid rgba(255,255,255,.07);flex-wrap:wrap}
.rec:last-child{border-bottom:0}
.prio{background:rgba(74,222,128,.16);color:var(--accent);border:1px solid var(--line);border-radius:999px;padding:3px 11px;font-weight:900;height:fit-content}
.rec .who{font-weight:900}.rec .txt{color:var(--muted);flex:1;min-width:200px}
.chan{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px;text-align:center}
.chan .cell{background:rgba(255,255,255,.045);border:1px solid rgba(255,255,255,.08);border-radius:16px;padding:12px 6px}
.chan .v{font-size:26px;font-weight:900}.chan .k{color:var(--muted);font-size:12px;text-transform:uppercase;letter-spacing:.08em}
footer{color:var(--muted);font-size:13px;margin-top:22px;line-height:1.6}
@media(max-width:820px){.grid{grid-template-columns:minmax(0,1fr)}.big{font-size:34px}}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="logo">1700</div>
    <div><h1 data-i18n="title"></h1><div class="sub" data-i18n="subtitle"></div></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
  </nav>
</header>
<div class="score" id="score"></div>
<div class="grid">
  <section class="card">
    <h2 data-i18n="board"></h2>
    <div id="pitch"></div>
    <div class="controls">
      <label><span data-i18n="minute"></span><input id="in-minute" type="range" min="0" max="95" step="1"><span id="minute-val"></span></label>
      <label><span id="lab-home-goals"></span><input id="in-home-goals" type="number" min="0" max="12"></label>
      <label><span id="lab-away-goals"></span><input id="in-away-goals" type="number" min="0" max="12"></label>
      <label><span id="lab-home-form"></span><select id="in-home-form"></select></label>
      <label><span id="lab-away-form"></span><select id="in-away-form"></select></label>
      <button id="btn-recalc" data-i18n="recalc"></button>
      <button id="btn-reset" class="ghost" data-i18n="reset"></button>
    </div>
    <p class="sub" data-i18n="whatif"></p>
  </section>
  <section class="card">
    <h2 data-i18n="probs"></h2>
    <div id="probs"></div>
    <h2 style="margin-top:22px" data-i18n="nextGoal"></h2>
    <div id="nextgoal"></div>
  </section>
</div>
<div class="row2">
  <section class="card"><h2 data-i18n="indices"></h2><div id="indices"></div></section>
  <section class="card"><h2 data-i18n="channels"></h2><div id="channels"></div></section>
</div>
<section class="card" style="margin-top:16px"><h2 data-i18n="recommendations"></h2><div id="recs"></div></section>
<footer><span data-i18n="demoNote"></span><br><span data-i18n="footer"></span></footer>
</div>
<script>
const I18N={
en:{
title:"Football Strategist",
subtitle:"Game reading and strategy for those who play and those who cheer",
board:"Tactical pitch board",
whatif:"What-if: drag the minute, change the score or a formation and recalculate the reading.",
minute:"Minute",
goals:"goals",
formation:"formation",
recalc:"Recalculate",
reset:"Reset demo",
probs:"Final result probability",
win:"win",
draw:"Draw",
nextGoal:"Next goal",
none:"No more goals",
indices:"Team indices (0-100)",
control:"Control",
threat:"Threat",
momentum:"Momentum (last 15)",
pressing:"Pressing",
fatigue:"Fatigue",
shotQuality:"Shot quality (xG/shot)",
finishing:"Finishing (goals - xG)",
weakChannel:"Weak channel to attack",
channels:"Attack channels (%)",
left:"Left",
center:"Center",
right:"Right",
recommendations:"Tactical recommendations",
both:"Both teams",
phase_early:"Early game",
phase_middle:"Middle game",
phase_late:"Late game",
phase_final_stretch:"Final stretch",
momentumLeader:"Momentum",
balanced:"balanced",
demoNote:"Demo with fictional data (Verde FC vs Azul EC, reference date 2026-12-18). Local and private: nothing leaves this machine.",
footer:"Poisson model on the remaining minutes, blending league-average scoring with chances created. A reading aid, not a prediction guarantee — and never betting advice.",
error:"Could not recalculate: ",
rec_protect_lead:"Protect the lead: compact block, defend the box, counter into space",
rec_manage_clock:"Manage the clock: keep the ball, slow restarts, no risks in build-up",
rec_chase_game:"Chase the game: extra forward, full-backs high, load the box",
rec_raise_tempo:"Raise the tempo: two goals down needs verticality now",
rec_ride_momentum:"Momentum is yours: press the next five minutes hard",
rec_stem_momentum:"Stem their momentum: slow the game, tactical fouls, keep possession",
rec_attack_channel:"Attack the weak channel",
rec_fresh_legs:"Fresh legs: fatigue is high, substitute the wide players first",
rec_pressing_fade:"Pressing will fade: pick triggers instead of chasing everything",
rec_shot_selection:"Shot selection: many low-quality attempts, work the ball closer",
rec_finishing_variance:"Creating enough: finishing is below xG, goals should come",
rec_discipline_risk:"Discipline risk: three-plus yellows, avoid duels on a booking",
rec_set_pieces:"Set pieces are a route back: corners are piling up",
rec_midfield_overload:"Midfield overload: use the extra man between the lines",
rec_slow_tempo:"Slow the tempo: leading without control, keep the ball to breathe",
rec_decide_risk:"Level late on: decide how much risk a winner is worth",
rec_hold_shape:"Hold the shape: nothing in the numbers demands a change yet"
},
pt:{
title:"Estrategista · Futebol",
subtitle:"Leitura de jogo e estratégia para quem joga e para quem torce",
board:"Prancheta tática",
whatif:"E se…: arraste o minuto, mude o placar ou uma formação e recalcule a leitura.",
minute:"Minuto",
goals:"gols",
formation:"formação",
recalc:"Recalcular",
reset:"Reiniciar demo",
probs:"Probabilidade do resultado final",
win:"vitória",
draw:"Empate",
nextGoal:"Próximo gol",
none:"Sem mais gols",
indices:"Índices das equipes (0-100)",
control:"Controle",
threat:"Ameaça",
momentum:"Momentum (últimos 15)",
pressing:"Pressão",
fatigue:"Fadiga",
shotQuality:"Qualidade do chute (xG/chute)",
finishing:"Finalização (gols - xG)",
weakChannel:"Canal fraco para atacar",
channels:"Canais de ataque (%)",
left:"Esquerda",
center:"Centro",
right:"Direita",
recommendations:"Recomendações táticas",
both:"Ambas as equipes",
phase_early:"Início de jogo",
phase_middle:"Meio de jogo",
phase_late:"Reta final se aproximando",
phase_final_stretch:"Reta final",
momentumLeader:"Momentum",
balanced:"equilibrado",
demoNote:"Demo com dados fictícios (Verde FC x Azul EC, data de referência 2026-12-18). Local e privado: nada sai desta máquina.",
footer:"Modelo de Poisson nos minutos restantes, misturando a média da liga com as chances criadas. Ajuda de leitura, não garantia de previsão — e nunca dica de aposta.",
error:"Não foi possível recalcular: ",
rec_protect_lead:"Proteja a vantagem: bloco compacto, defenda a área, contra-ataque no espaço",
rec_manage_clock:"Gerencie o relógio: segure a bola, retarde reposições, sem risco na saída",
rec_chase_game:"Corra atrás: atacante extra, laterais altos, lote a área",
rec_raise_tempo:"Acelere o ritmo: dois gols atrás pede verticalidade já",
rec_ride_momentum:"O momentum é seu: pressione forte os próximos cinco minutos",
rec_stem_momentum:"Freie o momentum deles: baixe o ritmo, faltas táticas, posse de bola",
rec_attack_channel:"Ataque o canal fraco",
rec_fresh_legs:"Pernas frescas: fadiga alta, substitua primeiro os pontas",
rec_pressing_fade:"A pressão vai cair: escolha gatilhos em vez de perseguir tudo",
rec_shot_selection:"Seleção de chute: muitas tentativas ruins, trabalhe a bola mais perto",
rec_finishing_variance:"Criando o suficiente: finalização abaixo do xG, os gols vêm",
rec_discipline_risk:"Risco disciplinar: três ou mais amarelos, evite duelos de quem já tem cartão",
rec_set_pieces:"Bola parada é caminho de volta: os escanteios estão acumulando",
rec_midfield_overload:"Superioridade no meio: use o homem extra entre as linhas",
rec_slow_tempo:"Baixe o ritmo: vencendo sem controle, segure a bola para respirar",
rec_decide_risk:"Empate no fim: decida quanto risco vale o gol da vitória",
rec_hold_shape:"Mantenha a forma: nada nos números pede mudança ainda"
},
es:{
title:"Estratega · Fútbol",
subtitle:"Lectura de juego y estrategia para quien juega y para quien anima",
board:"Pizarra táctica",
whatif:"¿Y si…?: mueve el minuto, cambia el marcador o una formación y recalcula la lectura.",
minute:"Minuto",
goals:"goles",
formation:"formación",
recalc:"Recalcular",
reset:"Reiniciar demo",
probs:"Probabilidad del resultado final",
win:"victoria",
draw:"Empate",
nextGoal:"Próximo gol",
none:"Sin más goles",
indices:"Índices de los equipos (0-100)",
control:"Control",
threat:"Amenaza",
momentum:"Momentum (últimos 15)",
pressing:"Presión",
fatigue:"Fatiga",
shotQuality:"Calidad de tiro (xG/tiro)",
finishing:"Definición (goles - xG)",
weakChannel:"Canal débil para atacar",
channels:"Canales de ataque (%)",
left:"Izquierda",
center:"Centro",
right:"Derecha",
recommendations:"Recomendaciones tácticas",
both:"Ambos equipos",
phase_early:"Inicio del partido",
phase_middle:"Mitad del partido",
phase_late:"Se acerca el tramo final",
phase_final_stretch:"Tramo final",
momentumLeader:"Momentum",
balanced:"equilibrado",
demoNote:"Demo con datos ficticios (Verde FC vs Azul EC, fecha de referencia 2026-12-18). Local y privado: nada sale de esta máquina.",
footer:"Modelo de Poisson en los minutos restantes, mezclando el promedio de la liga con las ocasiones creadas. Ayuda de lectura, no garantía de predicción — y nunca consejo de apuestas.",
error:"No se pudo recalcular: ",
rec_protect_lead:"Protege la ventaja: bloque compacto, defiende el área, contraataca al espacio",
rec_manage_clock:"Gestiona el reloj: guarda el balón, retrasa reanudaciones, sin riesgos en la salida",
rec_chase_game:"A remontar: delantero extra, laterales altos, carga el área",
rec_raise_tempo:"Sube el ritmo: dos goles abajo exige verticalidad ya",
rec_ride_momentum:"El momentum es tuyo: presiona fuerte los próximos cinco minutos",
rec_stem_momentum:"Frena su momentum: baja el ritmo, faltas tácticas, posesión",
rec_attack_channel:"Ataca el canal débil",
rec_fresh_legs:"Piernas frescas: fatiga alta, sustituye primero a los extremos",
rec_pressing_fade:"La presión caerá: elige disparadores en vez de perseguir todo",
rec_shot_selection:"Selección de tiro: muchos intentos malos, acerca el balón",
rec_finishing_variance:"Creando lo suficiente: definición bajo el xG, los goles llegarán",
rec_discipline_risk:"Riesgo disciplinario: tres o más amarillas, evita duelos con amonestados",
rec_set_pieces:"El balón parado es camino de vuelta: los córners se acumulan",
rec_midfield_overload:"Superioridad en el medio: usa el hombre extra entre líneas",
rec_slow_tempo:"Baja el ritmo: ganando sin control, guarda el balón para respirar",
rec_decide_risk:"Empate al final: decide cuánto riesgo vale el gol del triunfo",
rec_hold_shape:"Mantén la forma: nada en los números pide un cambio todavía"
}};
const FORMATIONS=["4-3-3","4-4-2","4-2-3-1","3-5-2","3-4-3","5-3-2","4-1-4-1"];
let lang=localStorage.getItem("ara1700-lang")||"en";
if(!I18N[lang])lang="en";
let report=null;
const t=k=>I18N[lang][k]||k;
const $=id=>document.getElementById(id);
function bar(label,value,color,suffix){
  return '<div class="bar"><div class="lab"><span>'+label+'</span><b>'+value+(suffix||"")+'</b></div><div class="track"><div class="fill" style="width:'+Math.min(100,Math.max(0,parseFloat(value)))+'%;background:'+color+'"></div></div></div>';
}
function pitchSVG(r){
  let s='<svg class="pitch" viewBox="0 0 800 500" role="img" aria-label="pitch">';
  s+='<rect width="800" height="500" rx="16" fill="#0a2e18"/>';
  for(let i=0;i<8;i++)s+='<rect x="'+(i*100)+'" width="50" height="500" fill="rgba(255,255,255,.035)"/>';
  s+='<g fill="none" stroke="rgba(234,255,242,.55)" stroke-width="2"><rect x="24" y="24" width="752" height="452" rx="8"/><line x1="400" y1="24" x2="400" y2="476"/><circle cx="400" cy="250" r="62"/><rect x="24" y="140" width="110" height="220"/><rect x="666" y="140" width="110" height="220"/><rect x="24" y="200" width="44" height="100"/><rect x="732" y="200" width="44" height="100"/></g>';
  const dots=(team,home)=>{
    let out='<circle cx="'+(home?52:748)+'" cy="250" r="13" fill="'+(home?"#4ade80":"#38bdf8")+'" stroke="#04150a" stroke-width="2"/>';
    const n=team.lines.length;
    team.lines.forEach((count,li)=>{
      const x=home?120+li*(240/Math.max(1,n-1)):680-li*(240/Math.max(1,n-1));
      for(let i=0;i<count;i++){
        const y=count===1?250:70+i*(360/(count-1));
        out+='<circle cx="'+x+'" cy="'+y+'" r="13" fill="'+(home?"#4ade80":"#38bdf8")+'" stroke="#04150a" stroke-width="2"/>';
      }
    });
    return out;
  };
  s+=dots(r.home,true)+dots(r.away,false);
  const ballX=400+(r.home.momentum-50)*4;
  s+='<circle cx="'+ballX+'" cy="250" r="9" fill="#ffffff" stroke="#04150a" stroke-width="2"/>';
  s+='<text x="40" y="492" font-family="monospace" font-size="17" font-weight="700" fill="#4ade80">'+r.home.name+' '+r.home.formation+'</text>';
  s+='<text x="760" y="492" text-anchor="end" font-family="monospace" font-size="17" font-weight="700" fill="#38bdf8">'+r.away.name+' '+r.away.formation+'</text>';
  return s+'</svg>';
}
function render(){
  if(!report)return;
  const r=report;
  document.querySelectorAll("[data-i18n]").forEach(el=>el.textContent=t(el.dataset.i18n));
  document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
  document.documentElement.lang={en:"en",pt:"pt-BR",es:"es"}[lang];
  const leader=r.momentum_leader==="balanced"?t("balanced"):(r.momentum_leader==="home"?r.home.name:r.away.name);
  $("score").innerHTML='<span class="pill">'+r.home.name+' <b>'+r.home.goals+'-'+r.away.goals+'</b> '+r.away.name+'</span>'
    +'<span class="pill">'+t("minute")+' <b>'+r.minute+"</b> · "+t("phase_"+r.phase)+'</span>'
    +'<span class="pill">'+t("momentumLeader")+': <b>'+leader+'</b></span>'
    +'<span class="pill">xG <b>'+r.home.xg.toFixed(2)+' - '+r.away.xg.toFixed(2)+'</b></span>';
  $("pitch").innerHTML=pitchSVG(r);
  $("probs").innerHTML='<div class="big">'+r.prob_home.toFixed(1)+'%</div>'
    +bar(r.home.name+" "+t("win"),r.prob_home.toFixed(1),"#4ade80","%")
    +bar(t("draw"),r.prob_draw.toFixed(1),"#a3a380","%")
    +bar(r.away.name+" "+t("win"),r.prob_away.toFixed(1),"#38bdf8","%");
  $("nextgoal").innerHTML=bar(r.home.name,r.next_goal_home.toFixed(1),"#4ade80","%")
    +bar(r.away.name,r.next_goal_away.toFixed(1),"#38bdf8","%")
    +bar(t("none"),r.next_goal_none.toFixed(1),"#64748b","%");
  const idx=(team,color)=>'<h3 style="color:'+color+';margin:14px 0 4px">'+team.name+' · '+team.formation+'</h3>'
    +bar(t("control"),team.control.toFixed(0),color)
    +bar(t("threat"),team.threat.toFixed(0),color)
    +bar(t("momentum"),team.momentum.toFixed(0),color)
    +bar(t("pressing"),team.pressing.toFixed(0),color)
    +bar(t("fatigue"),team.fatigue.toFixed(0),"#f59e0b")
    +'<p class="sub">'+t("shotQuality")+': <b>'+team.shot_quality.toFixed(2)+'</b> · '+t("finishing")+': <b>'+(team.finishing>=0?"+":"")+team.finishing.toFixed(2)+'</b><br>'
    +t("weakChannel")+': <b>'+t(team.best_channel)+'</b> ('+team.channel_edge.toFixed(0)+')</p>';
  $("indices").innerHTML=idx(r.home,"#4ade80")+idx(r.away,"#38bdf8");
  const chan=(team,m)=>'<h3 style="margin:14px 0 8px">'+team.name+'</h3><div class="chan">'
    +[["left",m.attack_left],["center",m.attack_center],["right",m.attack_right]].map(([k,v])=>'<div class="cell"><div class="v">'+v.toFixed(0)+'%</div><div class="k">'+t(k)+'</div></div>').join("")+'</div>';
  $("channels").innerHTML=chan(r.home,r.match.home)+chan(r.away,r.match.away);
  $("recs").innerHTML=r.recommendations.map(rec=>{
    const who=rec.side==="both"?t("both"):(rec.side==="home"?r.home.name:r.away.name);
    const detail=rec.detail?' ('+t(rec.detail)+')':'';
    return '<div class="rec"><span class="prio">'+rec.priority+'</span><span class="who">'+who+'</span><span class="txt">'+t("rec_"+rec.code)+detail+'</span></div>';
  }).join("");
  $("lab-home-goals").textContent=r.home.name+" "+t("goals");
  $("lab-away-goals").textContent=r.away.name+" "+t("goals");
  $("lab-home-form").textContent=r.home.name+" "+t("formation");
  $("lab-away-form").textContent=r.away.name+" "+t("formation");
  $("minute-val").textContent=$("in-minute").value+"'";
}
function syncInputs(){
  const m=report.match;
  $("in-minute").value=m.minute;$("in-home-goals").value=m.home.goals;$("in-away-goals").value=m.away.goals;
  $("in-home-form").value=m.home.formation;$("in-away-form").value=m.away.formation;
}
async function loadDemo(){
  report=await (await fetch("/api/demo")).json();
  syncInputs();render();
}
$("in-minute").addEventListener("input",()=>$("minute-val").textContent=$("in-minute").value+"'");
$("btn-recalc").addEventListener("click",async()=>{
  const m=JSON.parse(JSON.stringify(report.match));
  m.minute=parseInt($("in-minute").value,10);
  m.home.goals=parseInt($("in-home-goals").value,10)||0;
  m.away.goals=parseInt($("in-away-goals").value,10)||0;
  m.home.formation=$("in-home-form").value;
  m.away.formation=$("in-away-form").value;
  const res=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(m)});
  if(!res.ok){alert(t("error")+(await res.json()).error);return;}
  report=await res.json();render();
});
$("btn-reset").addEventListener("click",loadDemo);
document.querySelectorAll(".langs button").forEach(b=>b.addEventListener("click",()=>{
  lang=b.dataset.lang;localStorage.setItem("ara1700-lang",lang);render();
}));
["in-home-form","in-away-form"].forEach(id=>{$(id).innerHTML=FORMATIONS.map(f=>'<option>'+f+'</option>').join("");});
loadDemo();
</script>
</body>
</html>
`
