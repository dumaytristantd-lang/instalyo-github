/* Instalyo : cookies de mesure d'audience (Google Analytics 4), seulement après accord du visiteur.
   Le choix est gardé 13 mois (recommandation CNIL), puis redemandé. Lien « Gérer les cookies » : [data-cookies]. */
(function () {
  var me = document.currentScript, ID = me && me.getAttribute("data-ga");
  if (!/^G-[A-Z0-9]{6,12}$/.test(ID || "")) return;
  var KEY = "instalyo.cookies", MAX = 395 * 864e5, loaded = false, box = null;
  var privacy = me.getAttribute("data-privacy") || "confidentialite/";
  var lg = function () { return (document.documentElement.lang || "fr").slice(0, 2); };
  var en = function () { return lg() !== "fr"; };
  var X = {
    es: { "Cookies": "Cookies", "Learn more": "Más información", "Decline": "Rechazar", "Accept": "Aceptar",
      "msg": "Nos gustaría usar cookies de medición de audiencia (Google Analytics) para saber qué páginas y qué programas interesan a los visitantes. Sin publicidad. Puedes cambiar de opinión en cualquier momento." },
    de: { "Cookies": "Cookies", "Learn more": "Mehr erfahren", "Decline": "Ablehnen", "Accept": "Akzeptieren",
      "msg": "Wir möchten Cookies zur Reichweitenmessung (Google Analytics) verwenden, um zu erfahren, welche Seiten und Programme die Besucher interessieren. Keine Werbung. Sie können Ihre Meinung jederzeit ändern." }
  };
  var T = function (fr, e, key) { var l = lg(); if (l === "fr") return fr; if (X[l]) return X[l][key || e] || e; return e; };

  function read() {
    try {
      var c = JSON.parse(localStorage.getItem(KEY) || "null");
      if (c && (c.v === "oui" || c.v === "non") && Date.now() - c.t < MAX) return c.v;
    } catch (e) {}
    return null;
  }
  function save(v) { try { localStorage.setItem(KEY, JSON.stringify({ v: v, t: Date.now() })); } catch (e) {} }

  function load() {
    if (loaded) return;
    loaded = true;
    window.dataLayer = window.dataLayer || [];
    window.gtag = function () { window.dataLayer.push(arguments); };
    window.gtag("js", new Date());
    window.gtag("config", ID, { cookie_expires: 395 * 86400, allow_google_signals: false, allow_ad_personalization_signals: false });
    var s = document.createElement("script");
    s.async = true;
    s.src = "https://www.googletagmanager.com/gtag/js?id=" + encodeURIComponent(ID);
    document.head.appendChild(s);
  }
  function wipe() { // retire les cookies _ga si le visiteur change d'avis
    document.cookie.split(";").forEach(function (c) {
      var n = c.split("=")[0].trim();
      if (n.indexOf("_ga") !== 0) return;
      var h = location.hostname.split("."), d;
      for (var i = 0; i < h.length; i++) {
        d = h.slice(i).join(".");
        document.cookie = n + "=; Max-Age=0; path=/; domain=." + d;
      }
      document.cookie = n + "=; Max-Age=0; path=/";
    });
  }

  function btn(label, main) {
    var b = document.createElement("button");
    b.type = "button";
    b.textContent = label;
    b.style.cssText = "font:inherit;font-weight:600;border-radius:10px;padding:9px 16px;cursor:pointer;border:1px solid #0f172a;" +
      (main ? "background:#0f172a;color:#fff" : "background:#fff;color:#0f172a");
    return b;
  }
  function show() {
    if (box) box.remove();
    box = document.createElement("div");
    box.setAttribute("role", "dialog");
    box.setAttribute("aria-label", T("Cookies", "Cookies"));
    box.style.cssText = "position:fixed;left:16px;right:16px;bottom:16px;z-index:9999;max-width:560px;margin:0 auto;background:#fff;color:#0f172a;" +
      "border:1px solid #e2e8f0;border-radius:16px;box-shadow:0 12px 40px rgba(15,23,42,.18);padding:18px 20px;font:15px/1.5 Inter,system-ui,sans-serif";
    var p = document.createElement("p");
    p.style.margin = "0 0 12px";
    p.textContent = T("Nous aimerions utiliser des cookies de mesure d'audience (Google Analytics) pour savoir quelles pages et quels logiciels intéressent les visiteurs. Aucune publicité. Vous pouvez changer d'avis à tout moment.",
      "We'd like to use audience measurement cookies (Google Analytics) to learn which pages and apps interest visitors. No advertising. You can change your mind at any time.", "msg");
    var a = document.createElement("a");
    a.href = (en() && me.getAttribute("data-privacy-en")) || privacy;
    a.textContent = T("En savoir plus", "Learn more");
    a.style.cssText = "color:inherit;margin-right:auto;align-self:center";
    var row = document.createElement("div");
    row.style.cssText = "display:flex;gap:10px;flex-wrap:wrap";
    var no = btn(T("Refuser", "Decline"), false), yes = btn(T("Accepter", "Accept"), true);
    no.onclick = function () { save("non"); wipe(); box.remove(); box = null; };
    yes.onclick = function () { save("oui"); box.remove(); box = null; load(); };
    row.append(a, no, yes);
    box.append(p, row);
    document.body.appendChild(box);
  }

  // événements (installateur créé, partage…) : envoyés seulement si le visiteur a accepté
  window.instalyoTrack = function (name, params) {
    try { if (loaded && window.gtag) window.gtag("event", name, params || {}); } catch (e) {}
  };
  document.addEventListener("click", function (e) {
    var l = e.target.closest && e.target.closest("[data-cookies]");
    if (l) { e.preventDefault(); show(); }
  });
  function start() {
    var c = read();
    if (c === "oui") load();
    else if (c === null) show();
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
