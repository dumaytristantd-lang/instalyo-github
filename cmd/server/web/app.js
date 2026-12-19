// Instalyo — site public. Les données viennent de data.js, le lanceur Windows de stub.js.
{
// ---------- Données : fournies par data.js (window.INSTALYO_DATA) ----------
const DATA = window.INSTALYO_DATA || {categories:[],packs:[],apps:[],theme:{}};
const CATS = (DATA.categories||[]).map(c=>[c.id,c.name]);
const PACKS = (DATA.packs||[]).map(p=>({n:p.name,d:p.desc,ids:p.apps||[]}));
const catName = Object.fromEntries(CATS);
const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const norm = s => s.toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g,"");
const hue = s => { let h=0; for (const ch of s) h=(h*31+ch.charCodeAt(0))%360; return h; };
const keyOf = a => a.key || a.w || a.ch;
const reHex = /^#[0-9a-fA-F]{6}$/, reIcon = /^\/icons\/[a-f0-9]{32}\.(png|jpg|webp)$/;
const av = a => {
  const bg = reHex.test(a.color||"") ? a.color : `hsl(${hue(keyOf(a))} 55% 42%)`;
  const inner = reIcon.test(a.icon||"") ? `<img src="${esc(a.icon.slice(1))}" alt="" loading="lazy">` : esc(a.n.replace(/[^A-Za-z0-9]/g,"").slice(0,2) || a.n[0]);
  return `<span class="av" style="background:${bg}">${inner}</span>`;
};

// ---------- thème (couleurs, arrondis, cadres, textes) ----------
const FONTS = ["Space Grotesk","Inter","Poppins","Montserrat","Roboto","Outfit","Manrope"];
function applyTheme(t){
  if(!t) return;
  const r = document.documentElement.style;
  if (reHex.test(t.accent||"")) r.setProperty("--accent", t.accent);
  if (reHex.test(t.dark||"")) r.setProperty("--dark", t.dark);
  if (reHex.test(t.highlight||"")) r.setProperty("--hl", t.highlight);
  if (Number.isInteger(t.radius) && t.radius>=0 && t.radius<=28) r.setProperty("--r", t.radius+"px");
  if (Number.isInteger(t.border) && t.border>=0 && t.border<=4) r.setProperty("--bw", t.border+"px");
  if (FONTS.includes(t.font)) {
    r.setProperty("--hf", `"${t.font}"`);
    if (t.font!=="Space Grotesk" && t.font!=="Inter") $("fontLink").href = "https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600&family="+encodeURIComponent(t.font).replace(/%20/g,"+")+":wght@500;700&display=swap";
  }
  if (t.siteName){ $("brandName").textContent = t.siteName; $("footName").textContent = t.siteName; document.title = t.siteName.charAt(0).toUpperCase()+t.siteName.slice(1); }
  if (t.heroTitle){ const h=$("heroTitle"); h.textContent=""; t.heroTitle.split("\n").forEach((line,i)=>{ if(i) h.appendChild(document.createElement("br")); h.appendChild(document.createTextNode(line)); }); }
  if (t.heroText) $("heroText").textContent = t.heroText;
}
applyTheme(DATA.theme);
const safeUrl = u => /^https:\/\//i.test(u||"") ? u : "";

let APPS = [], byId = new Map(), UPDATED = "";
let sel = new Set(), cat = "all", q = "", loaded = false;
let saved = [];
const formStart = Date.now();
try { saved = JSON.parse(localStorage.getItem("instalyo.sel")||"[]"); } catch(e){}
const save = () => { try { localStorage.setItem("instalyo.sel", JSON.stringify([...sel])); } catch(e){} };

// ---------- rendu ----------
$("rCat").innerHTML = CATS.map(([k,v])=>`<option value="${k}">${esc(v)}</option>`).join("") + `<option value="autre">Autre</option>`;

