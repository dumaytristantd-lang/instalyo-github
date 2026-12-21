// Instalyo — accueil : assistant en 3 questions, fenêtre de partage (lien, lien direct, QR code, favori),
// commandes Mac et Linux, liens vers les guides. S'appuie sur window.InstalyoAPI (app.js).
(function(){
"use strict";
const A = window.InstalyoAPI; if (!A) return;
const { L, LANG, esc, av, toast } = A;
const T = (fr,en,es,de) => L(fr,en,es,de);
const $ = id => document.getElementById(id);

// ---------- adresses des guides dans chaque langue ----------
const GP = {
  fr:{hub:"guides/", pc:"guides/pc-neuf/", reinstall:"guides/reinstaller-windows/", uninstall:"guides/desinstaller-un-logiciel/", news:"nouveautes/", maclinux:"mac-linux/", badge:"badge/"},
  en:{hub:"en/guides/", pc:"en/guides/new-pc/", reinstall:"en/guides/reinstall-windows/", uninstall:"en/guides/uninstall-apps/", news:"en/whats-new/", maclinux:"en/mac-linux/", badge:"en/badge/"},
  es:{hub:"es/guias/", pc:"es/guias/pc-nuevo/", reinstall:"es/guias/reinstalar-windows/", uninstall:"es/guias/desinstalar-programas/", news:"es/novedades/", maclinux:"es/mac-linux/", badge:"es/insignia/"},
  de:{hub:"de/ratgeber/", pc:"de/ratgeber/neuer-pc/", reinstall:"de/ratgeber/windows-neu-installieren/", uninstall:"de/ratgeber/programme-deinstallieren/", news:"de/neuigkeiten/", maclinux:"de/mac-linux/", badge:"de/abzeichen/"}}[LANG];
const PROF = {gamer:{fr:"gamer",en:"gamer",es:"gamer",de:"gamer"}, student:{fr:"etudiant",en:"student",es:"estudiante",de:"student"},
  family:{fr:"famille",en:"family",es:"familia",de:"familie"}, remote:{fr:"teletravail",en:"remote-work",es:"teletrabajo",de:"homeoffice"},
  creator:{fr:"createur",en:"creator",es:"creador",de:"kreative"}, dev:{fr:"developpeur",en:"developer",es:"desarrollador",de:"entwickler"}};

// textes des éléments marqués data-x dans la page
const X = {
  wizBtn:["Pas sûr ? Aidez-moi à choisir (3 questions)","Not sure? Help me choose (3 questions)","¿No lo tienes claro? Ayúdame a elegir (3 preguntas)","Unsicher? Hilf mir bei der Auswahl (3 Fragen)"],
  gT:["Guides pratiques","Practical guides","Guías prácticas","Praktische Ratgeber"],
  gP:["Équiper un PC neuf, réinstaller Windows, désinstaller proprement, suivre les nouveautés.","Set up a new PC, reinstall Windows, uninstall cleanly, follow what's new.","Equipar un PC nuevo, reinstalar Windows, desinstalar a fondo, seguir las novedades.","Neuen PC einrichten, Windows neu installieren, sauber deinstallieren, Neuigkeiten verfolgen."],
  g1:["PC neuf : quoi installer ?","New PC: what to install?","PC nuevo: ¿qué instalar?","Neuer PC: was installieren?"],
  g1s:["Les listes par profil","Lists by profile","Listas por perfil","Listen nach Profil"],
  g2:["Réinstaller Windows sans rien perdre","Reinstall Windows without losing anything","Reinstalar Windows sin perder nada","Windows neu installieren, ohne etwas zu verlieren"],
  g2s:["La liste de contrôle complète","The complete checklist","La lista de control completa","Die komplette Checkliste"],
  g3:["Désinstaller un logiciel proprement","Cleanly uninstall an app","Desinstalar un programa a fondo","Programme sauber deinstallieren"],
  g3s:["Sans laisser de traces","Without leaving traces","Sin dejar rastro","Ohne Rückstände"],
  g4:["Nouveautés","What's new","Novedades","Neuigkeiten"],
  g4s:["Les dernières versions du catalogue","The latest versions in the catalog","Las últimas versiones del catálogo","Die neuesten Versionen im Katalog"],
  g5:["Mac et Linux","Mac and Linux","Mac y Linux","Mac und Linux"],
  g5s:["Commandes Homebrew et Flatpak","Homebrew and Flatpak commands","Comandos Homebrew y Flatpak","Homebrew- und Flatpak-Befehle"],
  g6:["Badge pour les éditeurs","Badge for publishers","Insignia para desarrolladores","Abzeichen für Hersteller"],
  g6s:["« Disponible sur Instalyo »","\"Available on Instalyo\"","«Disponible en Instalyo»","„Erhältlich bei Instalyo“"],
  pGamer:["Gamer","Gamer","Gamer","Gamer"], pStudent:["Étudiant","Student","Estudiante","Studium"], pFamily:["Famille","Family","Familia","Familie"],
  pRemote:["Télétravail","Remote work","Teletrabajo","Homeoffice"], pCreator:["Créateur","Creator","Creador","Kreative"], pDev:["Développeur","Developer","Desarrollador","Entwicklung"],
  guides:["Guides","Guides","Guías","Ratgeber"], newsN:["Nouveautés","What's new","Novedades","Neuigkeiten"],
};
document.querySelectorAll("[data-x]").forEach(el=>{ const v = X[el.dataset.x]; if (v) el.textContent = T(...v); });
document.querySelectorAll("a[data-g]").forEach(a=>{ if (GP[a.dataset.g]) a.setAttribute("href", GP[a.dataset.g]); });
document.querySelectorAll("a[data-gp]").forEach(a=>{ const p = PROF[a.dataset.gp]; if (p) a.setAttribute("href", GP.pc + p[LANG] + "/"); });

// ---------- petite fenêtre réutilisable ----------
function dialog(id){
  let d = $(id);
  if (!d) { d = document.createElement("div"); d.className = "dlg xdlg"; d.id = id; d.setAttribute("role","dialog"); d.setAttribute("aria-modal","true");
    d.innerHTML = `<div class="box2"><button class="x" type="button" aria-label="${esc(T("Fermer","Close","Cerrar","Schließen"))}">×</button><div class="xin"></div></div>`;
    document.body.appendChild(d);
    d.addEventListener("click", e=>{ if (e.target === d || e.target.closest(".x")) d.classList.remove("show"); });
    document.addEventListener("keydown", e=>{ if (e.key === "Escape") d.classList.remove("show"); });
  }
  return d;
}

// ---------- assistant en 3 questions ----------
const USES = [
  ["games", "🎮", ["Jouer","Gaming","Jugar","Spielen"], ["Valve.Steam","Discord.Discord","EpicGames.EpicGamesLauncher","Microsoft.VCRedist.2015+.x64","Microsoft.DirectX"]],
  ["study", "🎓", ["Étudier","Studying","Estudiar","Lernen"], ["TheDocumentFoundation.LibreOffice","SumatraPDF.SumatraPDF","Zoom.Zoom","Anki.Anki","Obsidian.Obsidian"]],
  ["work", "💼", ["Travailler, bureautique","Work, office","Trabajo, ofimática","Arbeit, Office"], ["TheDocumentFoundation.LibreOffice","Adobe.Acrobat.Reader.64-bit","Microsoft.Teams","Zoom.Zoom","ShareX.ShareX"]],
  ["create", "🎨", ["Photo, dessin, vidéo","Photo, drawing, video","Foto, dibujo, vídeo","Foto, Zeichnen, Video"], ["GIMP.GIMP","KDE.Krita","Inkscape.Inkscape","KDE.Kdenlive","OBSProject.OBSStudio"]],
  ["music", "🎵", ["Musique et son","Music and audio","Música y audio","Musik und Audio"], ["Spotify.Spotify","Audacity.Audacity","LMMS.LMMS"]],
  ["code", "💻", ["Programmer","Coding","Programar","Programmieren"], ["Microsoft.VisualStudioCode","Git.Git","Python.Python.3.13","OpenJS.NodeJS.LTS","Microsoft.WindowsTerminal"]],
  ["home", "🏠", ["Films, photos, au quotidien","Movies, photos, everyday","Películas, fotos, día a día","Filme, Fotos, Alltag"], ["Spotify.Spotify","IrfanSkiljan.IrfanView","Stremio.Stremio"]],
];
const BROWSERS = [["Google.Chrome","Chrome"],["Mozilla.Firefox","Firefox"],["Brave.Brave","Brave"],["Opera.OperaGX","Opera GX"],["", T("Garder Edge","Keep Edge","Quedarme con Edge","Bei Edge bleiben")]];
const EXTRAS = [
  ["sec", "🔒", ["Sécurité et mots de passe","Security and passwords","Seguridad y contraseñas","Sicherheit und Passwörter"], ["Bitwarden.Bitwarden","Malwarebytes.Malwarebytes"]],
  ["cloud", "☁️", ["Stockage en ligne","Cloud storage","Almacenamiento en la nube","Cloud-Speicher"], ["Google.GoogleDrive","Dropbox.Dropbox"]],
  ["chat", "💬", ["Discuter avec mes proches","Chatting with friends","Chatear con mis contactos","Mit Freunden chatten"], ["Discord.Discord","9NKSQGP7F2NH","Telegram.TelegramDesktop"]],
  ["remote", "🛟", ["Aider ou être aidé à distance","Remote help","Ayuda a distancia","Fernhilfe"], ["AnyDesk.AnyDesk"]],
  ["tools", "🧰", ["Outils pratiques","Handy tools","Herramientas prácticas","Praktische Werkzeuge"], ["voidtools.Everything","Microsoft.PowerToys","ShareX.ShareX"]],
];
const BASE = ["7zip.7zip","VideoLAN.VLC"];
const wiz = { step:0, uses:new Set(), browser:null, extras:new Set(), off:new Set() };
function wizKeys(){
  const out = [];
  const add = k => { if (k && A.byId.has(k) && !out.includes(k)) out.push(k); };
  if (wiz.browser) add(wiz.browser);
  USES.forEach(u=>{ if (wiz.uses.has(u[0])) u[3].forEach(add); });
  EXTRAS.forEach(u=>{ if (wiz.extras.has(u[0])) u[3].forEach(add); });
  BASE.forEach(add);
  return out;
}
function opt(type, name, value, on, icon, label){
  return `<label class="wopt"><input type="${type}" name="${name}" value="${esc(value)}"${on?" checked":""}><span>${icon?`<i>${icon}</i>`:""}${esc(label)}</span></label>`;
}
function renderWiz(){
  const d = dialog("wiz"), box = d.querySelector(".xin"), s = wiz.step;
  const steps = `<p class="wstep">${T("Question","Question","Pregunta","Frage")} ${Math.min(s+1,3)} / 3</p>`;
  let h = "";
  if (s === 0) h = steps + `<h3>${esc(T("Que faites-vous sur votre PC ?","What do you do on your PC?","¿Qué haces con tu PC?","Wofür nutzen Sie Ihren PC?"))}</h3><p class="warn">${esc(T("Plusieurs réponses possibles.","Pick as many as you like.","Puedes elegir varias.","Mehrere Antworten möglich."))}</p><div class="wopts">` + USES.map(u=>opt("checkbox","u",u[0],wiz.uses.has(u[0]),u[1],T(...u[2]))).join("") + `</div>`;
  if (s === 1) h = steps + `<h3>${esc(T("Quel navigateur voulez-vous ?","Which browser do you want?","¿Qué navegador quieres?","Welchen Browser möchten Sie?"))}</h3><div class="wopts">` + BROWSERS.map(b=>opt("radio","b",b[0],wiz.browser===b[0]||(wiz.browser===null&&b[0]===""),"",b[1])).join("") + `</div>`;
  if (s === 2) h = steps + `<h3>${esc(T("Autre chose d'utile ?","Anything else useful?","¿Algo más que te sirva?","Sonst noch etwas Nützliches?"))}</h3><p class="warn">${esc(T("Facultatif.","Optional.","Opcional.","Optional."))}</p><div class="wopts">` + EXTRAS.map(u=>opt("checkbox","e",u[0],wiz.extras.has(u[0]),u[1],T(...u[2]))).join("") + `</div>`;
  if (s === 3) {
    const keys = wizKeys();
    h = `<h3>${esc(T("Notre proposition","Our suggestion","Nuestra propuesta","Unser Vorschlag"))} · ${esc(A.nApps(keys.filter(k=>!wiz.off.has(k)).length))}</h3><p class="warn">${esc(T("Décochez ce dont vous n'avez pas besoin.","Uncheck what you don't need.","Desmarca lo que no necesites.","Entfernen Sie, was Sie nicht brauchen."))}</p><div class="wres">` +
      keys.map(k=>{ const a = A.byId.get(k); return `<label><input type="checkbox" data-k="${esc(k)}"${wiz.off.has(k)?"":" checked"}>${av(a)}<span><b>${esc(a.n)}</b><small>${esc(a.d||"")}</small></span></label>`; }).join("") + `</div>`;
  }
  const back = s > 0 ? `<button class="btn ghost" type="button" data-w="back">${esc(T("Retour","Back","Atrás","Zurück"))}</button>` : "";
  const next = s < 3 ? `<button class="btn mint" type="button" data-w="next">${esc(T("Suivant","Next","Siguiente","Weiter"))}</button>`
    : `<button class="btn" type="button" data-w="check">${esc(T("Cocher ces logiciels","Check these apps","Marcar estos programas","Diese auswählen"))}</button><button class="btn mint" type="button" data-w="go">${esc(T("Créer mon installateur","Create my installer","Crear mi instalador","Installationsprogramm erstellen"))}</button>`;
  box.innerHTML = h + `<div class="wnav">${back}${next}</div>`;
}
function wizApply(open){
  const keys = wizKeys().filter(k=>!wiz.off.has(k));
  keys.forEach(k=>A.sel.add(k)); A.refreshMarks();
  dialog("wiz").classList.remove("show");
  try { window.instalyoTrack?.("wizard"); } catch(e){}
  if (open) A.openGet();
  else { toast(T(`${keys.length} logiciels cochés`, `${keys.length} apps checked`, `${keys.length} programas marcados`, `${keys.length} Programme ausgewählt`)); }
}
document.addEventListener("click", e=>{
  if (e.target.closest("#wizGo")) { wiz.step = 0; wiz.off.clear(); renderWiz(); dialog("wiz").classList.add("show"); return; }
  const w = e.target.closest("#wiz [data-w]"); if (!w) return;
  const act = w.dataset.w;
  if (act === "next") { wiz.step++; renderWiz(); }
  if (act === "back") { wiz.step--; renderWiz(); }
  if (act === "check") wizApply(false);
  if (act === "go") wizApply(true);
});
document.addEventListener("change", e=>{
  const i = e.target; if (!i.closest || !i.closest("#wiz")) return;
  if (i.name === "u") i.checked ? wiz.uses.add(i.value) : wiz.uses.delete(i.value);
  if (i.name === "e") i.checked ? wiz.extras.add(i.value) : wiz.extras.delete(i.value);
  if (i.name === "b") wiz.browser = i.value;
  if (i.dataset.k) { i.checked ? wiz.off.delete(i.dataset.k) : wiz.off.add(i.dataset.k); }
});

// ---------- fenêtre de partage : lien, lien direct, QR code, favori ----------
let qrLoad = null;
function loadQR(){
  if (window.qrcode) return Promise.resolve();
  if (!qrLoad) qrLoad = new Promise((ok, ko)=>{ const s = document.createElement("script"); s.src = "qr.js"; s.onload = ok; s.onerror = ko; document.head.appendChild(s); });
  return qrLoad;
}
function shareURL(direct){
  const u = location.origin + location.pathname + "?l=" + [...A.sel].map(encodeURIComponent).join(",");
  return u + (LANG !== "fr" ? "&lang=" + LANG : "") + (direct ? "&go=1" : "");
}
function drawQR(url){
  const box = $("shQR"); if (!box) return;
  loadQR().then(()=>{
    try { const q = window.qrcode(0, "M"); q.addData(url); q.make(); box.innerHTML = q.createSvgTag({cellSize:4, margin:2, scalable:true}); }
    catch(e){ box.textContent = T("Sélection trop longue pour un QR code : utilisez le lien.","Selection too long for a QR code: use the link.","Selección demasiado larga para un código QR: usa el enlace.","Auswahl zu lang für einen QR-Code: Nutzen Sie den Link."); }
  }).catch(()=>{ box.hidden = true; });
}
window.instalyoShare = function(){
  const n = A.sel.size; if (!n) return;
  const d = dialog("share"), box = d.querySelector(".xin");
  box.innerHTML = `<h3>${esc(T("Partager ma sélection","Share my selection","Compartir mi selección","Meine Auswahl teilen"))} · ${esc(A.nApps(n))}</h3>
    <p class="warn">${esc(T("Ce lien coche les mêmes logiciels sur n'importe quel ordinateur.","This link checks the same apps on any computer.","Este enlace marca los mismos programas en cualquier ordenador.","Dieser Link wählt auf jedem Computer dieselben Programme aus."))}</p>
    <div class="shrow"><input id="shURL" readonly><button class="btn mint" type="button" id="shCopy">${esc(T("Copier","Copy","Copiar","Kopieren"))}</button></div>
    <label class="chk"><input type="checkbox" id="shDirect"><span>${esc(T("Lien d'installation directe : ouvre tout de suite la fenêtre de téléchargement","Direct install link: opens the download window right away","Enlace de instalación directa: abre enseguida la ventana de descarga","Direkter Installationslink: öffnet sofort das Download-Fenster"))}</span></label>
    <div class="shqr"><div id="shQR" aria-label="QR code"></div><p class="warn">${esc(T("Scannez-le avec votre téléphone pour le garder ou l'envoyer.","Scan it with your phone to keep or send it.","Escanéalo con tu móvil para guardarlo o enviarlo.","Scannen Sie ihn mit dem Handy, um ihn zu behalten oder zu senden."))}</p></div>
    <div class="wnav">${navigator.share ? `<button class="btn" type="button" id="shSend">${esc(T("Envoyer…","Send…","Enviar…","Senden…"))}</button>` : ""}<button class="btn" type="button" id="shFav">☆ ${esc(T("Mettre en favori","Bookmark it","Guardar en favoritos","Als Lesezeichen"))}</button></div>`;
  const upd = ()=>{ const u = shareURL($("shDirect").checked); $("shURL").value = u; drawQR(u); };
  $("shDirect").addEventListener("change", upd); upd();
  $("shCopy").addEventListener("click", async ()=>{
    try { await navigator.clipboard.writeText($("shURL").value); toast(T("Lien copié","Link copied","Enlace copiado","Link kopiert")); }
    catch(e){ $("shURL").select(); }
    try { window.instalyoTrack?.("share"); } catch(e){}
  });
  $("shSend")?.addEventListener("click", ()=>{ navigator.share({title:T("Ma sélection Instalyo","My Instalyo selection","Mi selección de Instalyo","Meine Instalyo-Auswahl"), url:$("shURL").value}).catch(()=>{}); });
  $("shFav").addEventListener("click", ()=>{
    // l'adresse de la page devient celle de la sélection : il suffit de l'ajouter aux favoris
    const u = new URL($("shURL").value); history.replaceState(null, "", u.pathname + u.search);
    const touch = matchMedia("(pointer:coarse)").matches, mac = /Mac/.test(navigator.platform||"");
    toast(touch ? T("Ajoutez maintenant la page aux favoris depuis le menu du navigateur","Now add the page to your bookmarks from the browser menu","Ahora añade la página a favoritos desde el menú del navegador","Fügen Sie die Seite jetzt über das Browsermenü zu den Lesezeichen hinzu")
      : T(`Appuyez sur ${mac?"⌘":"Ctrl"}+D pour l'ajouter à vos favoris`, `Press ${mac?"⌘":"Ctrl"}+D to bookmark it`, `Pulsa ${mac?"⌘":"Ctrl"}+D para guardarlo en favoritos`, `Drücken Sie ${mac?"⌘":"Strg"}+D, um ein Lesezeichen zu setzen`));
  });
  d.classList.add("show");
  $("shCopy").focus();
};

// ---------- fenêtre « Installer » : commandes Mac et Linux ----------
const PLAT = window.INSTALYO_PLAT || {};
window.instalyoOnGet = function(){
  const box = document.querySelector("#get .box2"); if (!box || !Object.keys(PLAT).length) return;
  let sec = $("platSec");
  if (!sec) {
    sec = document.createElement("section"); sec.id = "platSec";
    sec.innerHTML = `<details><summary><h4 style="display:inline">${esc(T("Sur Mac ou Linux ?","On Mac or Linux?","¿En Mac o Linux?","Auf Mac oder Linux?"))}</h4></summary>
      <p class="cmdlbl">Mac (Homebrew)</p><pre class="cmd"><code id="cmdMac"></code><button type="button" data-copy="cmdMac">${esc(T("Copier","Copy","Copiar","Kopieren"))}</button></pre>
      <p class="cmdlbl">Linux (Flatpak)</p><pre class="cmd"><code id="cmdLin"></code><button type="button" data-copy="cmdLin">${esc(T("Copier","Copy","Copiar","Kopieren"))}</button></pre>
      <p class="warn" id="platMiss"></p><p class="warn"><a href="${GP.maclinux}">${esc(T("Comment installer Homebrew et Flatpak","How to install Homebrew and Flatpak","Cómo instalar Homebrew y Flatpak","So installieren Sie Homebrew und Flatpak"))} →</a></p></details>`;
    const sections = box.querySelectorAll(":scope > section");
    const after = sections[1] || sections[sections.length-1];
    after ? after.after(sec) : box.appendChild(sec);
  }
  const list = A.chosen(), casks = [], forms = [], flat = [], none = [];
  list.forEach(a=>{
    const p = PLAT[A.keyOf(a)] || {};
    if (/^c:/.test(p.m||"")) casks.push(p.m.slice(2)); else if (/^f:/.test(p.m||"")) forms.push(p.m.slice(2));
    if (p.l) flat.push(p.l);
    if (!p.m && !p.l) none.push(a.n);
  });
  const mac = [casks.length ? "brew install --cask " + casks.join(" ") : "", forms.length ? "brew install " + forms.join(" ") : ""].filter(Boolean).join("\n");
  $("cmdMac").textContent = mac || T("Aucun de ces logiciels n'est sur Homebrew.","None of these apps are on Homebrew.","Ninguno de estos programas está en Homebrew.","Keines dieser Programme ist bei Homebrew.");
  $("cmdLin").textContent = flat.length ? "flatpak install -y flathub " + flat.join(" ") : T("Aucun de ces logiciels n'est sur Flathub.","None of these apps are on Flathub.","Ninguno de estos programas está en Flathub.","Keines dieser Programme ist bei Flathub.");
  $("platMiss").textContent = none.length ? T("Windows uniquement : ","Windows only: ","Solo Windows: ","Nur Windows: ") + none.join(", ") : "";
};
})();
