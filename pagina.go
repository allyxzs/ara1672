package main

const paginaHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ara1672 — Forest Ecology Notebook</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#22d3ee33,transparent),#070a12;color:#eef2ff}
.wrap{max-width:1080px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-block;padding:5px 12px;border:1px solid #22d3ee;border-radius:999px;color:#22d3ee;font-weight:700}
.langs button{background:#121a2b;color:#dbe7ff;border:1px solid #2b3a58;border-radius:999px;padding:7px 14px;cursor:pointer}
.langs button.on{background:#22d3ee;color:#081018;font-weight:800}h1{font-size:clamp(30px,5vw,54px);margin:12px 0 4px}.sub{color:#aebbd6;font-size:18px}
.card{background:rgba(18,26,43,.78);border:1px solid #263650;border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 50px #0008}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px;margin:16px 0}.big{font-size:42px;font-weight:850;color:#22d3ee}
.hero-art{width:100%;height:auto;display:block}.rows{display:grid;gap:10px}.row{display:grid;grid-template-columns:minmax(120px,1fr) 2fr auto;gap:12px;align-items:center}
.bar{height:14px;background:#1b2740;border-radius:99px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#22d3ee,#fff3)}
label{display:grid;gap:6px;color:#c6d3ee}input{background:#0b1220;color:#fff;border:1px solid #33476d;border-radius:12px;padding:11px;font-size:17px;width:100%}
.calc{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;align-items:end}button.go{background:#22d3ee;border:0;border-radius:14px;padding:13px;font-weight:850;cursor:pointer}
footer{color:#93a5c4;padding:18px 2px}@media(max-width:560px){.row{grid-template-columns:1fr}.wrap{padding:14px}}
</style></head><body><div class="wrap"><header><span class="pill">ARA 1672 · 127.0.0.1:16720</span>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button> <button data-lang="pt">PT</button> <button data-lang="es">ES</button></nav></header>
<h1 data-i="title"></h1><p class="sub" data-i="subtitle"></p>
<section class="card"><svg class="hero-art" viewBox="0 0 640 160" role="img" aria-label="canopy layer profile"><g fill="none" stroke="#22d3ee" stroke-width="3"><path d="M30 132 L30 60 Q180 5 320 55 T610 48 L610 132"/><path d="M90 132 V82 M210 132 V66 M340 132 V74 M480 132 V62"/></g></svg><h2 data-i="demo"></h2><div class="grid">
<div><div class="big" id="count">–</div><span data-i="items"></span></div><div><div class="big" id="total">–</div><span data-i="total"></span></div>
<div><div class="big" id="average">–</div><span data-i="average"></span></div><div><div class="big" id="top" style="font-size:26px">–</div><span data-i="top"></span></div></div>
<div class="rows" id="rows"></div></section>
<section class="card" style="margin-top:16px"><h2 data-i="helper"></h2><div class="calc">
<label><span data-i="inputA"></span><input id="a" type="number" step="any" value="10"></label>
<label><span data-i="inputB"></span><input id="b" type="number" step="any" value="5"></label>
<button class="go" id="go" data-i="calculate"></button></div>
<p><span data-i="result"></span>: <strong id="out" style="color:#22d3ee;font-size:26px">–</strong> <span id="level"></span></p></section>
<footer><span data-i="privacy"></span></footer></div>
<script>
const I18N={"en": {"title": "Forest Ecology Notebook", "subtitle": "Forest layers, succession and carbon notebook", "demo": "Demo data", "items": "Records", "total": "Total", "average": "Average", "top": "Top record", "share": "Share of total", "helper": "Carbon stock index", "inputA": "Canopy cover (%)", "inputB": "Basal area (m²/ha)", "calculate": "Calculate", "result": "Result", "low": "Low", "mid": "Moderate", "high": "High", "privacy": "Local and private: runs only on 127.0.0.1, no cloud, no telemetry.", "field1": "Canopy cover (%)", "field2": "Basal area (m²/ha)", "name": "Name", "loading": "Loading demo…", "error": "Could not load demo data."}, "pt": {"title": "Caderno de Ecologia Florestal", "subtitle": "Caderno de camadas florestais, sucessão e carbono", "demo": "Dados de demonstração", "items": "Registros", "total": "Total", "average": "Média", "top": "Registro principal", "share": "Participação no total", "helper": "Índice de estoque de carbono", "inputA": "Cobertura do dossel (%)", "inputB": "Área basal (m²/ha)", "calculate": "Calcular", "result": "Resultado", "low": "Baixo", "mid": "Moderado", "high": "Alto", "privacy": "Local e privado: roda só em 127.0.0.1, sem nuvem, sem telemetria.", "field1": "Cobertura do dossel (%)", "field2": "Área basal (m²/ha)", "name": "Nome", "loading": "Carregando demonstração…", "error": "Não foi possível carregar a demonstração."}, "es": {"title": "Cuaderno de Ecología Forestal", "subtitle": "Cuaderno de capas forestales, sucesión y carbono", "demo": "Datos de demostración", "items": "Registros", "total": "Total", "average": "Promedio", "top": "Registro principal", "share": "Participación en el total", "helper": "Índice de reserva de carbono", "inputA": "Cobertura del dosel (%)", "inputB": "Área basal (m²/ha)", "calculate": "Calcular", "result": "Resultado", "low": "Bajo", "mid": "Moderado", "high": "Alto", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin nube, sin telemetría.", "field1": "Cobertura del dosel (%)", "field2": "Área basal (m²/ha)", "name": "Nombre", "loading": "Cargando demostración…", "error": "No se pudieron cargar los datos de demostración."}};let lang=localStorage.getItem("ara1672-lang")||"en";if(!I18N[lang])lang="en";let demo=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.querySelectorAll("[data-i]").forEach(e=>e.textContent=I18N[lang][e.dataset.i]);
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1672-lang",lang);apply();});
function render(){if(!demo)return;count.textContent=demo.summary.count;total.textContent=demo.summary.total;average.textContent=demo.summary.average;top.textContent=demo.summary.top;
const mx=Math.max(...demo.items.map(x=>x.value));rows.innerHTML=demo.items.map(x=>'<div class="row"><span>'+x.name+'</span><span class="bar"><i style="width:'+(x.value/mx*100)+'%"></i></span><b>'+x.value+'</b></div>').join("");}
go.onclick=()=>{const a=parseFloat(document.getElementById("a").value)||0,b=parseFloat(document.getElementById("b").value)||0;const v=a*0.8+b*6+(0);
out.textContent=v.toFixed(2)+" pts";level.textContent="· "+(v<80?I18N[lang].low:v<160?I18N[lang].mid:I18N[lang].high);};
fetch("/api/demo").then(r=>r.json()).then(j=>{demo=j;apply();}).catch(()=>{rows.textContent=I18N[lang].error;});apply();
</script></body></html>`