function renderDemo(){
  const want = ["Firefox","VLC","Discord","7-Zip","Spotify"].filter(n=>APPS.some(x=>x.n===n));
  const names = want.length>=3 ? want : APPS.slice(0,5).map(a=>a.n);
  $("demo").innerHTML = names.map((n,i)=>{
    const a = APPS.find(x=>x.n===n); if(!a) return "";
    const st = i<2 ? ["ok","installé (winget)"] : i===2 ? ["ok","déjà à jour"] : i===3 ? ["","en cours…"] : ["","en attente"];
    return `<li>${av(a)}<span>${esc(n)}</span><em class="${st[0]}">${st[1]}</em></li>`;
  }).join("");
}
function renderPacks(){
  $("packList").innerHTML = PACKS.map((p,i)=>{
    const ids = p.ids.filter(id=>byId.has(id));
    if (!ids.length) return "";
    const on = ids.length && ids.every(id=>sel.has(id));
    return `<button type="button" class="pack${on?" on":""}" data-p="${i}" aria-pressed="${!!on}"><h3>${esc(p.n)}</h3><p>${esc(p.d)} ${ids.length} logiciels.</p><span class="ic">${ids.slice(0,7).map(id=>av(byId.get(id))).join("")}</span></button>`;
  }).join("");
}
function renderChips(){
  const counts = {}; APPS.forEach(a=>counts[a.cat]=(counts[a.cat]||0)+1);
  $("chips").innerHTML = [["all","Tout",APPS.length],...CATS.map(([k,v])=>[k,v,counts[k]||0])]
    .map(([k,v,n])=>`<button type="button" class="chip" data-c="${k}" aria-pressed="${cat===k}">${esc(v)}<small>${n}</small></button>`).join("");
}
function appHtml(a){
  const k = keyOf(a), on = sel.has(k);
  const tags = (a.ms?'<span class="tag">Store</span>':"") + (!a.w&&a.ch?'<span class="tag">Chocolatey</span>':"");
  return `<label class="app${on?" on":""}" data-id="${esc(k)}"><input type="checkbox"${on?" checked":""}><span class="box"></span>${av(a)}<span><b>${esc(a.n)}${tags}</b><span class="d">${esc(a.d)}</span>${a.v?`<span class="v">v${esc(a.v)}</span>`:""}</span></label>`;
}
function renderCatalog(){
  if (!loaded) return;
  const nq = norm(q.trim());
  const list = APPS.filter(a=>(cat==="all"||a.cat===cat) && (!nq || norm(a.n+" "+a.d+" "+(a.w||"")+" "+(a.ch||"")).includes(nq)));
  $("qcount").textContent = nq ? `${list.length} résultat${list.length>1?"s":""}` : "";
  if (!list.length){
    $("catalog").innerHTML = `<div class="empty">Aucun logiciel trouvé pour « ${esc(q)} ». <a href="#demande" id="askAdd">Proposez-le au catalogue</a></div>`;
    return;
  }
  $("catalog").innerHTML = CATS.filter(([k])=>list.some(a=>a.cat===k)).map(([k,v])=>{
    const items = list.filter(a=>a.cat===k);
    return `<div class="cat"><h3>${esc(v)} <small>${items.length}</small></h3><div class="grid">${items.map(appHtml).join("")}</div></div>`;
  }).join("") + (UPDATED ? `<p class="sub" style="margin-top:20px;font-size:14px">Versions vérifiées le ${esc(UPDATED)}.</p>` : "");
}
function renderDock(){
  const n = sel.size;
  $("dock").classList.toggle("show", n>0);
  $("dCount").textContent = n;
  $("dLbl").firstChild.textContent = n>1 ? "logiciels sélectionnés" : "logiciel sélectionné";
  $("dNames").textContent = [...sel].map(id=>byId.get(id).n).join(", ");
  $("dGo").textContent = "Installer";
}
function refreshMarks(){
  document.querySelectorAll(".app").forEach(el=>{
    const on = sel.has(el.dataset.id);
    el.classList.toggle("on",on); el.querySelector("input").checked = on;
  });
  renderPacks(); renderDock(); save();
}

