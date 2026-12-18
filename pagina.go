package main

// Trilingual page: EN default, PT/ES selector persisted in localStorage.
const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1788 — Sports Data Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 520px at 88% -10%,#22d3ee33,transparent),radial-gradient(700px 500px at -10% 110%,#22d3ee22,transparent),#0a0f14;color:#f8fafc;min-height:100vh}
.wrap{max-width:1140px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(28px,5vw,48px);margin:4px 0;line-height:1.05}.sub{color:#cbd5e1;max-width:660px;line-height:1.55}
.badge{color:#22d3ee;font-weight:800;letter-spacing:.18em}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.07);padding:5px;border-radius:999px;backdrop-filter:blur(12px);flex-wrap:wrap}
.langs button{border:0;background:transparent;color:#f8fafc;padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#22d3ee;color:#111827}
.card{background:rgba(15,23,42,.72);border:1px solid #22d3ee55;border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.45);min-width:0}
.grid{display:grid;gap:18px;margin-top:20px;grid-template-columns:1.25fr .75fr}@media(max-width:840px){.grid{grid-template-columns:1fr}}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:12px;margin-top:16px}
.metric{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.09);border-radius:18px;padding:16px;min-width:0}
.metric b{font-size:clamp(22px,3.6vw,34px);display:block;color:#22d3ee;overflow-wrap:anywhere}
.metric span,.fld span{color:#cbd5e1;font-size:13px;line-height:1.35}
.fld{display:flex;flex-direction:column;gap:6px;flex:1 1 140px;min-width:0}
input{background:#0a0f14;border:1px solid #22d3ee66;color:#f8fafc;border-radius:12px;padding:12px;font-size:16px;width:100%}
form{display:flex;flex-wrap:wrap;gap:12px;align-items:end}
button.go{background:#22d3ee;color:#111827;border:0;border-radius:999px;padding:13px 26px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#22d3ee;border:1px solid #22d3ee;border-radius:999px;padding:12px 22px;font-weight:700;cursor:pointer}
.chips{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}
.chip{background:#22d3ee1f;border:1px solid #22d3ee66;border-radius:999px;padding:9px 15px;font-weight:600}
.note{color:#cbd5e1;line-height:1.55}footer{color:#94a3b8;margin-top:22px;font-size:13px}
svg{width:100%;height:auto;display:block}
</style></head><body><div class="wrap">
<header><div><div class="badge">ARA 1788</div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><svg viewBox="0 0 700 380" role="img"><rect x="40" y="30" width="620" height="320" rx="18" fill="rgba(8,47,73,.55)" stroke="#22d3ee" stroke-width="2"/><line x1="350" y1="30" x2="350" y2="350" stroke="#cffafe" opacity=".5"/><circle cx="350" cy="190" r="55" fill="none" stroke="#cffafe" opacity=".5"/><rect x="520" y="110" width="140" height="160" fill="none" stroke="#cffafe" opacity=".6"/><rect x="610" y="155" width="50" height="70" fill="none" stroke="#cffafe" opacity=".6"/><circle cx="470" cy="90" r="10" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="520" cy="150" r="16" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="430" cy="210" r="8" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="560" cy="230" r="20" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="380" cy="120" r="7" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="600" cy="120" r="9" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="500" cy="300" r="12" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="330" cy="260" r="6" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="580" cy="310" r="8" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><circle cx="450" cy="320" r="7" fill="#22d3ee" opacity=".75" stroke="#ecfeff" stroke-width="1.5"/><path d="M60 330 Q300 250 640 60" stroke="#22d3ee" stroke-width="3" stroke-dasharray="7 8" fill="none"/></svg><div class="metrics" id="metrics"></div></section>
<section class="card"><h2 data-i18n="calculate"></h2>
<form id="form"><label class="fld"><span data-i18n="in_xg_for"></span><input id="f_xg_for" type="number" step="0.1" value="2.4"></label><label class="fld"><span data-i18n="in_xg_against"></span><input id="f_xg_against" type="number" step="0.1" value="1.1"></label><label class="fld"><span data-i18n="in_shots"></span><input id="f_shots" type="number" step="1" value="14"></label><label class="fld"><span data-i18n="in_goals"></span><input id="f_goals" type="number" step="1" value="2"></label><label class="fld"><span data-i18n="in_possession"></span><input id="f_possession" type="number" step="1" value="58"></label><button class="go" type="submit" data-i18n="calculate"></button><button class="ghost" type="button" id="demoBtn" data-i18n="demo"></button></form>
<h3 data-i18n="result"></h3><div class="metrics" id="rows"></div>
<p class="note" data-i18n="note"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="highlights"></h2><div class="chips"><span class="chip" data-i18n="chip0"></span><span class="chip" data-i18n="chip1"></span><span class="chip" data-i18n="chip2"></span><span class="chip" data-i18n="chip3"></span></div></section>
<footer data-i18n="footer"></footer></div>
<script>
const I18N = {"en": {"title": "Sports Data Lab", "subtitle": "A transparent expected-goals lab: chance quality, finishing delta and a simple logistic win estimate.", "hero": "Shot scatter on the pitch", "note": "A teaching model with a published formula, not tracking data and not a prediction guarantee. Real xG models use shot location, angle and context this lab does not have.", "footer": "ARA 1788 · 127.0.0.1:17880 · local only, no data leaves this machine", "calculate": "Calculate", "result": "Result", "demo": "Load demo", "highlights": "Highlights", "error": "Please check the values and try again.", "in_xg_for": "xG created", "in_xg_against": "xG conceded", "in_shots": "Shots", "in_goals": "Goals scored", "in_possession": "Possession %", "out_xg_diff": "xG difference", "out_xg_per_shot": "xG per shot", "out_finishing_delta": "Finishing delta (goals − xG)", "out_xg_share_pct": "xG share", "out_win_prob_pct": "Win estimate (logistic)", "chip0": "xG = chance quality", "chip1": "Delta = finishing vs xG", "chip2": "Logistic, k = 0.9", "chip3": "No tracking data"}, "pt": {"title": "Sports Data Lab", "subtitle": "Um laboratório transparente de gols esperados: qualidade das chances, delta de finalização e estimativa logística simples de vitória.", "hero": "Dispersão de chutes no campo", "note": "Um modelo didático com fórmula publicada, não é dado de rastreamento nem garantia de previsão. Modelos reais de xG usam posição, ângulo e contexto que este laboratório não tem.", "footer": "ARA 1788 · 127.0.0.1:17880 · só local, nenhum dado sai desta máquina", "calculate": "Calcular", "result": "Resultado", "demo": "Carregar demo", "highlights": "Destaques", "error": "Confira os valores e tente de novo.", "in_xg_for": "xG criado", "in_xg_against": "xG cedido", "in_shots": "Chutes", "in_goals": "Gols marcados", "in_possession": "Posse de bola %", "out_xg_diff": "Diferença de xG", "out_xg_per_shot": "xG por chute", "out_finishing_delta": "Delta de finalização (gols − xG)", "out_xg_share_pct": "Parcela do xG", "out_win_prob_pct": "Estimativa de vitória (logística)", "chip0": "xG = qualidade da chance", "chip1": "Delta = finalização vs xG", "chip2": "Logística, k = 0,9", "chip3": "Sem dado de rastreamento"}, "es": {"title": "Sports Data Lab", "subtitle": "Un laboratorio transparente de goles esperados: calidad de ocasiones, delta de definición y estimación logística simple de victoria.", "hero": "Dispersión de tiros en el campo", "note": "Un modelo didáctico con fórmula publicada, no es dato de seguimiento ni garantía de predicción. Los modelos reales de xG usan posición, ángulo y contexto que este laboratorio no tiene.", "footer": "ARA 1788 · 127.0.0.1:17880 · solo local, ningún dato sale de esta máquina", "calculate": "Calcular", "result": "Resultado", "demo": "Cargar demo", "highlights": "Destacados", "error": "Revisa los valores e inténtalo de nuevo.", "in_xg_for": "xG creado", "in_xg_against": "xG concedido", "in_shots": "Tiros", "in_goals": "Goles marcados", "in_possession": "Posesión %", "out_xg_diff": "Diferencia de xG", "out_xg_per_shot": "xG por tiro", "out_finishing_delta": "Delta de definición (goles − xG)", "out_xg_share_pct": "Cuota de xG", "out_win_prob_pct": "Estimación de victoria (logística)", "chip0": "xG = calidad de la ocasión", "chip1": "Delta = definición vs xG", "chip2": "Logística, k = 0,9", "chip3": "Sin datos de seguimiento"}};
const FIELDS = ["xg_for", "xg_against", "shots", "goals", "possession"];
const OUTS = [{"k": "xg_diff", "suffix": ""}, {"k": "xg_per_shot", "suffix": ""}, {"k": "finishing_delta", "suffix": ""}, {"k": "xg_share_pct", "suffix": "%"}, {"k": "win_prob_pct", "suffix": "%"}];
let lang = localStorage.getItem("ara1788-lang") || "en";
let last = null;
function t(k){ return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function render(d){ last = d;
  const html = OUTS.map(o => '<div class="metric"><b>' + d[o.k] + o.suffix + '</b><span>' + t("out_"+o.k) + '</span></div>').join("");
  document.getElementById("metrics").innerHTML = html;
  document.getElementById("rows").innerHTML = html;
}
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(el => el.textContent = t(el.dataset.i18n));
  document.querySelectorAll(".langs button").forEach(b => b.classList.toggle("on", b.dataset.lang === lang));
  if (last) render(last);
}
document.querySelectorAll(".langs button").forEach(b => b.onclick = () => {
  lang = b.dataset.lang; localStorage.setItem("ara1788-lang", lang); applyLang();
});
async function loadDemo(){ const r = await fetch("/api/demo"); render(await r.json()); }
document.getElementById("demoBtn").onclick = loadDemo;
document.getElementById("form").onsubmit = async e => {
  e.preventDefault();
  const body = {}; FIELDS.forEach(f => body[f] = parseFloat(document.getElementById("f_"+f).value));
  const r = await fetch("/api/analyze", {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
  const d = await r.json();
  if (!r.ok) { alert(t("error")); return; }
  render(d);
};
applyLang(); loadDemo();
</script></body></html>
`
