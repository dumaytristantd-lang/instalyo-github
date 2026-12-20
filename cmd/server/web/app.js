// Instalyo — site public. Les données viennent de data.js, le lanceur Windows de stub.js.
{
// ---------- Données : fournies par data.js (window.INSTALYO_DATA) ----------
const DATA = window.INSTALYO_DATA || {categories:[],packs:[],apps:[],theme:{}};
// ---------- langue : ?lang=en|fr, sinon le choix gardé, sinon la langue du navigateur ----------
const LANG = (()=>{ let l = new URLSearchParams(location.search).get("lang");
  if (l!=="en" && l!=="fr") { try { l = localStorage.getItem("instalyo.lang"); } catch(e){} }
  if (l!=="en" && l!=="fr") l = /^fr\b/i.test(navigator.language||"fr") ? "fr" : "en";
  try { localStorage.setItem("instalyo.lang", l); } catch(e){}
  return l; })();
const EN_ = LANG==="en", L = (fr,en) => EN_ ? en : fr;
const UI_EN = {"allsw": "All apps", "src": "Source code", "legal": "Legal notice", "priv": "Privacy", "terms": "Terms of use", "cgu": "By downloading, you accept the <a href=\"en/terms/\">terms of use</a>: the installer accepts the licenses of the chosen apps for you.", "w4": "<a href=\"en/privacy/\">Privacy policy</a>", "cookies": "Cookie settings", "nav1": "Software", "nav3": "How it works", "nav4": "Suggest an app", "heroT": "All your apps.<br>One installer.", "heroP": "Check what you need, then install everything at once with our .exe, with Chocolatey or from the official websites. Always the latest stable version.", "trust": "Free · <span class=\"noads\">no ads · </span>no bundled software · <a href=\"#confiance\">public source code</a>", "st1": "apps", "st2": "categories", "st3": "ways to install", "packsT": "Ready-made packs", "packsP": "One click checks a whole set of apps. You can then add or remove some.", "catT": "The catalog", "catP": "Every app is available through winget (Microsoft), Chocolatey or its official website. The version shown is the latest stable one known to the catalog; installation always fetches the newest.", "loading": "Loading the catalog…", "trT": "Why you can trust us", "trP": "An installer that installs other programs should be checked. Here is exactly what Instalyo does, and doesn't do.", "tr1": "Nothing is hosted here", "tr1p": "Each app is downloaded from its publisher's official servers, through winget (Microsoft) or Chocolatey. Instalyo modifies no files.", "tr2": "No bundled software", "tr2p": "No toolbars, no “partner offers”, no hidden checkboxes: only the apps you check get installed.", "tr3": "Public source code", "tr3p": "All the code of the website and the installer is public. <a id=\"repoLink\" href=\"https://github.com/\" target=\"_blank\" rel=\"noopener\">View the code on GitHub ↗</a>", "tr4": "Check it yourself", "tr4p": "Before running the file, have it scanned by more than 60 antivirus engines: <a href=\"https://www.virustotal.com/gui/home/upload\" target=\"_blank\" rel=\"noopener\">VirusTotal ↗</a>", "ssT": "“Windows protected your PC”?", "ssP": "That's normal: Windows shows this message for any recent program it doesn't know yet, even a safe one. To continue:", "ssL": "<li>Click <b>More info</b>.</li><li>Then <b>Run anyway</b>.</li>", "ssImg": "<strong>Windows protected your PC</strong>Microsoft Defender SmartScreen prevented an unrecognized app from starting.<br><u>More info</u><br><span>Run anyway</span>", "howT": "How it works", "howP": "Instalyo relies on winget (the Windows package manager) and Chocolatey. Both download installers from the publishers' official servers.", "h1": "Check", "h1p": "Pick your apps from the catalog or start from a pack.", "h2": "Download", "h2p": "Choose the method: our .exe (winget then Chocolatey), Chocolatey only, or links to the official websites.", "h3": "Run", "h3p": "It asks for admin rights once, then installs or updates each app to its latest stable version.", "faq": "<details><summary>Will it work on my PC?</summary><p>Yes on Windows 10 (version 1809 or later) and Windows 11. If winget is missing, the installer tells you how to add “App Installer” from the Microsoft Store.</p></details>\n    <details><summary>How do I update my apps later?</summary><p>Keep the downloaded .exe file. Run it again whenever you like: it updates each app to its latest stable version and leaves the ones already up to date alone.</p></details>\n    <details><summary>What if an app is already installed?</summary><p>It's updated to the latest stable version, or reported as “up to date”.</p></details>\n    <details><summary>Is it really the latest version?</summary><p>Yes. winget and Chocolatey always install the most recent published version, ignoring betas and previews. The number shown on the site is a reference and may be a few days behind.</p></details>\n    <details><summary>Which method should I choose?</summary><p>“Automatic” suits almost everyone: winget first, Chocolatey if needed. “Chocolatey” installs Chocolatey if it's missing. “Official websites” simply gives you the publishers' download links.</p></details>\n    <details><summary>Where do the files come from?</summary><p>From the publishers' official servers, through the winget (Microsoft) and Chocolatey repositories, or directly from their website. Instalyo hosts no installer and adds nothing.</p></details>\n    <details><summary>Why does Windows show a warning?</summary><p>A new program not yet recognized by SmartScreen may show “Windows protected your PC”. Click “More info”, then “Run anyway”.</p></details>", "reqT": "Missing an app?", "reqP": "Suggest it here. Each request is checked, then added to the catalog if the app is available on winget or Chocolatey.", "w1": "Give the official website: it's used to check it's the right publisher.", "w2": "No pirated software, cracks or modified versions.", "w3": "Your e-mail is required: it is used to confirm the request and let you know when the app is added. It is never shown or shared.", "reqs": "Requests received", "lName": "App name", "lUrl": "Official website", "lCat": "Category", "lWhy": "Why add it? <small>optional</small>", "lMail": "Your e-mail", "send": "Send the request", "marks": "Trademarks belong to their respective owners.", "share": "Share", "clear": "Uncheck all", "go": "Create my installer", "g1": "With the Instalyo installer", "m1": "<b>Automatic (recommended)</b><span>winget first, Chocolatey if an app is missing or fails.</span>", "m2": "<b>Chocolatey</b><span>Everything goes through Chocolatey, installed automatically if missing.</span>", "m3": "<b>winget only</b><span>The package manager built into Windows 10 and 11.</span>", "exe": "Download the .exe installer", "g2": "Or from the command line", "g2c": "Chocolatey (PowerShell as administrator)", "cp1": "Copy", "cp2": "Copy", "g3": "Or from the official websites", "close": "Close", "tag": "install your Windows apps in one go", "qph": "Search: VLC, Discord, Python…", "nph": "E.g. Affinity Photo", "wph": "What it does, who uses it…", "mph": "you@example.com", "shareT": "Copy a link that checks these apps"};
if (EN_) {
  document.documentElement.lang = "en";
  const X = window.INSTALYO_EN || {};
  (DATA.apps||[]).forEach(a=>{ const k=a.key||a.w||a.ch; if (X.apps && X.apps[k]) a.d = X.apps[k]; });
  (DATA.categories||[]).forEach(c=>{ if (X.categories && X.categories[c.id]) c.name = X.categories[c.id]; });
  (DATA.packs||[]).forEach(p=>{ const t = X.packs && X.packs[p.id]; if (t) { if (t.name) p.name = t.name; if (t.desc) p.desc = t.desc; } });
  if (DATA.theme) { delete DATA.theme.heroTitle; delete DATA.theme.heroText; }
  document.querySelectorAll("[data-i18n]").forEach(el=>{ const v=UI_EN[el.dataset.i18n]; if (v!=null) el.innerHTML = v; });
  document.querySelectorAll("[data-i18n-ph]").forEach(el=>{ const v=UI_EN[el.dataset.i18nPh]; if (v!=null) el.placeholder = v; });
  document.querySelectorAll("[data-i18n-title]").forEach(el=>{ const v=UI_EN[el.dataset.i18nTitle]; if (v!=null) el.title = v; });
  document.title = "Instalyo – install all your Windows apps at once";
  { const h = document.getElementById("getT"); if (h && h.firstChild) h.firstChild.textContent = "Install "; }
  [["allLink","en/apps/"],["legalLink","en/legal/"],["privLink","en/privacy/"],["termsLink","en/terms/"]].forEach(([id,h])=>{ const e=document.getElementById(id); if (e) e.setAttribute("href", h); });
  const md = document.querySelector('meta[name=description]'); if (md) md.content = "Install all your Windows apps at once: check them, download one installer, and Instalyo installs the latest stable version of each via winget, Chocolatey or the official website.";
}
{ const b = document.getElementById("langBtn"); if (b) { const o = EN_ ? "fr" : "en"; b.textContent = o.toUpperCase(); b.href = "?lang="+o; b.hreflang = o; b.lang = o; } }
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
$("rCat").innerHTML = CATS.map(([k,v])=>`<option value="${k}">${esc(v)}</option>`).join("") + `<option value="autre">${L("Autre","Other")}</option>`;

function renderDemo(){
  const want = ["Firefox","VLC","Discord","7-Zip","Spotify"].filter(n=>APPS.some(x=>x.n===n));
  const names = want.length>=3 ? want : APPS.slice(0,5).map(a=>a.n);
  $("demo").innerHTML = names.map((n,i)=>{
    const a = APPS.find(x=>x.n===n); if(!a) return "";
    const st = i<2 ? ["ok",L("installé (winget)","installed (winget)")] : i===2 ? ["ok",L("déjà à jour","up to date")] : i===3 ? ["",L("en cours…","installing…")] : ["",L("en attente","waiting")];
    return `<li>${av(a)}<span>${esc(n)}</span><em class="${st[0]}">${st[1]}</em></li>`;
  }).join("");
}
function renderPacks(){
  $("packList").innerHTML = PACKS.map((p,i)=>{
    const ids = p.ids.filter(id=>byId.has(id));
    if (!ids.length) return "";
    const on = ids.length && ids.every(id=>sel.has(id));
    return `<button type="button" class="pack${on?" on":""}" data-p="${i}" aria-pressed="${!!on}"><h3>${esc(p.n)}</h3><p>${esc(p.d)} ${ids.length} ${L("logiciels","apps")}.</p><span class="ic">${ids.slice(0,7).map(id=>av(byId.get(id))).join("")}</span></button>`;
  }).join("");
}
function renderChips(){
  const counts = {}; APPS.forEach(a=>counts[a.cat]=(counts[a.cat]||0)+1);
  $("chips").innerHTML = [["all",L("Tout","All"),APPS.length],...CATS.map(([k,v])=>[k,v,counts[k]||0])]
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
  $("qcount").textContent = nq ? `${list.length} ${L("résultat","result")}${list.length>1?"s":""}` : "";
  if (!list.length){
    $("catalog").innerHTML = L(`<div class="empty">Aucun logiciel trouvé pour « ${esc(q)} ». <a href="#demande" id="askAdd">Proposez-le au catalogue</a></div>`, `<div class="empty">No app found for “${esc(q)}”. <a href="#demande" id="askAdd">Suggest it for the catalog</a></div>`);
    return;
  }
  $("catalog").innerHTML = CATS.filter(([k])=>list.some(a=>a.cat===k)).map(([k,v])=>{
    const items = list.filter(a=>a.cat===k);
    return `<div class="cat"><h3>${esc(v)} <small>${items.length}</small></h3><div class="grid">${items.map(appHtml).join("")}</div></div>`;
  }).join("") + (UPDATED ? `<p class="sub" style="margin-top:20px;font-size:14px">${L("Versions vérifiées le","Versions checked on")} ${esc(UPDATED)}.</p>` : "");
}
function renderDock(){
  const n = sel.size;
  $("dock").classList.toggle("show", n>0);
  $("dCount").textContent = n;
  $("dLbl").firstChild.textContent = n>1 ? L("logiciels sélectionnés","apps selected") : L("logiciel sélectionné","app selected");
  $("dNames").textContent = [...sel].map(id=>byId.get(id).n).join(", ");
  $("dGo").textContent = L("Installer","Install");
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
  UPDATED = DATA.updated ? new Date(DATA.updated+"T12:00:00").toLocaleDateString(L("fr-FR","en-US")) : "";
  byId = new Map(APPS.map(a=>[keyOf(a),a]));
  // lien partagé : ?l=id1,id2 coche ces logiciels (prioritaire sur la sélection gardée)
  const shared = (new URLSearchParams(location.search).get("l")||"").split(",").filter(id=>byId.has(id));
  if (shared.length) { shared.forEach(id=>sel.add(id)); history.replaceState(null,"",location.pathname+location.hash); setTimeout(()=>{ toast(L(`${shared.length} logiciel${shared.length>1?"s":""} coché${shared.length>1?"s":""} grâce au lien partagé`, `${shared.length} app${shared.length>1?"s":""} checked from the shared link`));; }, 300); }
  else saved.forEach(id=>byId.has(id)&&sel.add(id));
  loaded = true;
  if (!APPS.length) { $("catalog").innerHTML = `<div class="empty">${L("Le catalogue est vide pour le moment.","The catalog is empty for now.")}</div>`; }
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
  try { if (window.INSTALYO_STATIC?.stats) window.goatcounter?.count?.({path:"partage", title:"Lien de sélection partagé", event:true}); } catch(e){}
  window.instalyoTrack?.("share");
  const url = location.origin + location.pathname + "?l=" + [...sel].map(encodeURIComponent).join(",");
  const n = sel.size;
  if (navigator.share && matchMedia("(pointer:coarse)").matches) {
    try { await navigator.share({title:L("Ma sélection Instalyo","My Instalyo selection"), text:L(`${n} logiciel${n>1?"s":""} à installer d'un coup`, `${n} app${n>1?"s":""} to install at once`), url}); return; } catch(e){ if (e?.name==="AbortError") return; }
  }
  try { await navigator.clipboard.writeText(url); toast(L("Lien copié : envoyez-le, il cochera les mêmes logiciels","Link copied: send it, it will check the same apps")); }
  catch(e){ prompt(L("Copiez ce lien :","Copy this link:"), url); }
});
if (window.INSTALYO_STATIC?.repo && /^https:\/\/github\.com\//.test(window.INSTALYO_STATIC.repo)) $("repoLink").href = window.INSTALYO_STATIC.repo;
else $("repoLink").hidden = true;
// ---------- publicité discrète (AdSense), seulement si elle est réglée ----------
{ const ad = window.INSTALYO_STATIC?.ads;
  if (ad && /^ca-pub-[0-9]{10,20}$/.test(ad.pub) && /^[0-9]{6,15}$/.test(ad.slot)) {
    document.querySelectorAll(".noads").forEach(e=>e.remove());
    ["ad1","ad2"].forEach(id=>{
      const box = $(id); if (!box) return;
      const lbl = document.createElement("small"); lbl.textContent = L("Publicité","Advertisement");
      const ins = document.createElement("ins"); ins.className = "adsbygoogle"; ins.style.display = "block";
      ins.dataset.adClient = ad.pub; ins.dataset.adSlot = ad.slot; ins.dataset.adFormat = "horizontal"; ins.dataset.fullWidthResponsive = "true";
      box.append(lbl, ins); box.hidden = false;
      try { (window.adsbygoogle = window.adsbygoogle || []).push({}); } catch(e){}
    });
  } }

// ---------- panneau « Installer » ----------
const chosen = () => [...sel].map(id=>byId.get(id));
const mode = () => document.querySelector('input[name=mode]:checked').value;
function renderGet(){
  const apps = chosen(), n = apps.length;
  $("getN").textContent = `${n} ${L("logiciel","app")}${n>1?"s":""}`;
  const noCh = apps.filter(a=>!a.ch).map(a=>a.n), noW = apps.filter(a=>!a.w).map(a=>a.n);
  const m = mode();
  const miss = m==="choco" ? noCh : m==="winget" ? noW : apps.filter(a=>!a.ch&&!a.w).map(a=>a.n);
  $("modeWarn").textContent = miss.length ? L(`Pas disponible avec cette méthode : ${miss.join(", ")}. Leur page officielle s'ouvrira à la place.`, `Not available with this method: ${miss.join(", ")}. Their official page will open instead.`) : "";
  const ch = apps.filter(a=>a.ch).map(a=>a.ch);
  $("cmdChoco").textContent = ch.length ? `choco upgrade ${ch.join(" ")} -y` : L("Aucun de ces logiciels n'est sur Chocolatey.","None of these apps are on Chocolatey.");
  const wg = apps.filter(a=>a.w);
  $("cmdWinget").textContent = wg.length
    ? wg.map(a=>`winget install --id ${a.w} -e${a.ms?" --source msstore":""} --accept-package-agreements --accept-source-agreements`).join("\n")
    : L("Aucun de ces logiciels n'est sur winget.","None of these apps are on winget.");
  $("links").innerHTML = apps.map(a=>{
    const u = safeUrl(a.u);
    return u ? `<a href="${esc(u)}" target="_blank" rel="noopener">${av(a)}<span>${esc(a.n)} ${a.v?`<small>v${esc(a.v)}</small>`:""}</span><em>${L("Site officiel","Official site")} ↗</em></a>` : "";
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
  try { await navigator.clipboard.writeText($(b.dataset.copy).textContent); b.textContent = L("Copié","Copied"); }
  catch(err){ const r=document.createRange(); r.selectNodeContents($(b.dataset.copy)); const s=getSelection(); s.removeAllRanges(); s.addRange(r); b.textContent = L("Sélectionné","Selected"); }
  setTimeout(()=>b.textContent=L("Copier","Copy"), 1600);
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
  const btn = $("getExe"); btn.disabled = true; const label = btn.textContent; btn.textContent = L("Création…","Creating…");
  try {
    const s = await getStub();
    const list = chosen();
    const icons = await Promise.all(list.map(iconPNG));
    const apps = list.map((a,i)=>{ const o={n:a.n}; if(a.w)o.w=a.w; if(a.ms)o.ms=1; if(a.ch)o.ch=a.ch; if(safeUrl(a.u))o.u=a.u; if(icons[i])o.i=icons[i]; return o; });
    const payload = new TextEncoder().encode(MARK + JSON.stringify(EN_ ? {v:3, mode: mode(), lang:"en", apps} : {v:3, mode: mode(), apps}));
    const exe = new Uint8Array(s.length + payload.length); exe.set(s,0); exe.set(payload,s.length);
    const base = fileBase(), n = apps.length;
    // statistiques anonymes (GoatCounter, sans cookie) : un installateur créé, et quels logiciels
    window.instalyoTrack?.("installateur", {nb_logiciels: list.length, logiciels: list.map(a=>a.n).join(", ").slice(0,100)});
    if (window.INSTALYO_STATIC?.stats && window.goatcounter?.count) {
      try { window.goatcounter.count({path:"installateur", title:"Installateur créé", event:true});
        list.forEach(a=>window.goatcounter.count({path:"logiciel/"+keyOf(a), title:a.n, event:true})); } catch(e){}
    }
    const steps = EN_ ? ["Run the file and accept the administrator rights prompt.","Let the window run until it says it is done.","Each app is installed or updated to its latest stable version.","Keep this file: run it again later to update all these apps at once."] : ["Lancez le fichier et acceptez la demande de droits administrateur.","Laissez la fenêtre tourner jusqu'à « Terminé ».","Chaque logiciel est installé ou mis à jour vers sa dernière version stable.","Gardez ce fichier : relancez-le plus tard pour mettre à jour tous ces logiciels d'un coup."];
    if (inClaude) {
      // Dans Claude, un .exe ne peut pas être téléchargé directement : il est livré dans un .zip.
      if (!downloads) throw new Error(L("Le téléchargement n'est pas disponible dans cette vue.","Downloading isn't available in this view."));
      await downloads.save({filename: base + ".zip", data: zipOne(base + ".exe", exe)});
      closeGet();
      showDlg(L("Votre installateur est prêt","Your installer is ready"), L(`${n} logiciel${n>1?"s":""} dans ${base}.zip.`,`${n} app${n>1?"s":""} in ${base}.zip.`), [L("Ouvrez le .zip et extrayez le .exe.","Open the .zip and extract the .exe."), ...steps]);
    } else {
      const url = URL.createObjectURL(new Blob([exe],{type:"application/octet-stream"}));
      const a = document.createElement("a"); a.href = url; a.download = base + ".exe"; document.body.appendChild(a); a.click(); a.remove();
      setTimeout(()=>URL.revokeObjectURL(url), 30000);
      if (!window.INSTALYO_STATIC) fetch("api/stats/installer",{method:"POST"}).catch(()=>{});
      closeGet();
      showDlg(L("Votre installateur est prêt","Your installer is ready"), L(`${n} logiciel${n>1?"s":""} dans ${base}.exe.`,`${n} app${n>1?"s":""} in ${base}.exe.`), steps);
    }
  } catch (err) {
    if (err?.code !== "declined") showDlg(L("Impossible de créer l'installateur","Couldn't create the installer"), (err?.message || String(err)), [L("Réessayez dans un instant.","Try again in a moment.")]);
  } finally { btn.disabled = false; btn.textContent = label; }
});

// ---------- demandes d'ajout ----------
function checkDup(){
  const v = norm($("rName").value.trim());
  const hit = v.length>1 && APPS.find(a=>norm(a.n)===v || norm(a.n).replace(/\s/g,"")===v.replace(/\s/g,""));
  $("dupNote").className = "note err" + (hit ? " show" : "");
  $("dupNote").textContent = hit ? L(`${hit.n} est déjà dans le catalogue (${catName[hit.cat]||""}).`, `${hit.n} is already in the catalog (${catName[hit.cat]||""}).`) : "";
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
    if (!/^https:\/\//.test(form)) throw new Error(L("Les demandes d'ajout ne sont pas encore ouvertes. Revenez bientôt !","Suggestions aren't open yet. Come back soon!"));
    if ($("rSite").value || Date.now()-formStart < 2500) return; // robot : on fait semblant
    const res = await fetch(form, {method:"POST", headers:{"Content-Type":"application/json","Accept":"application/json"},
      body: JSON.stringify({_subject:"Instalyo : demande d'ajout de "+r.name, logiciel:r.name, site:r.url, categorie:catName[r.cat]||r.cat, message:r.why, email:r.email, _replyto:r.email})});
    if (!res.ok) throw new Error(res.status===429 ? L("Trop de demandes en ce moment, réessayez dans une minute.","Too many requests right now, try again in a minute.") : L("L'envoi a échoué (","Sending failed (")+res.status+L("), réessayez plus tard.","), try again later."));
    return;
  }
  if (!inClaude) {
    const body = {name:r.name, url:r.url, cat:r.cat, why:r.why, email:r.email, website:$("rSite").value, t:Date.now()-formStart};
    const res = await fetch("api/requests", {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify(body)});
    if (!res.ok) { let m = ""; try { m = (await res.json()).error; } catch(e){} throw new Error(m ? m.charAt(0).toUpperCase()+m.slice(1)+"." : L("Le serveur a refusé la demande (","The server refused the request (")+res.status+")."); }
    return;
  }
  throw new Error(L("L'envoi n'est pas disponible dans cette vue.","Sending isn't available in this view."));
}
$("reqForm").addEventListener("submit", async e=>{
  e.preventDefault();
  const name = $("rName").value.trim(), url = $("rUrl").value.trim();
  if (!name) return note("err",L("Indiquez le nom du logiciel.","Enter the app name."));
  if (checkDup()) return note("err",L("Ce logiciel est déjà disponible : cherchez-le dans le catalogue.","This app is already available: look for it in the catalog."));
  if (!/^https?:\/\/[^\s.]+\.[^\s]+$/i.test(url)) return note("err",L("Indiquez l'adresse du site officiel, commençant par https://","Enter the official website address, starting with https://"));
  const mail = $("rMail").value.trim();
  if (!mail) return note("err",L("Indiquez votre adresse e-mail : elle est obligatoire.","Enter your e-mail address: it is required."));
  if (!/^[^\s@<>"]+@[^\s@<>"]+\.[^\s@<>"]+$/.test(mail) || mail.length>120) return note("err",L("Cette adresse e-mail ne semble pas valide.","This e-mail address doesn't look valid."));
  $("rSend").disabled = true;
  try {
    await sendRequest({name, url, cat: $("rCat").value, why: $("rWhy").value.trim(), email: mail, status: "nouvelle", at: Date.now()});
    $("reqForm").reset(); checkDup();
    note("ok", L(`Merci ! La demande pour « ${name} » a bien été envoyée.`, `Thanks! Your suggestion for “${name}” has been sent.`));
  } catch(err){ note("err", err?.message || L("Envoi impossible, réessayez.","Couldn't send, please try again.")); }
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