// ---------- chargement du catalogue ----------
(function boot(){
  APPS = (DATA.apps||[]).filter(a=>a && a.n && (a.w||a.ch));
  UPDATED = DATA.updated ? new Date(DATA.updated+"T12:00:00").toLocaleDateString("fr-FR") : "";
  byId = new Map(APPS.map(a=>[keyOf(a),a]));
  // lien partagé : ?l=id1,id2 coche ces logiciels (prioritaire sur la sélection gardée)
  const shared = (new URLSearchParams(location.search).get("l")||"").split(",").filter(id=>byId.has(id));
  if (shared.length) { shared.forEach(id=>sel.add(id)); history.replaceState(null,"",location.pathname+location.hash); setTimeout(()=>{ toast(`${shared.length} logiciel${shared.length>1?"s":""} coché${shared.length>1?"s":""} grâce au lien partagé`); }, 300); }
  else saved.forEach(id=>byId.has(id)&&sel.add(id));
  loaded = true;
  if (!APPS.length) { $("catalog").innerHTML = `<div class="empty">Le catalogue est vide pour le moment.</div>`; }
  $("stApps").textContent = APPS.length;
  $("stCats").textContent = CATS.length;
  renderDemo(); renderPacks(); renderChips(); renderCatalog(); renderDock();
})();

