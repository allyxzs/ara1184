package main

const paginaHTML = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1184 — Grief Plan</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#f8fafc;background:radial-gradient(900px 500px at 85% -10%,#7c2d12,transparent),linear-gradient(160deg,#160a04,#020617);min-height:100vh}
.wrap{max-width:1080px;margin:auto;padding:28px 18px 48px}.top{display:flex;flex-wrap:wrap;gap:14px;justify-content:space-between;align-items:center}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:#ffffff14;border:1px solid #ffffff2a;border-radius:999px;padding:5px;backdrop-filter:blur(10px)}
.pill button{border:0;border-radius:999px;padding:7px 14px;background:transparent;color:#e2e8f0;cursor:pointer;font-weight:700}.pill button.on{background:#fb923c;color:#0f172a}
h1{font-size:clamp(30px,6vw,54px);margin:18px 0 6px;line-height:1.05}.sub{color:#fb923c;font-size:clamp(16px,2.6vw,21px);max-width:760px}
.grid{display:grid;grid-template-columns:1fr;gap:18px;margin-top:24px}@media(max-width:760px){.grid{grid-template-columns:1fr}}
.card{background:rgba(124,45,18,.36);border:1px solid #ffffff24;border-radius:24px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 18px 50px #0008}
.art{height:230px;border-radius:24px;background:linear-gradient(180deg,#fde68a33 0 38%,#fb923c 39% 42%,#7c2d12 43% 68%,#00000066 69%);clip-path:polygon(0 22%,100% 8%,100% 100%,0 100%);margin-bottom:18px;position:relative}.art:after{content:"desert horizon";position:absolute;left:18px;bottom:14px;letter-spacing:.18em;text-transform:uppercase;font-size:12px;color:#fff;opacity:.85}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:12px}.metric{background:#00000038;border-radius:18px;padding:16px}.metric b{font-size:38px;display:block;color:#fb923c}.metric span{color:#cbd5e1;font-size:13px}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid #ffffff30;background:#020617cc;color:#e2e8f0;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;cursor:pointer;background:#fb923c;color:#0f172a;margin:12px 8px 0 0}.btn.ghost{background:#ffffff18;color:#f1f5f9}
pre{white-space:pre-wrap;word-break:break-word;background:#020617cc;border-radius:16px;padding:16px;min-height:90px;color:#e2e8f0}
.disc{border-left:4px solid #fb923c;color:#e2e8f0}footer{color:#94a3b8;margin-top:22px;font-size:13px}
</style></head><body><div class="wrap">
<div class="top"><span class="pill">ARA 1184 · Go</span>
<span class="pill" role="group" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></span></div>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid"><section class="card"><div class="art"></div><p data-i18n="desc"></p>
<div class="metrics"><div class="metric"><b>8</b><span data-i18n="m1"></span></div>
<div class="metric"><b>3</b><span data-i18n="m2"></span></div>
<div class="metric"><b>37.5%</b><span data-i18n="m3"></span></div></div></section>
<section class="card"><label data-i18n="input"></label>
<textarea id="input">{"tasks": [{"title": "Sort documents", "area": "practical", "due_in_days": 2, "energy": 3, "done": true}, {"title": "Write a letter", "area": "emotional", "due_in_days": 5, "energy": 2, "done": false}, {"title": "Call a friend", "area": "social", "due_in_days": 1, "energy": 1, "done": false}, {"title": "Visit a meaningful place", "area": "ritual", "due_in_days": 7, "energy": 2, "done": false}, {"title": "Pay a bill", "area": "practical", "due_in_days": 3, "energy": 2, "done": true}, {"title": "Rest without guilt", "area": "emotional", "due_in_days": 0, "energy": 1, "done": true}, {"title": "Share a meal", "area": "social", "due_in_days": 4, "energy": 2, "done": false}, {"title": "Light a candle", "area": "ritual", "due_in_days": 6, "energy": 1, "done": false}]}</textarea>
<button class="btn ghost" id="demoBtn" data-i18n="demo"></button><button class="btn" id="goBtn" data-i18n="analyze"></button>
<h3 data-i18n="result"></h3><pre id="out"></pre></section></div>
<section class="card disc" style="margin-top:18px"><p data-i18n="disclaimer"></p></section>
<footer data-i18n="footer"></footer></div>
<script>
const I18N={"en": {"title": "ARA 1184 — Grief Plan", "subtitle": "One small step across the desert at a time — practical and emotional tasks, at your pace.", "desc": "A gentle task plan after a loss: practical, emotional, social and ritual steps sorted by energy and due day.", "demo": "Load demo", "analyze": "Analyze", "input": "Your data (JSON, stays local)", "result": "Result", "disclaimer": "Honest limits: this is a private self-reflection aid, not therapy, diagnosis or medical advice, and it does not replace a qualified professional or support service. If you ever feel you might harm yourself, please contact local emergency services or a trusted person right away. Nothing leaves this machine.", "footer": "Local & private · 127.0.0.1 only · no account, no tracking", "language": "Language", "m1": "Tasks", "m2": "Done", "m3": "Progress", "loading": "Loading demo…", "error": "Could not analyze. Check the JSON and try again."}, "pt": {"title": "ARA 1184 — Plano de Luto", "subtitle": "Um pequeno passo pelo deserto de cada vez — tarefas práticas e emocionais, no seu ritmo.", "desc": "Um plano gentil de tarefas após uma perda: passos práticos, emocionais, sociais e rituais por energia e prazo.", "demo": "Carregar demonstração", "analyze": "Analisar", "input": "Seus dados (JSON, fica local)", "result": "Resultado", "disclaimer": "Limites honestos: isto é um apoio privado de autorreflexão, não é terapia, diagnóstico nem orientação médica, e não substitui profissional qualificado ou serviço de apoio. Se algum dia sentir que pode se machucar, procure imediatamente o serviço de emergência local ou uma pessoa de confiança. Nada sai desta máquina.", "footer": "Local e privado · só 127.0.0.1 · sem conta, sem rastreamento", "language": "Idioma", "m1": "Tarefas", "m2": "Feitas", "m3": "Progresso", "loading": "Carregando demonstração…", "error": "Não foi possível analisar. Confira o JSON e tente de novo."}, "es": {"title": "ARA 1184 — Plan de Duelo", "subtitle": "Un pequeño paso por el desierto cada vez — tareas prácticas y emocionales, a tu ritmo.", "desc": "Un plan amable de tareas tras una pérdida: pasos prácticos, emocionales, sociales y rituales por energía y plazo.", "demo": "Cargar demostración", "analyze": "Analizar", "input": "Tus datos (JSON, queda local)", "result": "Resultado", "disclaimer": "Límites honestos: esto es un apoyo privado de autorreflexión, no es terapia, diagnóstico ni consejo médico, y no sustituye a un profesional cualificado ni a un servicio de apoyo. Si alguna vez sientes que podrías hacerte daño, contacta de inmediato con emergencias locales o una persona de confianza. Nada sale de esta máquina.", "footer": "Local y privado · solo 127.0.0.1 · sin cuenta, sin rastreo", "language": "Idioma", "m1": "Tareas", "m2": "Hechas", "m3": "Progreso", "loading": "Cargando demostración…", "error": "No se pudo analizar. Revisa el JSON e inténtalo de nuevo."}};let lang=localStorage.getItem('ara1184-lang')||'en';if(!I18N[lang])lang='en';
function apply(){document.documentElement.lang=lang==='pt'?'pt-BR':lang;document.querySelectorAll('[data-i18n]').forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===lang));}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem('ara1184-lang',lang);apply();});
async function show(url,opts){const out=document.getElementById('out');out.textContent=I18N[lang].loading;
try{const r=await fetch(url,opts);const j=await r.json();out.textContent=JSON.stringify(j,null,2);if(j.input)document.getElementById('input').value=JSON.stringify(j.input,null,2);}
catch(e){out.textContent=I18N[lang].error;}}
document.getElementById('demoBtn').onclick=()=>show('/api/demo');
document.getElementById('goBtn').onclick=()=>show('/api/analyze',{method:'POST',headers:{'Content-Type':'application/json'},body:document.getElementById('input').value});
apply();
</script></body></html>`
