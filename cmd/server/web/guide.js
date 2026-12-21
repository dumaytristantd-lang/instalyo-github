// Instalyo — guides : cases mémorisées sur l'appareil, boutons « Copier », générateur de badge.
(function(){
  "use strict";
  var lang = document.documentElement.lang || "fr";
  var T = {fr:["Copier","Copié"], en:["Copy","Copied"], es:["Copiar","Copiado"], de:["Kopieren","Kopiert"]}[lang] || ["Copy","Copied"];
  // cases à cocher : gardées dans le navigateur, par page
  var key = "instalyo.check." + location.pathname;
  var boxes = document.querySelectorAll(".check input[type=checkbox]");
  var saved = [];
  try { saved = JSON.parse(localStorage.getItem(key) || "[]"); } catch(e){}
  boxes.forEach(function(b, i){
    b.checked = saved.indexOf(i) >= 0;
    b.addEventListener("change", function(){
      var on = [];
      boxes.forEach(function(x, j){ if (x.checked) on.push(j); });
      try { localStorage.setItem(key, JSON.stringify(on)); } catch(e){}
    });
  });
  // boutons « Copier »
  function addCopy(pre){
    if (pre.querySelector(".cpb")) return;
    var b = document.createElement("button"); b.type = "button"; b.className = "cpb"; b.textContent = T[0];
    b.addEventListener("click", function(){
      var c = pre.cloneNode(true); var x = c.querySelector(".cpb"); if (x) x.remove(); var txt = c.textContent;
      var done = function(){ b.textContent = T[1]; setTimeout(function(){ b.textContent = T[0]; }, 1500); };
      if (navigator.clipboard) navigator.clipboard.writeText(txt).then(done, function(){});
    });
    pre.style.paddingRight = "90px"; pre.appendChild(b);
  }
  document.querySelectorAll("pre.cp").forEach(addCopy);
  // générateur de badge
  var box = document.getElementById("badge");
  if (box) {
    var sel = document.getElementById("bApp"), html = document.getElementById("bHtml"), md = document.getElementById("bMd");
    var canon = box.getAttribute("data-base") || "";
    var base = new URL(box.getAttribute("data-root") || "./", /^https:\/\//.test(canon) ? canon : location.href).href;
    var alt = document.getElementById("bImg").getAttribute("alt");
    var img = base + "badge-" + lang + ".svg";
    var setText = function(pre, txt){
      var code = pre.querySelector("code");
      if (!code) { code = document.createElement("code"); pre.insertBefore(code, pre.firstChild); }
      code.textContent = txt;
    };
    var upd = function(){
      var href = base + sel.value;
      setText(html, '<a href="' + href + '"><img src="' + img + '" alt="' + alt + '" width="200" height="56"></a>');
      setText(md, "[![" + alt + "](" + img + ")](" + href + ")");
    };
    sel.addEventListener("change", upd); upd();
    addCopy(html); addCopy(md);
  }
})();