// ---------- interactions ----------
$("catalog").addEventListener("change", e=>{
  const el = e.target.closest(".app"); if(!el) return;
  e.target.checked ? sel.add(el.dataset.id) : sel.delete(el.dataset.id);
  refreshMarks();
});
$("catalog").addEventListener("click", e=>{ if (e.target.id==="askAdd"){ $("rName").value = q.trim(); checkDup(); } });
$("chips").addEventListener("click", e=>{
  const b = e.target.closest(".chip"); if(!b) return;
  cat = b.dataset.c; renderChips(); renderCatalog();
});
let qt;
$("q").addEventListener("input", e=>{
  q = e.target.value; clearTimeout(qt);
  qt = setTimeout(()=>{ renderCatalog(); if(q.trim() && scrollY < $("logiciels").offsetTop-200) $("logiciels").scrollIntoView(); }, 120);
});
$("packList").addEventListener("click", e=>{
  const b = e.target.closest(".pack"); if(!b) return;
  const ids = PACKS[b.dataset.p].ids.filter(id=>byId.has(id));
  const all = ids.every(id=>sel.has(id));
  ids.forEach(id=> all ? sel.delete(id) : sel.add(id));
  refreshMarks();
});
$("dClear").addEventListener("click", ()=>{ sel.clear(); refreshMarks(); });
let toastT;
function toast(msg){ const t=$("toast"); t.textContent=msg; t.classList.add("show"); clearTimeout(toastT); toastT=setTimeout(()=>t.classList.remove("show"), 2600); }
$("dShare").addEventListener("click", async ()=>{
  if (!sel.size) return;
  const url = location.origin + location.pathname + "?l=" + [...sel].map(encodeURIComponent).join(",");
  const n = sel.size;
  if (navigator.share && matchMedia("(pointer:coarse)").matches) {
    try { await navigator.share({title:"Ma sélection Instalyo", text:`${n} logiciel${n>1?"s":""} à installer d'un coup`, url}); return; } catch(e){ if (e?.name==="AbortError") return; }
  }
  try { await navigator.clipboard.writeText(url); toast("Lien copié : envoyez-le, il cochera les mêmes logiciels"); }
  catch(e){ prompt("Copiez ce lien :", url); }
});
if (window.INSTALYO_STATIC?.repo && /^https:\/\/github\.com\//.test(window.INSTALYO_STATIC.repo)) $("repoLink").href = window.INSTALYO_STATIC.repo;
else $("repoLink").hidden = true;

// ---------- panneau « Installer » ----------
const chosen = () => [...sel].map(id=>byId.get(id));
const mode = () => document.querySelector('input[name=mode]:checked').value;
function renderGet(){
  const apps = chosen(), n = apps.length;
  $("getN").textContent = `${n} logiciel${n>1?"s":""}`;
  const noCh = apps.filter(a=>!a.ch).map(a=>a.n), noW = apps.filter(a=>!a.w).map(a=>a.n);
  const m = mode();
  const miss = m==="choco" ? noCh : m==="winget" ? noW : apps.filter(a=>!a.ch&&!a.w).map(a=>a.n);
  $("modeWarn").textContent = miss.length ? `Pas disponible avec cette méthode : ${miss.join(", ")}. Leur page officielle s'ouvrira à la place.` : "";
  const ch = apps.filter(a=>a.ch).map(a=>a.ch);
  $("cmdChoco").textContent = ch.length ? `choco upgrade ${ch.join(" ")} -y` : "Aucun de ces logiciels n'est sur Chocolatey.";
  const wg = apps.filter(a=>a.w);
  $("cmdWinget").textContent = wg.length
    ? wg.map(a=>`winget install --id ${a.w} -e${a.ms?" --source msstore":""} --accept-package-agreements --accept-source-agreements`).join("\n")
    : "Aucun de ces logiciels n'est sur winget.";
  $("links").innerHTML = apps.map(a=>{
    const u = safeUrl(a.u);
    return u ? `<a href="${esc(u)}" target="_blank" rel="noopener">${av(a)}<span>${esc(a.n)} ${a.v?`<small>v${esc(a.v)}</small>`:""}</span><em>Site officiel ↗</em></a>` : "";
  }).join("");
}
function openGet(){ if(!sel.size) return; renderGet(); $("get").classList.add("show"); $("getClose").focus(); }
function closeGet(){ $("get").classList.remove("show"); }
$("dGo").addEventListener("click", openGet);
$("getClose").addEventListener("click", closeGet);
$("get").addEventListener("click", e=>{ if(e.target.id==="get") closeGet(); });
document.querySelectorAll("input[name=mode]").forEach(r=>r.addEventListener("change", renderGet));
$("get").addEventListener("click", async e=>{
  const b = e.target.closest("button[data-copy]"); if(!b) return;
  try { await navigator.clipboard.writeText($(b.dataset.copy).textContent); b.textContent = "Copié"; }
  catch(err){ const r=document.createRange(); r.selectNodeContents($(b.dataset.copy)); const s=getSelection(); s.removeAllRanges(); s.addRange(r); b.textContent = "Sélectionné"; }
  setTimeout(()=>b.textContent="Copier", 1600);
});

// ---------- génération de l'installateur ----------
const MARK = "#INSTALYO" + "-PAYLOAD#";
let stub = null;
function loadScript(src){ return new Promise((ok,ko)=>{ const el=document.createElement("script"); el.src=src; el.onload=ok; el.onerror=()=>ko(new Error("Fichier introuvable : "+src)); document.head.appendChild(el); }); }
async function getStub(){
  if (stub) return stub;
  // Le lanceur Windows est fourni compressé (gzip) et encodé en base64 par stub.js.
  if (!window.INSTALYO_STUB) await loadScript("stub.js");
  const bin = Uint8Array.from(atob(window.INSTALYO_STUB.trim()), c=>c.charCodeAt(0));
  const out = new Blob([bin]).stream().pipeThrough(new DecompressionStream("gzip"));
  stub = new Uint8Array(await new Response(out).arrayBuffer());
  return stub;
}
const CRC = (()=>{ const t=new Uint32Array(256); for(let n=0;n<256;n++){let c=n;for(let k=0;k<8;k++)c=c&1?0xEDB88320^(c>>>1):c>>>1;t[n]=c>>>0;} return t; })();
function crc32(u8){ let c=0xFFFFFFFF; for(let i=0;i<u8.length;i++) c=CRC[(c^u8[i])&255]^(c>>>8); return (c^0xFFFFFFFF)>>>0; }
// Zip « stocké » (sans compression) contenant un seul fichier.
function zipOne(name, data){
  const nm = new TextEncoder().encode(name), crc = crc32(data), sz = data.length;
  const d = new Date(), dt = ((d.getFullYear()-1980)<<9)|((d.getMonth()+1)<<5)|d.getDate(), tm = (d.getHours()<<11)|(d.getMinutes()<<5)|(d.getSeconds()>>1);
  const put = (dv, fields) => fields.forEach(([o,v,l])=>l===4?dv.setUint32(o,v,true):dv.setUint16(o,v,true));
  const lh = new DataView(new ArrayBuffer(30));
  put(lh,[[0,0x04034b50,4],[4,20,2],[6,0x0800,2],[8,0,2],[10,tm,2],[12,dt,2],[14,crc,4],[18,sz,4],[22,sz,4],[26,nm.length,2],[28,0,2]]);
  const ch = new DataView(new ArrayBuffer(46));
  put(ch,[[0,0x02014b50,4],[4,20,2],[6,20,2],[8,0x0800,2],[10,0,2],[12,tm,2],[14,dt,2],[16,crc,4],[20,sz,4],[24,sz,4],[28,nm.length,2],[30,0,2],[32,0,2],[34,0,2],[36,0,2],[38,0,4],[42,0,4]]);
  const end = new DataView(new ArrayBuffer(22));
  put(end,[[0,0x06054b50,4],[4,0,2],[6,0,2],[8,1,2],[10,1,2],[12,46+nm.length,4],[16,30+nm.length+sz,4],[20,0,2]]);
  return new Blob([lh,nm,data,ch,nm,end],{type:"application/zip"});
}
// Logo de chaque logiciel pour la fenêtre d'installation : PNG 48×48 (logo du catalogue ou pastille avec initiales).
function loadImg(src){ return new Promise(ok=>{ const im=new Image(); const t=setTimeout(()=>ok(null),4000); im.onload=()=>{clearTimeout(t);ok(im);}; im.onerror=()=>{clearTimeout(t);ok(null);}; im.src=src; }); }
async function iconPNG(a){
  try {
    const S = 48, c = document.createElement("canvas"); c.width = c.height = S;
    const g = c.getContext("2d");
    const im = reIcon.test(a.icon||"") ? await loadImg(a.icon.slice(1)) : null;
    if (im) {
      const k = Math.min(S/im.naturalWidth, S/im.naturalHeight), w = im.naturalWidth*k, h = im.naturalHeight*k;
      g.drawImage(im, (S-w)/2, (S-h)/2, w, h);
    } else {
      g.fillStyle = reHex.test(a.color||"") ? a.color : `hsl(${hue(keyOf(a))} 55% 42%)`;
      g.beginPath(); g.roundRect ? g.roundRect(0,0,S,S,10) : g.rect(0,0,S,S); g.fill();
      g.fillStyle = "#fff"; g.font = "700 20px Inter, Segoe UI, sans-serif"; g.textAlign = "center"; g.textBaseline = "middle";
      g.fillText(a.n.replace(/[^A-Za-z0-9]/g,"").slice(0,2) || a.n[0], S/2, S/2+1);
    }
    return c.toDataURL("image/png").split(",")[1];
  } catch(e) { return ""; }
}
function fileBase(){
  const names = chosen().map(a=>a.n.replace(/[^A-Za-z0-9]+/g,"")).filter(Boolean);
  return "Instalyo-" + (names.length<=4 ? names.join("-") : names.slice(0,3).join("-")+"-et-"+(names.length-3)+"-autres");
}
function showDlg(title, text, steps){
  $("dlgT").textContent = title; $("dlgP").textContent = text;
  $("dlgSteps").innerHTML = steps.map(s=>`<li>${esc(s)}</li>`).join("");
  $("dlg").classList.add("show"); $("dlgClose").focus();
}
$("dlgClose").addEventListener("click", ()=>$("dlg").classList.remove("show"));
$("dlg").addEventListener("click", e=>{ if(e.target.id==="dlg") $("dlg").classList.remove("show"); });
addEventListener("keydown", e=>{ if(e.key==="Escape"){ $("dlg").classList.remove("show"); closeGet(); } });

let downloads = null; const inClaude = !!window.claude;
if (window.claude?.use) window.claude.use("downloads").then(d=>downloads=d).catch(()=>{});

$("getExe").addEventListener("click", async ()=>{
  if (!sel.size) return;
  const btn = $("getExe"); btn.disabled = true; const label = btn.textContent; btn.textContent = "Création…";
  try {
    const s = await getStub();
    const list = chosen();
    const icons = await Promise.all(list.map(iconPNG));
    const apps = list.map((a,i)=>{ const o={n:a.n}; if(a.w)o.w=a.w; if(a.ms)o.ms=1; if(a.ch)o.ch=a.ch; if(safeUrl(a.u))o.u=a.u; if(icons[i])o.i=icons[i]; return o; });
    const payload = new TextEncoder().encode(MARK + JSON.stringify({v:3, mode: mode(), apps}));
    const exe = new Uint8Array(s.length + payload.length); exe.set(s,0); exe.set(payload,s.length);
    const base = fileBase(), n = apps.length;
    const steps = ["Lancez le fichier et acceptez la demande de droits administrateur.","Laissez la fenêtre tourner jusqu'à « Terminé ».","Chaque logiciel est installé ou mis à jour vers sa dernière version stable."];
    if (inClaude) {
      // Dans Claude, un .exe ne peut pas être téléchargé directement : il est livré dans un .zip.
      if (!downloads) throw new Error("Le téléchargement n'est pas disponible dans cette vue.");
      await downloads.save({filename: base + ".zip", data: zipOne(base + ".exe", exe)});
      closeGet();
      showDlg("Votre installateur est prêt", `${n} logiciel${n>1?"s":""} dans ${base}.zip.`, ["Ouvrez le .zip et extrayez le .exe.", ...steps]);
    } else {
      const url = URL.createObjectURL(new Blob([exe],{type:"application/octet-stream"}));
      const a = document.createElement("a"); a.href = url; a.download = base + ".exe"; document.body.appendChild(a); a.click(); a.remove();
      setTimeout(()=>URL.revokeObjectURL(url), 30000);
      if (!window.INSTALYO_STATIC) fetch("api/stats/installer",{method:"POST"}).catch(()=>{});
      closeGet();
      showDlg("Votre installateur est prêt", `${n} logiciel${n>1?"s":""} dans ${base}.exe.`, steps);
    }
  } catch (err) {
    if (err?.code !== "declined") showDlg("Impossible de créer l'installateur", (err?.message || String(err)), ["Réessayez dans un instant."]);
  } finally { btn.disabled = false; btn.textContent = label; }
});

// ---------- demandes d'ajout ----------
function checkDup(){
  const v = norm($("rName").value.trim());
  const hit = v.length>1 && APPS.find(a=>norm(a.n)===v || norm(a.n).replace(/\s/g,"")===v.replace(/\s/g,""));
  $("dupNote").className = "note err" + (hit ? " show" : "");
  $("dupNote").textContent = hit ? `${hit.n} est déjà dans le catalogue (${catName[hit.cat]||""}).` : "";
  return !!hit;
}
$("rName").addEventListener("input", checkDup);

let db = null;
const note = (cls, txt) => { $("rNote").className = "note show " + cls; $("rNote").textContent = txt; };
async function sendRequest(r){
  if (db) { await db.doc("requests/r" + Date.now().toString(36) + Math.random().toString(36).slice(2,8)).set(r); return; }
  if (window.INSTALYO_STATIC) {
    // Site statique (GitHub Pages) : la demande part vers le service de formulaire, qui l'envoie par e-mail.
    const form = window.INSTALYO_STATIC.form || "";
    if (!/^https:\/\//.test(form)) throw new Error("Les demandes d'ajout ne sont pas encore ouvertes. Revenez bientôt !");
    if ($("rSite").value || Date.now()-formStart < 2500) return; // robot : on fait semblant
    const res = await fetch(form, {method:"POST", headers:{"Content-Type":"application/json","Accept":"application/json"},
      body: JSON.stringify({_subject:"Instalyo : demande d'ajout de "+r.name, logiciel:r.name, site:r.url, categorie:catName[r.cat]||r.cat, message:r.why, email:r.email, _replyto:r.email})});
    if (!res.ok) throw new Error(res.status===429 ? "Trop de demandes en ce moment, réessayez dans une minute." : "L'envoi a échoué ("+res.status+"), réessayez plus tard.");
    return;
  }
  if (!inClaude) {
    const body = {name:r.name, url:r.url, cat:r.cat, why:r.why, email:r.email, website:$("rSite").value, t:Date.now()-formStart};
    const res = await fetch("api/requests", {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(body)});
    if (!res.ok) { let m = ""; try { m = (await res.json()).error; } catch(e){} throw new Error(m ? m.charAt(0).toUpperCase()+m.slice(1)+"." : "Le serveur a refusé la demande ("+res.status+")."); }
    return;
  }
  throw new Error("L'envoi n'est pas disponible dans cette vue.");
}
$("reqForm").addEventListener("submit", async e=>{
  e.preventDefault();
  const name = $("rName").value.trim(), url = $("rUrl").value.trim();
  if (!name) return note("err","Indiquez le nom du logiciel.");
  if (checkDup()) return note("err","Ce logiciel est déjà disponible : cherchez-le dans le catalogue.");
  if (!/^https?:\/\/[^\s.]+\.[^\s]+$/i.test(url)) return note("err","Indiquez l'adresse du site officiel, commençant par https://");
  const mail = $("rMail").value.trim();
  if (!mail) return note("err","Indiquez votre adresse e-mail : elle est obligatoire.");
  if (!/^[^\s@<>"]+@[^\s@<>"]+\.[^\s@<>"]+$/.test(mail) || mail.length>120) return note("err","Cette adresse e-mail ne semble pas valide.");
  $("rSend").disabled = true;
  try {
    await sendRequest({name, url, cat: $("rCat").value, why: $("rWhy").value.trim(), email: mail, status: "nouvelle", at: Date.now()});
    $("reqForm").reset(); checkDup();
    note("ok", `Merci ! La demande pour « ${name} » a bien été envoyée.`);
  } catch(err){ note("err", err?.message || "Envoi impossible, réessayez."); }
  finally { $("rSend").disabled = false; }
});

const STATUS = ["nouvelle","ajoutée","refusée"];
function renderReqs(docs){
  $("reqs").hidden = false;
  if (!docs.length){ $("reqList").innerHTML = `<p class="sub" style="margin:0">Aucune demande pour l'instant.</p>`; return; }
  $("reqList").innerHTML = docs.map(d=>{
    const r = d.data();
    const link = safeUrl(r.url) ? `<a href="${esc(r.url)}" target="_blank" rel="noopener">${esc(r.name)}</a>` : esc(r.name);
    return `<div class="req"><b>${link}</b><span>${esc(catName[r.cat]||"Autre")} · ${esc(new Date(r.at||0).toLocaleDateString("fr-FR"))}${r.email?" · "+esc(r.email):""}</span><button type="button" data-id="${esc(d.id)}" data-s="${esc(r.status||"nouvelle")}">${esc(r.status||"nouvelle")}</button>${r.why?`<span style="flex-basis:100%">${esc(r.why)}</span>`:""}</div>`;
  }).join("");
}
$("reqList").addEventListener("click", async e=>{
  const b = e.target.closest("button[data-id]"); if(!b||!db) return;
  const next = STATUS[(STATUS.indexOf(b.dataset.s)+1)%STATUS.length];
  try { await db.doc("requests/"+b.dataset.id).update({status: next}); } catch(err){}
});
if (window.claude?.use) window.claude.use("db").then(d=>{
  db = d; if (!db) return;
  db.collection("requests").orderBy("at","desc").limit(200).onSnapshot(s=>renderReqs(s.docs), ()=>{});
}).catch(()=>{});
}

