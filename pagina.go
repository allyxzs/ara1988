package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Kids Cooking Planner · ara1988</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#22d3ee33,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#22d3ee}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#22d3ee;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#22d3ee;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#22d3ee;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#22d3ee;border:1.5px solid #22d3ee;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#22d3ee14;border:1px solid #22d3ee55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:#22d3ee;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:minmax(260px,5fr) minmax(300px,7fr);gap:22px}@media(max-width:760px){.wrap{grid-template-columns:1fr}}.note{border-width:2px;font-weight:700}.stat b{font-size:22px}.warn{background:#12303a;border-color:#22d3ee88;color:#d9f6fd}
</style></head><body>
<header><div><h1><span class="num">ara1988</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="320" height="200" role="img" aria-label="hero"><rect x="10" y="26" width="300" height="12" rx="6" fill="#22d3ee"/><path d="M196 26 a42 42 0 0 1 84 0 z" fill="#16202f" stroke="#22d3ee" stroke-width="4"/><circle cx="216" cy="18" r="8" fill="#facc15"/><circle cx="229" cy="10" r="8" fill="#f87171"/><circle cx="242" cy="18" r="8" fill="#facc15"/><circle cx="255" cy="10" r="8" fill="#f87171"/><circle cx="268" cy="18" r="8" fill="#facc15"/><rect x="20" y="146" width="118" height="20" rx="7" fill="#16202f" stroke="#22d3ee" stroke-width="3"/><rect x="30" y="166" width="12" height="20" fill="#26344c"/><rect x="116" y="166" width="12" height="20" fill="#26344c"/><rect x="82" y="106" width="118" height="20" rx="7" fill="#16202f" stroke="#22d3ee" stroke-width="3"/><rect x="92" y="126" width="12" height="60" fill="#26344c"/><rect x="178" y="126" width="12" height="60" fill="#26344c"/><rect x="144" y="66" width="118" height="20" rx="7" fill="#16202f" stroke="#22d3ee" stroke-width="3"/><rect x="154" y="86" width="12" height="100" fill="#26344c"/><rect x="240" y="86" width="12" height="100" fill="#26344c"/><circle cx="74" cy="128" r="16" fill="#22d3ee"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Kids Cooking Planner", "subtitle": "Age-appropriate tasks and safety, planned before the aprons", "hero": "The step stool by the counter, bowl within reach", "run": "Plan the session", "demo": "Load demo", "result": "Session plan", "note": "An adult supervises the whole session, always — heat and sharp knives stay adult-only.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_age": "Child age (years)", "f_kids": "Kids cooking", "f_adults": "Adults supervising", "f_minutes": "Session length (min)", "f_recipe": "Recipe", "opt_fruit_salad": "Fruit salad", "opt_pancakes": "Pancakes", "opt_pizza": "Pizza", "opt_soup": "Soup", "r_recipe": "Recipe", "r_age_band": "Age band", "r_kid_tasks": "Kid tasks (with adult nearby)", "r_adult_tasks": "Adult-only tasks", "r_kids_per_adult": "Kids per adult", "r_recommended_max_min": "Suggested max (min)", "r_blocks": "Session blocks (min)", "r_warnings": "Safety notes", "c_wash": "wash produce", "c_tear": "tear herbs & lettuce", "c_stir_cold": "stir cold mixtures", "c_measure": "measure ingredients", "c_spread": "spread sauce", "c_knead": "knead dough", "c_cut_soft": "cut soft food (table knife)", "c_crack_egg": "crack eggs", "c_flip_supervised": "flip with adult hand nearby", "c_read_recipe": "read the recipe aloud", "c_sharp_knife": "sharp knives", "c_use_heat": "oven & stove", "c_drain_hot": "drain hot liquids", "c_flip": "flipping at the stove", "c_wash_prep": "wash & prep", "c_cook": "cook", "c_taste": "taste together", "c_cleanup": "cleanup game", "w_adult_supervision": "Adult supervision for the entire session, without exception.", "w_heat_adult": "This recipe uses heat: oven, stove and hot pans are adult-only.", "w_session_long": "Long session for this age: split it or add a movement break.", "w_ratio_high": "Many kids per adult: add another adult or split into groups.", "w_allergies": "Check allergies and choking hazards (whole grapes, nuts) before starting."}, "pt": {"title": "Kids Cooking Planner", "subtitle": "Tarefas por idade e segurança, planejadas antes dos aventais", "hero": "O banquinho junto à bancada, tigela ao alcance", "run": "Planejar a sessão", "demo": "Carregar demo", "result": "Plano da sessão", "note": "Um adulto supervisiona a sessão inteira, sempre — calor e facas afiadas são só do adulto.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_age": "Idade da criança (anos)", "f_kids": "Crianças cozinhando", "f_adults": "Adultos supervisionando", "f_minutes": "Duração da sessão (min)", "f_recipe": "Receita", "opt_fruit_salad": "Salada de frutas", "opt_pancakes": "Panquecas", "opt_pizza": "Pizza", "opt_soup": "Sopa", "r_recipe": "Receita", "r_age_band": "Faixa etária", "r_kid_tasks": "Tarefas da criança (adulto perto)", "r_adult_tasks": "Tarefas só do adulto", "r_kids_per_adult": "Crianças por adulto", "r_recommended_max_min": "Máximo sugerido (min)", "r_blocks": "Blocos da sessão (min)", "r_warnings": "Notas de segurança", "c_wash": "lavar os alimentos", "c_tear": "rasgar ervas e folhas", "c_stir_cold": "mexer misturas frias", "c_measure": "medir ingredientes", "c_spread": "espalhar o molho", "c_knead": "sovar a massa", "c_cut_soft": "cortar comida macia (faca de mesa)", "c_crack_egg": "quebrar ovos", "c_flip_supervised": "virar com a mão do adulto perto", "c_read_recipe": "ler a receita em voz alta", "c_sharp_knife": "facas afiadas", "c_use_heat": "forno e fogão", "c_drain_hot": "escorrer líquidos quentes", "c_flip": "virar no fogão", "c_wash_prep": "lavar e preparar", "c_cook": "cozinhar", "c_taste": "provar juntos", "c_cleanup": "jogo da limpeza", "w_adult_supervision": "Supervisão adulta durante toda a sessão, sem exceção.", "w_heat_adult": "Esta receita usa calor: forno, fogão e panelas quentes são só do adulto.", "w_session_long": "Sessão longa para esta idade: divida ou faça uma pausa para se mexer.", "w_ratio_high": "Muitas crianças por adulto: chame outro adulto ou divida em grupos.", "w_allergies": "Confira alergias e risco de engasgo (uvas inteiras, castanhas) antes de começar."}, "es": {"title": "Kids Cooking Planner", "subtitle": "Tareas por edad y seguridad, planificadas antes de los delantales", "hero": "El taburete junto a la encimera, cuenco al alcance", "run": "Planificar la sesión", "demo": "Cargar demo", "result": "Plan de la sesión", "note": "Un adulto supervisa toda la sesión, siempre — el calor y los cuchillos afilados son solo del adulto.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_age": "Edad del niño/a (años)", "f_kids": "Niños cocinando", "f_adults": "Adultos supervisando", "f_minutes": "Duración de la sesión (min)", "f_recipe": "Receta", "opt_fruit_salad": "Ensalada de frutas", "opt_pancakes": "Panqueques", "opt_pizza": "Pizza", "opt_soup": "Sopa", "r_recipe": "Receta", "r_age_band": "Franja de edad", "r_kid_tasks": "Tareas del niño/a (adulto cerca)", "r_adult_tasks": "Tareas solo del adulto", "r_kids_per_adult": "Niños por adulto", "r_recommended_max_min": "Máximo sugerido (min)", "r_blocks": "Bloques de la sesión (min)", "r_warnings": "Notas de seguridad", "c_wash": "lavar los alimentos", "c_tear": "romper hierbas y hojas", "c_stir_cold": "remover mezclas frías", "c_measure": "medir ingredientes", "c_spread": "untar la salsa", "c_knead": "amasar", "c_cut_soft": "cortar comida blanda (cuchillo de mesa)", "c_crack_egg": "cascar huevos", "c_flip_supervised": "dar la vuelta con la mano del adulto cerca", "c_read_recipe": "leer la receta en voz alta", "c_sharp_knife": "cuchillos afilados", "c_use_heat": "horno y cocina", "c_drain_hot": "escurrir líquidos calientes", "c_flip": "dar la vuelta en la cocina", "c_wash_prep": "lavar y preparar", "c_cook": "cocinar", "c_taste": "probar juntos", "c_cleanup": "juego de limpieza", "w_adult_supervision": "Supervisión adulta durante toda la sesión, sin excepción.", "w_heat_adult": "Esta receta usa calor: horno, cocina y sartenes calientes son solo del adulto.", "w_session_long": "Sesión larga para esta edad: divídela o añade una pausa de movimiento.", "w_ratio_high": "Muchos niños por adulto: suma otro adulto o divide en grupos.", "w_allergies": "Verifica alergias y riesgo de atragantamiento (uvas enteras, frutos secos) antes de empezar."}};
var FIELDS=[{"id": "age", "type": "number", "options": null, "default": 7}, {"id": "kids", "type": "number", "options": null, "default": 4}, {"id": "adults", "type": "number", "options": null, "default": 2}, {"id": "minutes", "type": "number", "options": null, "default": 45}, {"id": "recipe", "type": "select", "options": ["fruit_salad", "pancakes", "pizza", "soup"], "default": "pancakes"}];

var lang=localStorage.getItem("ara1988-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function code(x){var v=t("c_"+x);return v!==("c_"+x)?v:t("opt_"+x)!==("opt_"+x)?t("opt_"+x):String(x).replace(/_/g," ");}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):code(x);}).join(" · ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return code(k)+": "+v[k];}).join(" · ");
  if(typeof v==="string")return code(v);
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1988-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
