package main

// Page is the trilingual steel-blue office dashboard (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1200 — Sales Manager</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:linear-gradient(160deg,#0a1626,#081120 55%,#0b1e33);color:#e0f2fe}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(125,211,252,.08);border:1px solid rgba(125,211,252,.25);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#bae6fd;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#38bdf8,#2563eb);color:#fff}
h1{font-size:clamp(30px,5vw,52px);margin:20px 0 4px}.sub{color:#93c5fd;max-width:740px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px;margin-top:20px}
.kpi{background:rgba(56,189,248,.08);border:1px solid rgba(125,211,252,.22);border-radius:24px;padding:20px;backdrop-filter:blur(12px)}
.kpi b{font-size:42px;display:block;line-height:1.05}.kpi span{color:#7dd3fc;font-weight:700}
.card{background:rgba(56,189,248,.06);border:1px solid rgba(125,211,252,.2);border-radius:28px;padding:22px;backdrop-filter:blur(12px);margin-top:18px}
.funnel{display:grid;gap:10px;margin-top:8px}
.stage{display:flex;flex-wrap:wrap;gap:8px;align-items:center;justify-content:space-between;border-radius:14px;padding:13px 18px;font-weight:800;color:#082f49;min-width:min(100%,300px)}
.stage small{font-weight:700}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(56,189,248,.08);margin-top:10px}
.alert{display:inline-block;border:1px solid #f59e0b;color:#fcd34d;border-radius:999px;padding:7px 14px;font-weight:700;margin:6px 6px 0 0}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(125,211,252,.3);background:#06101f;color:#e0f2fe;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#38bdf8,#2563eb);color:#fff;cursor:pointer;margin-top:12px}
.note{color:#93c5fd;font-size:14px;line-height:1.6;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 12px">ARA 1200 · 12xx</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="kpis">
<div class="kpi"><b id="k-forecast">–</b><span data-i18n="k_forecast"></span></div>
<div class="kpi"><b id="k-weighted">–</b><span data-i18n="k_weighted"></span></div>
<div class="kpi"><b id="k-winrate">–</b><span data-i18n="k_winrate"></span></div>
<div class="kpi"><b id="k-ticket">–</b><span data-i18n="k_ticket"></span></div>
</section>
<section class="card"><h2 data-i18n="funnel"></h2><div class="funnel" id="funnel"></div>
<div id="alerts"></div></section>
<section class="card"><h2 data-i18n="top"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
en:{title:"Sales Manager",subtitle:"A steel-blue sales office: pipeline stages, weighted forecast, win rate, average ticket and stale-deal alerts — private and offline.",k_forecast:"forecast (won + weighted)",k_weighted:"weighted pipeline",k_winrate:"win rate",k_ticket:"average ticket",funnel:"Sales funnel by stage",top:"Top open deals (value × probability)",try:"Analyze your deals",tryhint:"Paste JSON like the example ({\"deals\":[...]}) with stage, value, probability, owner and days.",analyze:"Analyze",limits:"Honest limits: a local organizer of the deals and probabilities you enter. Forecasts are arithmetic on your estimates, not a guarantee of revenue, and it does not replace your CRM, accounting or financial advice.",lead:"Lead",qualified:"Qualified",proposal:"Proposal",negotiation:"Negotiation",won:"Won",lost:"Lost",deals:"deals",stale_deals:"Stale deals: open over 30 days in stage",low_win_rate:"Low win rate (under 30%)",concentrated_pipeline:"Pipeline concentrated in one deal",empty_pipeline:"No open deals in the pipeline",ok:"Analysis updated.",err:"Invalid JSON or deals."},
pt:{title:"Gestor de Vendas",subtitle:"Escritório de vendas azul-aço: etapas do funil, previsão ponderada, taxa de ganho, ticket médio e alertas de negócios parados — privado e offline.",k_forecast:"previsão (ganhos + ponderado)",k_weighted:"funil ponderado",k_winrate:"taxa de ganho",k_ticket:"ticket médio",funnel:"Funil de vendas por etapa",top:"Maiores negócios abertos (valor × probabilidade)",try:"Analise seus negócios",tryhint:"Cole JSON como o exemplo ({\"deals\":[...]}) com etapa, valor, probabilidade, responsável e dias.",analyze:"Analisar",limits:"Limites honestos: organizador local dos negócios e probabilidades que você informa. A previsão é aritmética sobre suas estimativas, não garantia de receita, e não substitui seu CRM, contabilidade ou orientação financeira.",lead:"Lead",qualified:"Qualificado",proposal:"Proposta",negotiation:"Negociação",won:"Ganho",lost:"Perdido",deals:"negócios",stale_deals:"Negócios parados: abertos há mais de 30 dias na etapa",low_win_rate:"Taxa de ganho baixa (abaixo de 30%)",concentrated_pipeline:"Funil concentrado em um negócio",empty_pipeline:"Nenhum negócio aberto no funil",ok:"Análise atualizada.",err:"JSON ou negócios inválidos."},
es:{title:"Gestor de Ventas",subtitle:"Oficina de ventas azul acero: etapas del embudo, previsión ponderada, tasa de cierre, ticket medio y alertas de negocios estancados — privado y sin conexión.",k_forecast:"previsión (ganados + ponderado)",k_weighted:"embudo ponderado",k_winrate:"tasa de cierre",k_ticket:"ticket medio",funnel:"Embudo de ventas por etapa",top:"Mayores negocios abiertos (valor × probabilidad)",try:"Analiza tus negocios",tryhint:"Pega JSON como el ejemplo ({\"deals\":[...]}) con etapa, valor, probabilidad, responsable y días.",analyze:"Analizar",limits:"Límites honestos: organizador local de los negocios y probabilidades que ingresas. La previsión es aritmética sobre tus estimaciones, no una garantía de ingresos, y no sustituye tu CRM, contabilidad ni asesoría financiera.",lead:"Lead",qualified:"Calificado",proposal:"Propuesta",negotiation:"Negociación",won:"Ganado",lost:"Perdido",deals:"negocios",stale_deals:"Negocios estancados: abiertos más de 30 días en la etapa",low_win_rate:"Tasa de cierre baja (menos del 30%)",concentrated_pipeline:"Embudo concentrado en un negocio",empty_pipeline:"Ningún negocio abierto en el embudo",ok:"Análisis actualizado.",err:"JSON o negocios no válidos."}};
const COLORS={lead:"#7dd3fc",qualified:"#38bdf8",proposal:"#0ea5e9",negotiation:"#2563eb",won:"#34d399",lost:"#64748b"};
let lang=localStorage.getItem("ara1200-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const fmt=v=>Math.round(v).toLocaleString(lang==="pt"?"pt-BR":lang==="es"?"es":"en-US");
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang],max=Math.max(1,...data.stages.map(s=>s.count));
 document.getElementById("k-forecast").textContent=fmt(data.forecast);
 document.getElementById("k-weighted").textContent=fmt(data.weighted);
 document.getElementById("k-winrate").textContent=data.win_rate.toFixed(1)+"%";
 document.getElementById("k-ticket").textContent=fmt(data.avg_ticket);
 document.getElementById("funnel").innerHTML=data.stages.map(s=>
  '<div class="stage" style="background:'+COLORS[s.stage]+';width:'+(38+62*s.count/max)+'%"><span>'+t[s.stage]+'</span><small>'+s.count+' '+t.deals+' · '+fmt(s.value)+' · '+s.share.toFixed(1)+'%</small></div>').join("");
 document.getElementById("alerts").innerHTML=data.alerts.map(a=>'<span class="alert">'+t[a]+'</span>').join("");
 document.getElementById("rows").innerHTML=data.top_open.map(d=>
  '<div class="row"><strong>'+d.name+'</strong><span>'+t[d.stage]+' · '+fmt(d.value)+' · '+d.owner+' · '+d.days+'d</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1200-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({deals:[{name:"Padaria Horizonte",stage:"proposal",value:15400,probability:55,owner:"Lia",days:7},{name:"Hotel Serra Azul",stage:"negotiation",value:28900,probability:80,owner:"Mara",days:11},{name:"Livraria Página Viva",stage:"won",value:8900,owner:"Lia",days:3}]},null,2);
apply();
</script></body></html>
`
