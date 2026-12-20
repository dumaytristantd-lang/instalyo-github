// Instalyo Admin — interface. Toutes les valeurs venant du serveur sont échappées avant affichage.
{
const KEY = document.querySelector('meta[name=local-key]').content;
// Mode direct : interface servie par le serveur lui-même sur ce PC (test local, aucun jeton).
const DIRECT = KEY === "direct";
const $ = id => document.getElementById(id);
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const reHex = /^#[0-9a-fA-F]{6}$/, reIcon = /^\/icons\/[a-f0-9]{32}\.(png|jpg|webp)$/;
const okUrl = u => /^https?:\/\/[^\s"'<>]+$/i.test(u || "");
const FONTS = ["Space Grotesk","Inter","Poppins","Montserrat","Roboto","Outfit","Manrope"];

let S = null;            // état complet renvoyé par le serveur
let view = "dash";
let checkTimer = null;

// ---------- appels ----------
async function call(method, path, body, raw) {
  if (DIRECT) {
    if (path === "/local/config") return { server: location.origin, hasToken: true, cfgPath: "mode local (ce PC)", direct: true };
    path = path.replace(/^\/proxy/, "");
  }
  const opt = { method, headers: { "X-Local-Key": KEY } };
  if (body !== undefined) {
    if (raw) { opt.body = body; opt.headers["Content-Type"] = body.type || "application/octet-stream"; }
    else { opt.body = JSON.stringify(body); opt.headers["Content-Type"] = "application/json"; }
  }
  const r = await fetch(path, opt);
  let data = null;
  try { data = await r.json(); } catch (e) {}
  if (!r.ok) throw new Error((data && data.error) || ("Erreur " + r.status));
  return data;
}
const api = (m, p, b, raw) => call(m, "/proxy/api/admin/" + p, b, raw);

function toast(msg, err) {
  const t = $("toast"); t.textContent = msg; t.className = "toast show" + (err ? " err" : "");
  clearTimeout(t._h); t._h = setTimeout(() => t.className = "toast", err ? 6000 : 2800);
}
async function guarded(fn, okMsg) {
  try { const r = await fn(); if (okMsg) toast(okMsg); return r; }
  catch (e) { toast(e.message, true); throw e; }
}

// ---------- démarrage / connexion ----------
async function boot() {
  const cfg = await call("GET", "/local/config");
  if (!cfg.server || !cfg.hasToken) return showLogin(cfg.server);
  try { await refresh(); showApp(); }
  catch (e) { showLogin(cfg.server, e.message); }
}
function showLogin(srv, msg) {
  $("app").hidden = true; $("login").hidden = false;
  $("lgSrv").value = srv || ""; $("lgMsg").textContent = msg || "";
}
$("lgGo").addEventListener("click", async () => {
  $("lgMsg").textContent = "Connexion…";
  try {
    await call("PUT", "/local/config", { server: $("lgSrv").value, token: $("lgTok").value });
    $("lgTok").value = "";
    await refresh(); showApp();
  } catch (e) { $("lgMsg").textContent = e.message; }
});
async function refresh() {
  S = await api("GET", "state");
  // listes toujours présentes, même sur un serveur tout neuf
  S.requests = S.requests || [];
  S.site = S.site || {};
  for (const k of ["apps", "categories", "packs"]) S.site[k] = S.site[k] || [];
  S.stats = S.stats || {};
  S.check = S.check || { results: [] };
  const cfg = await call("GET", "/local/config");
  $("connSrv").textContent = cfg.server;
  $("connDot").className = "dot ok";
  $("connInfo").textContent = "Serveur v" + S.version;
}
function showApp() { $("login").hidden = true; $("app").hidden = false; renderNav(); render(); }

// ---------- navigation ----------
const VIEWS = [["dash","Tableau de bord"],["apps","Logiciels"],["cats","Catégories"],["packs","Packs"],["look","Apparence"],["reqs","Demandes"],["mail","E-mail"],["settings","Réglages"]];
// Site publié sur GitHub Pages : pas de serveur en ligne, donc ni demandes reçues ici, ni e-mails, ni statistiques.
const GH = () => S && S.github;
const views = () => GH() ? VIEWS.filter(([k]) => k !== "reqs" && k !== "mail") : VIEWS;
function renderNav() {
  const n = (S.requests || []).filter(r => r.status === "nouvelle").length;
  if (!views().some(([k]) => k === view)) view = "dash";
  $("nav").innerHTML = views().map(([k, v]) => `<button type="button" data-v="${k}" aria-current="${view === k}">${esc(v)}${k === "reqs" && n ? `<span class="badge">${n}</span>` : ""}</button>`).join("");
}
$("nav").addEventListener("click", e => {
  const b = e.target.closest("button[data-v]"); if (!b) return;
  view = b.dataset.v; renderNav(); render();
});
function render() {
  // chaque onglet pose ses propres actions sur <main> : on efface celles de l'onglet précédent
  const m = $("main"); m.oninput = m.onclick = m.onchange = null;
  clearInterval(checkTimer);
  ({ dash, apps: appsView, cats, packs, look, reqs, mail, settings })[view]();
}
const head = (title, extra = "") => `<div class="head"><h1>${esc(title)}</h1><span class="sp"></span>${extra}</div>`;
const catName = id => (S.site.categories.find(c => c.id === id) || {}).name || id;
const hue = s => { let h = 0; for (const ch of s) h = (h * 31 + ch.charCodeAt(0)) % 360; return h; };
const av = a => `<span class="av" style="background:${reHex.test(a.color || "") ? a.color : `hsl(${hue(a.key || a.n)} 55% 42%)`}">${reIcon.test(a.icon || "") ? `<img src="${esc(a.icon)}" alt="">` : esc((a.n || "?").replace(/[^A-Za-z0-9]/g, "").slice(0, 2))}</span>`;

// Sauvegarde du site complet (catalogue + catégories + packs + apparence)
async function saveSite(mutate, okMsg) {
  const copy = JSON.parse(JSON.stringify(S.site));
  mutate(copy);
  const res = await guarded(() => api("PUT", "site", copy), okMsg);
  S.site = res; return res;
}

// ---------- tableau de bord ----------
function lastDays(map, n) {
  const out = [];
  for (let i = n - 1; i >= 0; i--) {
    const d = new Date(); d.setDate(d.getDate() - i);
    const k = d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0");
    out.push([d.toLocaleDateString("fr-FR", { weekday: "short" }), (map || {})[k] || 0]);
  }
  return out;
}
const bars = rows => { const m = Math.max(1, ...rows.map(r => r[1])); return `<div class="bars">${rows.map(([l, v]) => `<div><span>${v}</span><i style="height:${Math.round(v / m * 80)}px"></i>${esc(l)}</div>`).join("")}</div>`; };

function dash() {
  const v7 = lastDays(S.stats.views, 7), i7 = lastDays(S.stats.installers, 7);
  const sum = r => r.reduce((a, b) => a + b[1], 0);
  const newReq = S.requests.filter(r => r.status === "nouvelle").length;
  const up = Math.round((Date.now() - new Date(S.started)) / 3600000);
  const noLogo = S.site.apps.filter(a => !a.icon).length;
  $("main").innerHTML = head("Tableau de bord", `<button class="btn ghost" id="reload" type="button">Actualiser</button>`) + (GH() ? `
  <div class="grid g4">
    <div class="card kpi"><b>${S.site.apps.length}</b><span>logiciels au catalogue</span></div>
    <div class="card kpi"><b>${S.site.categories.length}</b><span>catégories</span></div>
    <div class="card kpi"><b>${S.site.packs.length}</b><span>packs</span></div>
    <div class="card kpi"><b>${noLogo}</b><span>logiciel${noLogo > 1 ? "s" : ""} sans logo</span></div>
  </div>
  <div class="card"><h2>État du catalogue</h2><p class="muted" style="margin-top:-6px">Vos modifications sont publiées en ligne après « Commit to main » puis « Push origin » dans GitHub Desktop.</p><ul class="st" id="self"><li class="muted">Analyse…</li></ul></div>` : `
  <div class="grid g4">
    <div class="card kpi"><b>${S.site.apps.length}</b><span>logiciels au catalogue</span></div>
    <div class="card kpi"><b>${sum(v7)}</b><span>visites sur 7 jours</span></div>
    <div class="card kpi"><b>${sum(i7)}</b><span>installateurs créés sur 7 jours</span></div>
    <div class="card kpi"><b>${newReq}</b><span>demande${newReq > 1 ? "s" : ""} à traiter</span></div>
  </div>
  <div class="grid g2">
    <div class="card"><h2>Visites</h2>${bars(v7)}</div>
    <div class="card"><h2>Installateurs créés</h2>${bars(i7)}</div>
  </div>
  <div class="card"><h2>État du serveur et sécurité</h2><p class="muted" style="margin-top:-6px">Serveur v${esc(S.version)}, démarré il y a ${up} h.</p><ul class="st" id="self"><li class="muted">Analyse…</li></ul></div>`) + `
  <div class="card"><h2>Vérifier le catalogue</h2>
    <p class="muted" style="margin-top:-6px">Contrôle chaque logiciel dans winget et Chocolatey, teste le lien officiel et récupère la dernière version stable.</p>
    <div class="row"><label class="chk"><input type="checkbox" id="ckUp" checked> Mettre à jour les numéros de version</label><button class="btn mint" id="ckGo" type="button">Lancer la vérification</button></div>
    <div id="ckOut" style="margin-top:14px"></div>
  </div>`;
  $("reload").onclick = async () => { await guarded(refresh, "Actualisé"); render(); renderNav(); };
  $("ckGo").onclick = async () => { await guarded(() => api("POST", "check", { update: $("ckUp").checked })); pollCheck(); };
  const GH_ITEMS = ["Dossier de données", "Installateur .exe", "Catalogue", "Logos", "Vérification du catalogue"];
  api("GET", "selftest").then(list => {
    if (GH()) list = list.filter(i => GH_ITEMS.includes(i.name));
    $("self").innerHTML = list.map(i => `<li><b>${esc(i.name)}</b><span class="pill ${i.level}">${{ ok: "OK", warn: "À voir", bad: "Problème" }[i.level] || ""}</span><span class="muted">${esc(i.detail)}</span></li>`).join("");
  }).catch(e => $("self").innerHTML = `<li>${esc(e.message)}</li>`);
  renderCheck(S.check); if (S.check.running) pollCheck();
}
function renderCheck(r) {
  const out = $("ckOut"); if (!out) return;
  if (r.running) { out.innerHTML = `<p>Vérification en cours : ${r.done} / ${r.total}</p><div class="prog"><i style="width:${r.total ? r.done / r.total * 100 : 0}%"></i></div>`; return; }
  if (!r.results || !r.results.length) { out.innerHTML = `<p class="muted">Aucune vérification pour l'instant.</p>`; return; }
  const bad = x => x === "absent" || /^erreur|injoignable/.test(x);
  const cls = x => bad(x) ? "bad" : x === "ok" || x === "Store" ? "ok" : x === "-" ? "" : "warn";
  const rows = [...r.results].sort((a, b) => (bad(b.winget) || bad(b.choco) || bad(b.site)) - (bad(a.winget) || bad(a.choco) || bad(a.site)));
  out.innerHTML = `<p><b>${r.problems}</b> problème(s), <b>${r.updated}</b> version(s) mise(s) à jour. Terminé le ${esc(new Date(r.finished).toLocaleString("fr-FR"))}.</p>
  <div class="scroll" style="max-height:420px"><table><thead><tr><th>Logiciel</th><th>winget</th><th>Chocolatey</th><th>Site officiel</th><th>Version</th></tr></thead><tbody>${rows.map(x => `<tr><td>${esc(x.name)}</td><td><span class="pill ${cls(x.winget)}">${esc(x.winget)}</span></td><td><span class="pill ${cls(x.choco)}">${esc(x.choco)}</span></td><td><span class="pill ${cls(x.site)}">${esc(x.site)}</span></td><td>${esc(x.version || "")}${x.oldVersion && x.version && x.oldVersion !== x.version ? ` <span class="muted">(était ${esc(x.oldVersion)})</span>` : ""}</td></tr>`).join("")}</tbody></table></div>`;
}
function pollCheck() {
  clearInterval(checkTimer);
  checkTimer = setInterval(async () => {
    try {
      const r = await api("GET", "check"); S.check = r; renderCheck(r);
      if (!r.running) { clearInterval(checkTimer); if (r.updated) { await refresh(); } toast("Vérification terminée"); }
    } catch (e) { clearInterval(checkTimer); }
  }, 1500);
}

// ---------- logiciels ----------
let appQ = "", appCat = "";
function appsView() {
  const noIcon = S.site.apps.filter(a => !a.icon).length;
  $("main").innerHTML = head("Logiciels", `${noIcon ? `<button class="btn ghost" id="getLogos" type="button"${S.logosBusy ? " disabled" : ""}>${S.logosBusy ? "Recherche des logos…" : `Trouver les logos manquants (${noIcon})`}</button>` : ""}<button class="btn mint" id="addApp" type="button">+ Ajouter un logiciel</button>`) + `
  <div class="card"><div class="row" style="margin-bottom:12px">
    <label class="f" style="flex:1"><input id="aq" placeholder="Rechercher un logiciel" value="${esc(appQ)}"></label>
    <label class="f"><select id="ac"><option value="">Toutes les catégories</option>${S.site.categories.map(c => `<option value="${esc(c.id)}"${c.id === appCat ? " selected" : ""}>${esc(c.name)}</option>`).join("")}</select></label>
  </div><div class="scroll"><table><thead><tr><th></th><th>Nom</th><th>Catégorie</th><th>winget</th><th>Chocolatey</th><th>Version</th><th>Visible</th></tr></thead><tbody id="atb"></tbody></table></div></div>`;
  const draw = () => {
    const q = appQ.toLowerCase();
    const list = S.site.apps.filter(a => (!appCat || a.cat === appCat) && (!q || (a.n + " " + (a.w || "") + " " + (a.ch || "")).toLowerCase().includes(q)));
    $("atb").innerHTML = list.map(a => `<tr class="click" data-k="${esc(a.key)}"><td>${av(a)}</td><td><b>${esc(a.n)}</b><br><span class="muted">${esc(a.d)}</span></td><td>${esc(catName(a.cat))}</td><td>${esc(a.w || "—")}</td><td>${esc(a.ch || "—")}</td><td>${esc(a.v || "")}</td><td>${a.hidden ? '<span class="pill warn">masqué</span>' : '<span class="pill ok">oui</span>'}</td></tr>`).join("") || `<tr><td colspan="7" class="muted">Aucun logiciel.</td></tr>`;
  };
  draw();
  $("aq").oninput = e => { appQ = e.target.value; draw(); };
  $("ac").onchange = e => { appCat = e.target.value; draw(); };
  $("atb").onclick = e => { const tr = e.target.closest("tr[data-k]"); if (tr) editApp(S.site.apps.find(a => a.key === tr.dataset.k)); };
  $("addApp").onclick = () => editApp(null);
  if ($("getLogos")) $("getLogos").onclick = async () => {
    try {
      const r = await guarded(() => api("POST", "logos", {}));
      toast(`Recherche des logos lancée pour ${r.count} logiciel(s) : ils apparaîtront d'ici une minute.`);
      S.logosBusy = true; appsView();
      setTimeout(async () => { await refresh(); if (view === "apps") appsView(); }, 30000);
    } catch (e) {}
  };
}
function closeDrawer() { $("drawer").classList.remove("show"); }
$("drawer").addEventListener("click", e => { if (e.target.id === "drawer") closeDrawer(); });
addEventListener("keydown", e => { if (e.key === "Escape") closeDrawer(); });

function editApp(a, fromReq) {
  const isNew = !a;
  a = a ? { ...a } : { n: fromReq?.name || "", d: "", cat: fromReq?.cat && S.site.categories.some(c => c.id === fromReq.cat) ? fromReq.cat : S.site.categories[0].id, u: fromReq && /^https:/.test(fromReq.url) ? fromReq.url : "" };
  $("panel").innerHTML = `<div class="row"><h2 style="font-size:22px">${isNew ? "Nouveau logiciel" : esc(a.n)}</h2><span style="flex:1"></span><button class="btn ghost sm" id="pClose" type="button">Fermer</button></div>
  ${fromReq ? `<p class="muted" style="margin:0">Depuis la demande de ${esc(fromReq.email)}. À l'enregistrement, la demande passe en « ajoutée » et un e-mail prévient le demandeur.</p>` : ""}
  <label class="f">Nom<input id="eN" maxlength="60" value="${esc(a.n)}"></label>
  <label class="f">Description courte<input id="eD" maxlength="90" value="${esc(a.d)}"></label>
  <label class="f">Catégorie<select id="eC">${S.site.categories.map(c => `<option value="${esc(c.id)}"${c.id === a.cat ? " selected" : ""}>${esc(c.name)}</option>`).join("")}</select></label>
  <label class="f">Identifiant winget <small>ex. Mozilla.Firefox — trouvable avec « winget search nom »</small><input id="eW" maxlength="128" value="${esc(a.w || "")}"></label>
  <label class="chk"><input type="checkbox" id="eMS"${a.ms ? " checked" : ""}> C'est un identifiant du Microsoft Store</label>
  <label class="f">Identifiant Chocolatey <small>ex. firefox — sur community.chocolatey.org</small><input id="eCh" maxlength="100" value="${esc(a.ch || "")}"></label>
  <label class="f">Page de téléchargement officielle<input id="eU" maxlength="300" placeholder="https://…" value="${esc(a.u || "")}"></label>
  <label class="f">Version affichée <small>remplie automatiquement par la vérification</small><input id="eV" maxlength="40" value="${esc(a.v || "")}"></label>
  <div class="row"><div id="eAv">${av(a)}</div>
    <label class="btn ghost sm" style="cursor:pointer">Choisir une icône<input type="file" id="eIcon" accept="image/png,image/jpeg,image/webp" hidden></label>
    <button class="btn ghost sm" id="eAuto" type="button">Logo automatique</button>
    <button class="btn ghost sm" id="eIconDel" type="button">Retirer l'icône</button>
    <label class="chk">Couleur <input type="color" id="eCol" value="${reHex.test(a.color || "") ? a.color : "#2d6cdf"}"></label>
    <label class="chk"><input type="checkbox" id="eColOn"${a.color ? " checked" : ""}> utiliser</label>
  </div>
  <p class="muted" style="margin:0;font-size:13px">Icône : PNG, JPEG ou WebP, carrée, 512 Ko maximum. Sans icône, le serveur récupère tout seul le logo du site officiel.</p>
  <label class="chk"><input type="checkbox" id="eH"${a.hidden ? " checked" : ""}> Masquer sur le site</label>
  <div class="row"><button class="btn mint" id="eSave" type="button">Enregistrer</button>${isNew ? "" : `<button class="btn danger" id="eDel" type="button">Supprimer</button>`}</div>`;
  $("drawer").classList.add("show");
  let icon = a.icon || "";
  const preview = () => { $("eAv").innerHTML = av({ ...a, n: $("eN").value || "?", icon, color: $("eColOn").checked ? $("eCol").value : "" }); };
  $("eCol").oninput = preview; $("eColOn").onchange = preview;
  $("pClose").onclick = closeDrawer;
  $("eIcon").onchange = async e => {
    const f = e.target.files[0]; if (!f) return;
    if (f.size > 512 * 1024) return toast("Image trop lourde (512 Ko max)", true);
    const r = await guarded(() => api("POST", "icons", f, true), "Icône envoyée");
    icon = r.icon; preview();
  };
  $("eIconDel").onclick = () => { icon = ""; preview(); };
  $("eAuto").onclick = async () => {
    const u = $("eU").value.trim();
    if (!/^https:\/\//.test(u)) return toast("Renseignez d'abord la page officielle (https://…)", true);
    const b = $("eAuto"); b.disabled = true; b.textContent = "Recherche…";
    try { const r = await guarded(() => api("POST", "logos", { url: u }), "Logo trouvé"); icon = r.icon; preview(); }
    catch (e) {} finally { b.disabled = false; b.textContent = "Logo automatique"; }
  };
  $("eSave").onclick = async () => {
    const n = {
      key: isNew ? "" : a.key, n: $("eN").value.trim(), d: $("eD").value.trim(), cat: $("eC").value,
      w: $("eW").value.trim(), ms: $("eMS").checked ? 1 : 0, ch: $("eCh").value.trim(), u: $("eU").value.trim(),
      v: $("eV").value.trim(), icon, color: $("eColOn").checked ? $("eCol").value : "", hidden: $("eH").checked
    };
    if (!n.n) return toast("Indiquez un nom", true);
    if (!n.w && !n.ch) return toast("Il faut au moins un identifiant winget ou Chocolatey", true);
    if (n.u && !/^https:\/\//.test(n.u)) return toast("Le lien officiel doit commencer par https://", true);
    if (isNew) n.key = n.w || n.ch;
    if (isNew && S.site.apps.some(x => x.key === n.key)) return toast("Ce logiciel existe déjà (même identifiant)", true);
    try {
      await saveSite(st => { if (isNew) st.apps.push(n); else st.apps[st.apps.findIndex(x => x.key === a.key)] = n; }, isNew ? "Logiciel ajouté" : "Modifications enregistrées");
      if (fromReq) { await guarded(() => api("PUT", "requests/" + encodeURIComponent(fromReq.id), { status: "ajoutée", notify: true })); await refresh(); renderNav(); }
      closeDrawer(); render();
    } catch (e) {}
  };
  if (!isNew) $("eDel").onclick = async () => {
    if (!confirm(`Supprimer ${a.n} du catalogue ?`)) return;
    try { await saveSite(st => { st.apps = st.apps.filter(x => x.key !== a.key); st.packs.forEach(p => p.apps = p.apps.filter(k => k !== a.key)); }, "Logiciel supprimé"); closeDrawer(); render(); } catch (e) {}
  };
}

// ---------- catégories ----------
const slug = s => s.toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "").slice(0, 32) || "cat";
function cats() {
  let list = S.site.categories.map(c => ({ ...c }));
  const count = id => S.site.apps.filter(a => a.cat === id).length;
  const draw = () => {
    $("main").innerHTML = head("Catégories", `<button class="btn mint" id="cSave" type="button">Enregistrer</button>`) + `<div class="card">
    <table><thead><tr><th>Ordre</th><th>Nom affiché</th><th>Logiciels</th><th></th></tr></thead><tbody>${list.map((c, i) => `<tr>
      <td><button class="btn ghost sm" data-up="${i}" type="button" aria-label="Monter">↑</button> <button class="btn ghost sm" data-down="${i}" type="button" aria-label="Descendre">↓</button></td>
      <td><label class="f"><input data-name="${i}" maxlength="40" value="${esc(c.name)}"></label></td>
      <td>${count(c.id)}</td>
      <td><button class="btn danger sm" data-del="${i}" type="button"${count(c.id) ? " disabled title='Déplacez d’abord ses logiciels'" : ""}>Supprimer</button></td></tr>`).join("")}</tbody></table>
    <div class="row" style="margin-top:14px"><label class="f" style="flex:1"><input id="cNew" maxlength="40" placeholder="Nouvelle catégorie"></label><button class="btn ghost" id="cAdd" type="button">Ajouter</button></div></div>`;
    $("main").oninput = e => { const i = e.target.dataset.name; if (i !== undefined) list[i].name = e.target.value; };
    $("main").onclick = e => {
      const t = e.target, up = t.dataset.up, down = t.dataset.down, del = t.dataset.del;
      if (up > 0) { [list[up - 1], list[up]] = [list[up], list[up - 1]]; draw(); }
      if (down !== undefined && +down < list.length - 1) { [list[+down + 1], list[down]] = [list[down], list[+down + 1]]; draw(); }
      if (del !== undefined && !t.disabled) { list.splice(del, 1); draw(); }
    };
    $("cAdd").onclick = () => {
      const n = $("cNew").value.trim(); if (!n) return;
      let id = slug(n), k = 2; while (list.some(c => c.id === id)) id = slug(n).slice(0, 29) + "-" + k++;
      list.push({ id, name: n }); draw();
    };
    $("cSave").onclick = async () => { try { await saveSite(st => st.categories = list, "Catégories enregistrées"); } catch (e) {} };
  };
  draw();
}

// ---------- packs ----------
function packs() {
  $("main").innerHTML = head("Packs", `<button class="btn mint" id="pAdd" type="button">+ Nouveau pack</button>`) + `<div class="grid g3">${S.site.packs.map((p, i) => `
    <div class="card"><h2>${esc(p.name)}</h2><p class="muted" style="margin:-6px 0 10px">${esc(p.desc)}</p>
    <div class="row" style="gap:4px;margin-bottom:12px">${p.apps.map(k => S.site.apps.find(a => a.key === k)).filter(Boolean).map(av).join("")}</div>
    <button class="btn ghost sm" data-edit="${i}" type="button">Modifier</button></div>`).join("") || `<p class="muted">Aucun pack.</p>`}</div>`;
  $("main").onclick = e => { const i = e.target.dataset.edit; if (i !== undefined) editPack(S.site.packs[i]); };
  $("pAdd").onclick = () => editPack(null);
}
function editPack(p) {
  const isNew = !p;
  p = p ? { ...p, apps: [...p.apps] } : { id: "", name: "", desc: "", apps: [] };
  const chosen = new Set(p.apps);
  $("panel").innerHTML = `<div class="row"><h2 style="font-size:22px">${isNew ? "Nouveau pack" : esc(p.name)}</h2><span style="flex:1"></span><button class="btn ghost sm" id="pClose" type="button">Fermer</button></div>
  <label class="f">Nom<input id="kN" maxlength="40" value="${esc(p.name)}"></label>
  <label class="f">Description<input id="kD" maxlength="120" value="${esc(p.desc)}"></label>
  <label class="f">Logiciels du pack <small id="kCount"></small><input id="kQ" placeholder="Filtrer"></label>
  <div class="picks" id="kList"></div>
  <div class="row"><button class="btn mint" id="kSave" type="button">Enregistrer</button>${isNew ? "" : `<button class="btn danger" id="kDel" type="button">Supprimer le pack</button>`}</div>`;
  $("drawer").classList.add("show");
  const draw = () => {
    const q = $("kQ").value.toLowerCase();
    $("kList").innerHTML = S.site.apps.filter(a => !q || a.n.toLowerCase().includes(q)).map(a => `<label><input type="checkbox" data-k="${esc(a.key)}"${chosen.has(a.key) ? " checked" : ""}> ${esc(a.n)} <span class="muted">· ${esc(catName(a.cat))}</span></label>`).join("");
    $("kCount").textContent = chosen.size + " sélectionné(s)";
  };
  draw();
  $("kQ").oninput = draw;
  $("kList").onchange = e => { const k = e.target.dataset.k; e.target.checked ? chosen.add(k) : chosen.delete(k); $("kCount").textContent = chosen.size + " sélectionné(s)"; };
  $("pClose").onclick = closeDrawer;
  $("kSave").onclick = async () => {
    const name = $("kN").value.trim(); if (!name) return toast("Indiquez un nom", true);
    if (!chosen.size) return toast("Choisissez au moins un logiciel", true);
    const np = { id: p.id, name, desc: $("kD").value.trim(), apps: S.site.apps.map(a => a.key).filter(k => chosen.has(k)) };
    if (isNew) { let id = slug(name), k = 2; while (S.site.packs.some(x => x.id === id)) id = slug(name).slice(0, 29) + "-" + k++; np.id = id; }
    try { await saveSite(st => { if (isNew) st.packs.push(np); else st.packs[st.packs.findIndex(x => x.id === p.id)] = np; }, "Pack enregistré"); closeDrawer(); render(); } catch (e) {}
  };
  if (!isNew) $("kDel").onclick = async () => {
    if (!confirm(`Supprimer le pack ${p.name} ?`)) return;
    try { await saveSite(st => st.packs = st.packs.filter(x => x.id !== p.id), "Pack supprimé"); closeDrawer(); render(); } catch (e) {}
  };
}

// ---------- apparence ----------
function look() {
  const t = { ...S.site.theme };
  $("main").innerHTML = head("Apparence", `<button class="btn mint" id="tSave" type="button">Enregistrer</button>`) + `<div class="grid g2">
  <div class="card grid">
    <label class="f">Nom du site<input id="tName" maxlength="40" value="${esc(t.siteName)}"></label>
    <label class="f">Grand titre <small>un retour à la ligne = une nouvelle ligne</small><textarea id="tTitle" maxlength="120">${esc(t.heroTitle)}</textarea></label>
    <label class="f">Texte d'accueil<textarea id="tText" maxlength="400">${esc(t.heroText)}</textarea></label>
    <div class="grid g3">
      <label class="f">Couleur principale<input type="color" id="tAccent" value="${esc(t.accent)}"></label>
      <label class="f">Couleur sombre<input type="color" id="tDark" value="${esc(t.dark)}"></label>
      <label class="f">Couleur d'accent<input type="color" id="tHl" value="${esc(t.highlight)}"></label>
    </div>
    <label class="f"><span>Arrondi des cadres : <span id="tRv">${t.radius}</span> px</span><input type="range" id="tR" min="0" max="28" value="${t.radius}"></label>
    <label class="f"><span>Épaisseur des cadres : <span id="tBv">${t.border}</span> px</span><input type="range" id="tB" min="0" max="4" value="${t.border}"></label>
    <label class="f">Police des titres<select id="tFont">${FONTS.map(f => `<option${f === t.font ? " selected" : ""}>${esc(f)}</option>`).join("")}</select></label>
    <button class="btn ghost" id="tReset" type="button">Revenir aux couleurs d'origine</button>
  </div>
  <div class="card"><h2>Aperçu</h2><div class="prev" id="prev"></div></div></div>`;
  const read = () => ({ siteName: $("tName").value, heroTitle: $("tTitle").value, heroText: $("tText").value, accent: $("tAccent").value, dark: $("tDark").value, highlight: $("tHl").value, radius: +$("tR").value, border: +$("tB").value, font: $("tFont").value });
  const prev = () => {
    const x = read(); $("tRv").textContent = x.radius; $("tBv").textContent = x.border;
    const card = n => `<span class="c" style="border:${x.border}px solid #ddd;border-radius:${x.radius}px">${av({ n, key: n })}<b>${esc(n)}</b></span>`;
    $("prev").innerHTML = `<div class="h" style="background:${x.accent};color:#0b0b0b"><b style="font-family:'${esc(x.font)}',sans-serif">${esc(x.siteName)}</b><h3 style="font-family:'${esc(x.font)}',sans-serif;margin-top:12px">${esc(x.heroTitle).replace(/\n/g, "<br>")}</h3><p style="margin:0">${esc(x.heroText)}</p></div>
      <div class="b">${card("Firefox")}${card("VLC")}${card("Discord")}</div>
      <div class="b" style="background:${x.dark};color:#fff;justify-content:space-between;align-items:center"><span>3 logiciels sélectionnés</span><span style="background:${x.accent};color:#0b0b0b;padding:8px 14px;border-radius:${Math.round(x.radius * .85)}px;font-weight:600">Installer</span></div>
      <div style="height:6px;background:#eee"><i style="display:block;height:100%;width:60%;background:${x.highlight}"></i></div>`;
  };
  prev();
  $("main").oninput = prev; $("main").onchange = prev;
  $("tReset").onclick = () => { $("tAccent").value = "#b8f5d0"; $("tDark").value = "#0b0b0b"; $("tHl").value = "#2bbf6a"; $("tR").value = 14; $("tB").value = 1; $("tFont").value = "Space Grotesk"; prev(); };
  $("tSave").onclick = async () => { try { await saveSite(st => st.theme = read(), "Apparence enregistrée : visible tout de suite sur le site"); } catch (e) {} };
}

// ---------- demandes ----------
let reqFilter = "nouvelle";
function reqs() {
  const list = S.requests.filter(r => reqFilter === "all" || r.status === reqFilter);
  const n = s => S.requests.filter(r => r.status === s).length;
  $("main").innerHTML = head("Demandes d'ajout", `<label class="f"><select id="rf">
    <option value="nouvelle"${reqFilter === "nouvelle" ? " selected" : ""}>À traiter (${n("nouvelle")})</option>
    <option value="ajoutée"${reqFilter === "ajoutée" ? " selected" : ""}>Ajoutées (${n("ajoutée")})</option>
    <option value="refusée"${reqFilter === "refusée" ? " selected" : ""}>Refusées (${n("refusée")})</option>
    <option value="all"${reqFilter === "all" ? " selected" : ""}>Toutes (${S.requests.length})</option></select></label>`) +
  (list.map(r => `<div class="req"><div class="t"><b style="font-size:16px">${esc(r.name)}</b><span class="pill ${r.status === "ajoutée" ? "ok" : r.status === "refusée" ? "bad" : "warn"}">${esc(r.status)}</span><span class="muted">${esc(catName(r.cat))} · ${esc(new Date(r.at).toLocaleString("fr-FR"))}</span></div>
    <p>${okUrl(r.url) ? `<a href="${esc(r.url)}" target="_blank" rel="noopener noreferrer">${esc(r.url)}</a>` : esc(r.url)} · <a href="mailto:${esc(encodeURIComponent(r.email).replace(/%40/g, "@"))}">${esc(r.email)}</a></p>
    ${r.why ? `<p class="muted">${esc(r.why)}</p>` : ""}
    <div class="row">${r.status !== "ajoutée" ? `<button class="btn mint sm" data-add="${esc(r.id)}" type="button">Ajouter au catalogue</button>` : ""}
    ${r.status === "nouvelle" ? `<button class="btn ghost sm" data-no="${esc(r.id)}" type="button">Refuser</button>` : ""}
    ${r.status !== "nouvelle" ? `<button class="btn ghost sm" data-reset="${esc(r.id)}" type="button">Remettre à traiter</button>` : ""}
    <button class="btn danger sm" data-del="${esc(r.id)}" type="button">Supprimer</button></div></div>`).join("") || `<div class="card muted">Aucune demande ici.</div>`);
  $("rf").onchange = e => { reqFilter = e.target.value; reqs(); };
  $("main").onclick = async e => {
    const d = e.target.dataset; const r = S.requests.find(x => x.id === (d.add || d.no || d.del || d.reset)); if (!r) return;
    try {
      if (d.add) return editApp(null, r);
      if (d.no) { const notify = confirm(`Refuser « ${r.name} » ?\n\nOK = refuser et prévenir le demandeur par e-mail\nAnnuler = ne rien faire`); if (!notify) return; await guarded(() => api("PUT", "requests/" + encodeURIComponent(r.id), { status: "refusée", notify: true }), "Demande refusée"); }
      if (d.reset) await guarded(() => api("PUT", "requests/" + encodeURIComponent(r.id), { status: "nouvelle", notify: false }));
      if (d.del) { if (!confirm(`Supprimer définitivement la demande « ${r.name} » ?`)) return; await guarded(() => api("DELETE", "requests/" + encodeURIComponent(r.id)), "Demande supprimée"); }
      await refresh(); renderNav(); reqs();
    } catch (err) {}
  };
}

// ---------- e-mail ----------
const PRESETS = { "Gmail": ["smtp.gmail.com", 587, "starttls"], "Outlook / Microsoft 365": ["smtp.office365.com", 587, "starttls"], "OVHcloud": ["ssl0.ovh.net", 465, "tls"], "Brevo": ["smtp-relay.brevo.com", 587, "starttls"], "Mailjet": ["in-v3.mailjet.com", 587, "starttls"], "Infomaniak": ["mail.infomaniak.com", 465, "tls"] };
function mail() {
  const m = S.smtp;
  $("main").innerHTML = head("Service e-mail", `<button class="btn mint" id="mSave" type="button">Enregistrer</button>`) + `<div class="grid g2">
  <div class="card grid">
    <label class="f">Fournisseur <small>pré-remplit le serveur</small><select id="mPre"><option value="">Choisir…</option>${Object.keys(PRESETS).map(k => `<option>${esc(k)}</option>`).join("")}</select></label>
    <label class="f">Serveur SMTP<input id="mHost" value="${esc(m.host)}" placeholder="smtp.exemple.com"></label>
    <div class="grid g2"><label class="f">Port<input id="mPort" type="number" min="1" max="65535" value="${m.port || 587}"></label>
    <label class="f">Sécurité<select id="mSec"><option value="starttls"${m.security === "starttls" ? " selected" : ""}>STARTTLS (port 587)</option><option value="tls"${m.security === "tls" ? " selected" : ""}>TLS (port 465)</option><option value="none"${m.security === "none" ? " selected" : ""}>Aucune (relais local uniquement)</option></select></label></div>
    <label class="f">Identifiant<input id="mUser" value="${esc(m.user)}" autocomplete="off"></label>
    <label class="f">Mot de passe <small>${m.hasPass ? "enregistré — laissez vide pour le garder" : "aucun enregistré"}</small><input id="mPass" type="password" autocomplete="new-password"></label>
    <label class="f">Adresse d'expédition<input id="mFrom" value="${esc(m.from)}" placeholder="noreply@instalyo.com"></label>
    <label class="f">Votre adresse (notifications)<input id="mAdm" value="${esc(m.adminTo)}" placeholder="vous@instalyo.com"></label>
  </div>
  <div class="grid" style="align-content:start">
    <div class="card grid"><h2>Envois automatiques</h2>
      <label class="chk"><input type="checkbox" id="mN1"${m.notifyAdmin ? " checked" : ""}> Me prévenir à chaque nouvelle demande</label>
      <label class="chk"><input type="checkbox" id="mN2"${m.confirmUser ? " checked" : ""}> Confirmer la réception au demandeur</label>
      <label class="chk"><input type="checkbox" id="mN3"${m.notifyDone ? " checked" : ""}> Prévenir le demandeur quand sa demande est traitée</label>
      <p class="muted" style="margin:0;font-size:13px">Anti-abus : 300 e-mails par jour au maximum, une confirmation par adresse toutes les 10 minutes.</p></div>
    <div class="card grid"><h2>Tester</h2>
      <label class="f">Envoyer un e-mail de test à<input id="mTo" value="${esc(m.adminTo)}"></label>
      <button class="btn ghost" id="mTest" type="button">Envoyer le test</button>
      <p class="muted" id="mRes" style="margin:0">${S.mailLast && S.mailLast.At && !S.mailLast.At.startsWith("0001") ? (S.mailLast.Err ? "Dernier envoi : échec — " + esc(S.mailLast.Err) : "Dernier envoi réussi le " + esc(new Date(S.mailLast.At).toLocaleString("fr-FR"))) : ""}</p>
      <p class="muted" style="margin:0;font-size:13px">Gmail et Outlook demandent un « mot de passe d'application », pas votre mot de passe habituel.</p></div>
  </div></div>`;
  $("mPre").onchange = e => { const p = PRESETS[e.target.value]; if (p) { $("mHost").value = p[0]; $("mPort").value = p[1]; $("mSec").value = p[2]; } };
  const read = () => ({ host: $("mHost").value.trim(), port: +$("mPort").value, security: $("mSec").value, user: $("mUser").value.trim(), pass: $("mPass").value, from: $("mFrom").value.trim(), adminTo: $("mAdm").value.trim(), notifyAdmin: $("mN1").checked, confirmUser: $("mN2").checked, notifyDone: $("mN3").checked });
  const save = async () => { await guarded(() => api("PUT", "smtp", read()), "Réglages e-mail enregistrés"); $("mPass").value = ""; await refresh(); };
  $("mSave").onclick = () => save().then(mail).catch(() => {});
  $("mTest").onclick = async () => {
    $("mRes").textContent = "Envoi…";
    try { await save(); await api("POST", "smtp/test", { to: $("mTo").value.trim() }); $("mRes").textContent = "E-mail de test envoyé : vérifiez la boîte de réception (et les indésirables)."; }
    catch (e) { $("mRes").textContent = "Échec : " + e.message; }
  };
}

// ---------- réglages ----------
async function settings() {
  const st = S.settings, cfg = await call("GET", "/local/config");
  if (GH()) return settingsGithub(st);
  $("main").innerHTML = head("Réglages") + `<div class="grid g2">
  <div class="card grid"><h2>Site</h2>
    <label class="f">Adresse publique du site <small>utilisée dans les e-mails</small><input id="sUrl" value="${esc(st.publicUrl)}" placeholder="https://instalyo.com"></label>
    <label class="chk"><input type="checkbox" id="sAuto"${st.autoUpdate ? " checked" : ""}> Mettre à jour les versions automatiquement chaque jour</label>
    <label class="f">Jeton GitHub <small>${st.hasGithubToken ? "enregistré" : "facultatif"} — évite la limite de 60 vérifications winget par heure</small><input id="sGh" type="password" autocomplete="off" placeholder="${st.hasGithubToken ? "laisser vide pour garder" : "ghp_…"}"></label>
    <button class="btn mint" id="sSave" type="button">Enregistrer</button>
  </div>
  <div class="card grid"><h2>Connexion</h2>
    <p style="margin:0">Serveur : <b>${esc(cfg.server)}</b></p>
    <p class="muted" style="margin:0;font-size:13px">Réglages enregistrés dans ${esc(cfg.cfgPath)} (jeton chiffré).</p>
    ${cfg.direct ? `<p class="muted" style="margin:0">Mode test local : l'administration est ouverte sans jeton, uniquement depuis ce PC. En ligne, utilisez Instalyo-Admin.exe avec votre jeton.</p>` : `<div class="row"><button class="btn ghost" id="sChange" type="button">Changer de serveur ou de jeton</button><button class="btn danger" id="sForget" type="button">Oublier ce serveur</button></div>`}
    <h2 style="margin-top:10px">Jeton perdu ou compromis ?</h2>
    <p class="muted" style="margin:0">Sur le serveur, lancez <code>instalyo-server -new-token</code> puis redémarrez-le : l'ancien jeton cesse aussitôt de fonctionner.</p>
  </div></div>`;
  $("sSave").onclick = async () => {
    const body = { publicUrl: $("sUrl").value.trim(), autoUpdate: $("sAuto").checked };
    if ($("sGh").value) body.githubToken = $("sGh").value.trim();
    try { await guarded(() => api("PUT", "settings", body), "Réglages enregistrés"); await refresh(); settings(); } catch (e) {}
  };
  if (cfg.direct) return;
  $("sChange").onclick = () => showLogin(cfg.server);
  $("sForget").onclick = async () => { if (!confirm("Oublier ce serveur et son jeton sur cet ordinateur ?")) return; await call("PUT", "/local/config", { forget: true }); showLogin(""); };
}

function settingsGithub(st) {
  const g = S.github, fid = (g.formulaire.match(/formspree\.io\/f\/([A-Za-z0-9]+)/) || [])[1];
  $("main").innerHTML = head("Réglages") + `<div class="grid g2">
  <div class="card grid"><h2>Site en ligne (GitHub)</h2>
    <label class="f">Formulaire « Proposer un logiciel » <small>adresse Formspree, ex. https://formspree.io/f/xxxxxxx</small><input id="gForm" value="${esc(g.formulaire)}" placeholder="https://formspree.io/f/…"></label>
    <label class="f">Nom de domaine <small>facultatif, ex. instalyo.com — laissez vide pour l'adresse github.io</small><input id="gDom" value="${esc(g.domaine)}" placeholder="instalyo.com"></label>
    <h2 style="margin-top:10px">Mentions légales</h2>
    <label class="f">Éditeur du site <small>votre nom (obligatoire en France)</small><input id="gEd" maxlength="80" value="${esc(g.editeur || "")}" placeholder="Prénom Nom"></label>
    <label class="f">Adresse de contact <small>affichée dans les mentions légales</small><input id="gCt" type="email" maxlength="120" value="${esc(g.contact || "")}" placeholder="vous@exemple.fr"></label>
    <h2 style="margin-top:10px">Statistiques (GoatCounter)</h2>
    <p class="muted" style="margin:0;font-size:13px">Compteur de visites gratuit, sans cookie ni bandeau. Créez un compte sur goatcounter.com puis indiquez son nom.${g.stats ? ` <a href="https://${esc(g.stats)}.goatcounter.com" target="_blank" rel="noopener">Ouvrir les statistiques ↗</a>` : ""}</p>
    <label class="f">Nom du compte <small>ex. instalyo pour instalyo.goatcounter.com</small><input id="gSt" maxlength="40" value="${esc(g.stats || "")}" placeholder="instalyo"></label>
    <h2 style="margin-top:10px">Statistiques avec cookies (Google Analytics)</h2>
    <p class="muted" style="margin:0;font-size:13px">Statistiques détaillées (pays, appareils, durée des visites…). Un bandeau demande l'accord des visiteurs, comme l'exige la loi. Créez une « propriété » sur analytics.google.com puis copiez son identifiant de mesure.${g.ga ? ` <a href="https://analytics.google.com/" target="_blank" rel="noopener">Ouvrir Google Analytics ↗</a>` : ""}</p>
    <label class="f">Identifiant de mesure <small>ex. G-ABC123DEF4</small><input id="gGa" maxlength="14" value="${esc(g.ga || "")}" placeholder="G-…"></label>
    <h2 style="margin-top:10px">Bouton de don</h2>
    <p class="muted" style="margin:0;font-size:13px">Un lien discret « ☕ Soutenir Instalyo » en bas des pages et après un téléchargement. Créez une page sur ko-fi.com, paypal.me ou liberapay.com, puis collez son adresse. Laissez vide pour ne pas afficher de bouton.</p>
    <label class="f">Lien de don <small>ex. https://ko-fi.com/votrenom</small><input id="gDon" maxlength="200" value="${esc(g.don || "")}" placeholder="https://ko-fi.com/…"></label>
    <h2 style="margin-top:10px">Publicité (Google AdSense)</h2>
    <p class="muted" style="margin:0;font-size:13px">Deux emplacements discrets, marqués « Publicité ». Laissez vide pour un site sans pub. AdSense exige votre propre nom de domaine.</p>
    <label class="f">Identifiant éditeur <small>ex. ca-pub-1234567890123456</small><input id="gPub" value="${esc(g.pub || "")}" placeholder="ca-pub-…"></label>
    <label class="f">Identifiant du bloc d'annonces <small>des chiffres, ex. 1234567890</small><input id="gSlot" value="${esc(g.slot || "")}" placeholder="1234567890"></label>
    <button class="btn mint" id="gSave" type="button">Enregistrer</button>
  </div>
  <div class="card grid"><h2>Demandes des visiteurs</h2>
    <p style="margin:0">Les propositions de logiciels arrivent par e-mail et dans Formspree.</p>
    ${fid ? `<p style="margin:0"><a href="https://formspree.io/forms/${esc(fid)}/submissions" target="_blank" rel="noopener">Ouvrir les demandes reçues ↗</a></p>` : `<p class="muted" style="margin:0">Aucun formulaire configuré : les visiteurs ne peuvent rien envoyer.</p>`}
    <h2 style="margin-top:10px">Vérification du catalogue</h2>
    <label class="f">Jeton GitHub <small>${st.hasGithubToken ? "enregistré" : "facultatif"} — accélère la vérification depuis ce PC</small><input id="sGh" type="password" autocomplete="off" placeholder="${st.hasGithubToken ? "laisser vide pour garder" : "ghp_…"}"></label>
    <button class="btn ghost" id="sSave" type="button">Enregistrer le jeton</button>
    <p class="muted" style="margin:0;font-size:13px">En ligne, GitHub met à jour les versions et les logos chaque nuit tout seul.</p>
  </div></div>`;
  $("gSave").onclick = async () => {
    try { await guarded(() => api("PUT", "github", { formulaire: $("gForm").value.trim(), domaine: $("gDom").value.trim(), pub: $("gPub").value.trim(), slot: $("gSlot").value.trim(), stats: $("gSt").value.trim(), ga: $("gGa").value.trim(), don: $("gDon").value.trim(), editeur: $("gEd").value.trim(), contact: $("gCt").value.trim() }), "Réglages enregistrés — publiez avec GitHub Desktop"); await refresh(); settings(); } catch (e) {}
  };
  $("sSave").onclick = async () => {
    if (!$("sGh").value) return;
    try { await guarded(() => api("PUT", "settings", { publicUrl: st.publicUrl, autoUpdate: st.autoUpdate, githubToken: $("sGh").value.trim() }), "Jeton enregistré"); await refresh(); settings(); } catch (e) {}
  };
}

boot().catch(e => showLogin("", e.message));
}
