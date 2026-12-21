// Instalyo — site public. Les données viennent de data.js, le lanceur Windows de stub.js.
{
// ---------- Données : fournies par data.js (window.INSTALYO_DATA) ----------
const DATA = window.INSTALYO_DATA || {categories:[],packs:[],apps:[],theme:{}};
// ---------- langue : ?lang=fr|en|es|de, sinon le choix gardé, sinon la langue du navigateur ----------
const LANGS = ["fr","en","es","de"];
const LANG = (()=>{ let l = new URLSearchParams(location.search).get("lang");
  if (!LANGS.includes(l)) { try { l = localStorage.getItem("instalyo.lang"); } catch(e){} }
  if (!LANGS.includes(l)) { const n = (navigator.language||"fr").slice(0,2).toLowerCase(); l = LANGS.includes(n) ? n : "en"; }
  try { localStorage.setItem("instalyo.lang", l); } catch(e){}
  return l; })();
const EN_ = LANG!=="fr";
// L(français, anglais, espagnol?, allemand?) : sans traduction fournie, l'espagnol et l'allemand viennent de TR_ES / TR_DE.
const L = (fr,en,es,de) => LANG==="fr" ? fr : LANG==="en" ? en : LANG==="es" ? (es ?? TR_ES[en] ?? en) : (de ?? TR_DE[en] ?? en);
const nApps = n => n + " " + L(n>1?"logiciels":"logiciel", n>1?"apps":"app", n>1?"programas":"programa", n>1?"Programme":"Programm");
// chemins des pages fixes dans chaque langue (les pages légales espagnoles et allemandes sont en anglais)
const PATHS = {fr:{list:"logiciels/",legal:"mentions-legales/",priv:"confidentialite/",terms:"conditions/",alt:"alternative/",alts:"alternatives/"},
  en:{list:"en/apps/",legal:"en/legal/",priv:"en/privacy/",terms:"en/terms/",alt:"en/alternative/",alts:"en/alternatives/"},
  es:{list:"es/programas/",legal:"en/legal/",priv:"en/privacy/",terms:"en/terms/",alt:"es/alternativa/",alts:"es/alternativas/"},
  de:{list:"de/programme/",legal:"en/legal/",priv:"en/privacy/",terms:"en/terms/",alt:"de/alternative/",alts:"de/alternativen/"}}[LANG];
const UI_EN = {"allsw": "All apps", "src": "Source code", "legal": "Legal notice", "priv": "Privacy", "terms": "Terms of use", "cgu": "By downloading, you accept the <a href=\"en/terms/\">terms of use</a>: the installer accepts the licenses of the chosen apps for you.", "w4": "<a href=\"en/privacy/\">Privacy policy</a>", "cookies": "Cookie settings", "nav1": "Software", "nav3": "How it works", "nav4": "Suggest an app", "heroT": "All your apps.<br>One installer.", "heroP": "Check what you need, then install everything at once with our .exe, with Chocolatey or from the official websites. Always the latest stable version.", "trust": "Free · <span class=\"noads\">no ads · </span>no bundled software · <a href=\"#confiance\">public source code</a>", "st1": "apps", "st2": "categories", "st3": "ways to install", "packsT": "Ready-made packs", "packsP": "One click checks a whole set of apps. You can then add or remove some.", "catT": "The catalog", "catP": "Every app is available through winget (Microsoft), Chocolatey or its official website. The version shown is the latest stable one known to the catalog; installation always fetches the newest.", "loading": "Loading the catalog…", "trT": "Why you can trust us", "trP": "An installer that installs other programs should be checked. Here is exactly what Instalyo does, and doesn't do.", "tr1": "Nothing is hosted here", "tr1p": "Each app is downloaded from its publisher's official servers, through winget (Microsoft) or Chocolatey. Instalyo modifies no files.", "tr2": "No bundled software", "tr2p": "No toolbars, no “partner offers”, no hidden checkboxes: only the apps you check get installed.", "tr3": "Public source code", "tr3p": "All the code of the website and the installer is public. <a id=\"repoLink\" href=\"https://github.com/\" target=\"_blank\" rel=\"noopener\">View the code on GitHub ↗</a>", "tr4": "Check it yourself", "tr4p": "Before running the file, have it scanned by more than 60 antivirus engines: <a href=\"https://www.virustotal.com/gui/home/upload\" target=\"_blank\" rel=\"noopener\">VirusTotal ↗</a>", "ssT": "“Windows protected your PC”?", "ssP": "That's normal: Windows shows this message for any recent program it doesn't know yet, even a safe one. To continue:", "ssL": "<li>Click <b>More info</b>.</li><li>Then <b>Run anyway</b>.</li>", "ssImg": "<strong>Windows protected your PC</strong>Microsoft Defender SmartScreen prevented an unrecognized app from starting.<br><u>More info</u><br><span>Run anyway</span>", "howT": "How it works", "howP": "Instalyo relies on winget (the Windows package manager) and Chocolatey. Both download installers from the publishers' official servers.", "h1": "Check", "h1p": "Pick your apps from the catalog or start from a pack.", "h2": "Download", "h2p": "Choose the method: our .exe (winget then Chocolatey), Chocolatey only, or links to the official websites.", "h3": "Run", "h3p": "It asks for admin rights once, then installs or updates each app to its latest stable version.", "faq": "<details><summary>Will it work on my PC?</summary><p>Yes on Windows 10 (version 1809 or later) and Windows 11. If winget is missing, the installer tells you how to add “App Installer” from the Microsoft Store.</p></details>\n    <details><summary>How do I update my apps later?</summary><p>Keep the downloaded .exe file. Run it again whenever you like: it updates each app to its latest stable version and leaves the ones already up to date alone.</p></details>\n    <details><summary>What if an app is already installed?</summary><p>It's updated to the latest stable version, or reported as “up to date”.</p></details>\n    <details><summary>Is it really the latest version?</summary><p>Yes. winget and Chocolatey always install the most recent published version, ignoring betas and previews. The number shown on the site is a reference and may be a few days behind.</p></details>\n    <details><summary>Which method should I choose?</summary><p>“Automatic” suits almost everyone: winget first, Chocolatey if needed. “Chocolatey” installs Chocolatey if it's missing. “Official websites” simply gives you the publishers' download links.</p></details>\n    <details><summary>Where do the files come from?</summary><p>From the publishers' official servers, through the winget (Microsoft) and Chocolatey repositories, or directly from their website. Instalyo hosts no installer and adds nothing.</p></details>\n    <details><summary>Why does Windows show a warning?</summary><p>A new program not yet recognized by SmartScreen may show “Windows protected your PC”. Click “More info”, then “Run anyway”.</p></details>", "reqT": "Missing an app?", "reqP": "Suggest it here. Each request is checked, then added to the catalog if the app is available on winget or Chocolatey.", "w1": "Give the official website: it's used to check it's the right publisher.", "w2": "No pirated software, cracks or modified versions.", "w3": "Your e-mail is required: it is used to confirm the request and let you know when the app is added. It is never shown or shared.", "reqs": "Requests received", "lName": "App name", "lUrl": "Official website", "lCat": "Category", "lWhy": "Why add it? <small>optional</small>", "lMail": "Your e-mail", "send": "Send the request", "marks": "Trademarks belong to their respective owners.", "share": "Share", "clear": "Uncheck all", "go": "Create my installer", "g1": "With the Instalyo installer", "m1": "<b>Automatic (recommended)</b><span>winget first, Chocolatey if an app is missing or fails.</span>", "m2": "<b>Chocolatey</b><span>Everything goes through Chocolatey, installed automatically if missing.</span>", "m3": "<b>winget only</b><span>The package manager built into Windows 10 and 11.</span>", "exe": "Download the .exe installer", "g2": "Or from the command line", "g2c": "Chocolatey (PowerShell as administrator)", "cp1": "Copy", "cp2": "Copy", "g3": "Or from the official websites", "close": "Close", "tag": "install your Windows apps in one go", "qph": "Search: VLC, Discord, Python…", "nph": "E.g. Affinity Photo", "wph": "What it does, who uses it…", "mph": "you@example.com", "shareT": "Copy a link that checks these apps", "updT": "Already set up? Update everything", "updP": "A small file updates every app installed on your PC at once, even those that don't come from Instalyo. Run it again whenever you like.", "updBtn": "Download “Update everything”", "proT": "Pro mode", "free": "free", "proP": "For schools, non-profits and businesses: a single installer for all your PCs, with the desktop icons you choose, placed where you want.", "proL": "<li>The same file on 1 or 100 PCs: each one gets the same apps, always in their latest version.</li><li>Choose which icons appear on the desktop, and place them on a grid.</li><li>Shortcuts added by the installations that you didn't want are removed.</li><li>Free, with no account and no limit.</li>", "proBtn": "Prepare a Pro installer", "proSum": "Pro mode: desktop icons (optional)", "proOn": "Choose the desktop icons", "proHelp": "Check the apps that should have a desktop icon, then drag the icons onto the grid (or tap an icon, then a cell). Icons already on the desktop are left alone.", "proPlace": "Place the icons where I chose", "proClean": "Also remove other shortcuts added during the installation", "don": "☕ Support Instalyo", "donP": "Was Instalyo useful? You can support the project:", "altT": "Free alternatives to paid software", "altP": "Replace Photoshop, Office, WinRAR… with free equivalents, installed in one go."};
const UI_ES = {"allsw": "Todos los programas", "src": "Código fuente", "legal": "Aviso legal (en inglés)", "priv": "Privacidad (en inglés)", "terms": "Condiciones de uso (en inglés)", "cgu": "Al descargar, aceptas las <a href=\"en/terms/\">condiciones de uso</a> (en inglés): el instalador acepta por ti las licencias de los programas elegidos.", "w4": "<a href=\"en/privacy/\">Política de privacidad</a> (en inglés)", "cookies": "Configurar cookies", "nav1": "Programas", "nav3": "Cómo funciona", "nav4": "Proponer un programa", "heroT": "Todos tus programas.<br>Un solo instalador.", "heroP": "Marca lo que necesitas e instálalo todo de una vez con nuestro .exe, con Chocolatey o desde los sitios oficiales. Siempre la última versión estable.", "trust": "Gratis · <span class=\"noads\">sin publicidad · </span>sin programas añadidos · <a href=\"#confiance\">código fuente público</a>", "st1": "programas", "st2": "categorías", "st3": "formas de instalar", "packsT": "Packs listos para usar", "packsP": "Un clic marca un conjunto de programas. Después puedes añadir o quitar.", "catT": "El catálogo", "catP": "Cada programa está disponible a través de winget (Microsoft), Chocolatey o su sitio oficial. La versión mostrada es la última versión estable conocida por el catálogo; la instalación siempre busca la más reciente.", "loading": "Cargando el catálogo…", "trT": "Por qué puedes confiar en nosotros", "trP": "Un instalador que instala otros programas merece ser revisado. Esto es exactamente lo que hace Instalyo, y lo que no hace.", "tr1": "Aquí no se aloja nada", "tr1p": "Cada programa se descarga de los servidores oficiales de su editor, mediante winget (Microsoft) o Chocolatey. Instalyo no modifica ningún archivo.", "tr2": "Sin programas añadidos", "tr2p": "Sin barras de herramientas, sin «ofertas de socios», sin casillas ocultas: solo se instalan los programas que marcas.", "tr3": "Código fuente público", "tr3p": "Todo el código del sitio y del instalador es público. <a id=\"repoLink\" href=\"https://github.com/\" target=\"_blank\" rel=\"noopener\">Ver el código en GitHub ↗</a>", "tr4": "Compruébalo tú mismo", "tr4p": "Antes de ejecutar el archivo, haz que lo analicen más de 60 antivirus: <a href=\"https://www.virustotal.com/gui/home/upload\" target=\"_blank\" rel=\"noopener\">VirusTotal ↗</a>", "ssT": "¿«Windows protegió su PC»?", "ssP": "Es normal: Windows muestra este mensaje para cualquier programa reciente que aún no conoce, aunque sea seguro. Para continuar:", "ssL": "<li>Haz clic en <b>Más información</b>.</li><li>Luego en <b>Ejecutar de todas formas</b>.</li>", "ssImg": "<strong>Windows protegió su PC</strong>Microsoft Defender SmartScreen impidió que se iniciara una aplicación no reconocida.<br><u>Más información</u><br><span>Ejecutar de todas formas</span>", "howT": "Cómo funciona", "howP": "Instalyo se apoya en winget (el gestor de paquetes de Windows) y en Chocolatey. Ambos descargan los instaladores desde los servidores oficiales de los editores.", "h1": "Marca", "h1p": "Elige tus programas en el catálogo o parte de un pack.", "h2": "Descarga", "h2p": "Elige el método: nuestro .exe (winget y luego Chocolatey), solo Chocolatey, o los enlaces de los sitios oficiales.", "h3": "Ejecuta", "h3p": "Pide los derechos de administrador una vez e instala o actualiza cada programa a su última versión estable.", "faq": "<details><summary>¿Funciona en mi PC?</summary><p>Sí, en Windows 10 (versión 1809 o posterior) y Windows 11. Si falta winget, el instalador te indica cómo añadir «Instalador de aplicación» desde Microsoft Store.</p></details>\n    <details><summary>¿Cómo actualizo mis programas más adelante?</summary><p>Guarda el archivo .exe descargado. Ejecútalo cuando quieras: actualiza cada programa a su última versión estable y deja tranquilos los que ya están al día.</p></details>\n    <details><summary>¿Y si un programa ya está instalado?</summary><p>Se actualiza a la última versión estable, o se indica «ya está actualizado».</p></details>\n    <details><summary>¿Es realmente la última versión?</summary><p>Sí. winget y Chocolatey instalan siempre la versión publicada más reciente, ignorando betas y versiones preliminares. El número mostrado en el sitio es una referencia y puede llevar unos días de retraso.</p></details>\n    <details><summary>¿Qué método elegir?</summary><p>«Automático» sirve a casi todo el mundo: winget primero y Chocolatey si hace falta. «Chocolatey» instala Chocolatey si falta. «Sitios oficiales» te da simplemente los enlaces de descarga de los editores.</p></details>\n    <details><summary>¿De dónde vienen los archivos?</summary><p>De los servidores oficiales de los editores, a través de los repositorios de winget (Microsoft) y Chocolatey, o directamente de su sitio web. Instalyo no aloja ningún instalador y no añade nada.</p></details>\n    <details><summary>¿Por qué Windows muestra una advertencia?</summary><p>Un programa nuevo que SmartScreen aún no reconoce puede mostrar «Windows protegió su PC». Haz clic en «Más información» y luego en «Ejecutar de todas formas».</p></details>", "reqT": "¿Te falta un programa?", "reqP": "Propónlo aquí. Cada solicitud se revisa y se añade al catálogo si el programa está disponible en winget o Chocolatey.", "w1": "Indica el sitio oficial: sirve para comprobar que es el editor correcto.", "w2": "Nada de programas pirateados, cracks ni versiones modificadas.", "w3": "Tu correo es obligatorio: sirve para confirmar la solicitud y avisarte cuando se añada el programa. Nunca se muestra ni se comparte.", "reqs": "Solicitudes recibidas", "lName": "Nombre del programa", "lUrl": "Sitio oficial", "lCat": "Categoría", "lWhy": "¿Por qué añadirlo? <small>opcional</small>", "lMail": "Tu correo electrónico", "send": "Enviar la solicitud", "marks": "Las marcas citadas pertenecen a sus respectivos propietarios.", "share": "Compartir", "clear": "Desmarcar todo", "go": "Crear mi instalador", "g1": "Con el instalador Instalyo", "m1": "<b>Automático (recomendado)</b><span>winget primero, Chocolatey si un programa falta o falla.</span>", "m2": "<b>Chocolatey</b><span>Todo pasa por Chocolatey, que se instala automáticamente si falta.</span>", "m3": "<b>Solo winget</b><span>El gestor integrado en Windows 10 y 11.</span>", "exe": "Descargar el instalador .exe", "g2": "O desde la línea de comandos", "g2c": "Chocolatey (PowerShell como administrador)", "cp1": "Copiar", "cp2": "Copiar", "g3": "O desde los sitios oficiales", "close": "Cerrar", "tag": "instala tus programas de Windows de una vez", "qph": "Buscar: VLC, Discord, Python…", "nph": "Ej.: Affinity Photo", "wph": "Qué hace, quién lo usa…", "mph": "tu@ejemplo.com", "shareT": "Copiar un enlace que marca estos programas", "updT": "¿Ya tienes todo? Actualízalo todo", "updP": "Un pequeño archivo actualiza de una vez todos los programas instalados en tu PC, incluso los que no vienen de Instalyo. Ejecútalo cuando quieras.", "updBtn": "Descargar «Actualizar todo»", "proT": "Modo Pro", "free": "gratis", "proP": "Para escuelas, asociaciones y empresas: un solo instalador para todos tus PC, con los iconos de escritorio que elijas, colocados donde quieras.", "proL": "<li>El mismo archivo en 1 o 100 PC: cada uno recibe los mismos programas, siempre en su última versión.</li><li>Elige qué iconos aparecen en el escritorio y colócalos en una cuadrícula.</li><li>Se quitan los accesos directos añadidos por las instalaciones que no querías.</li><li>Gratis, sin cuenta y sin límite.</li>", "proBtn": "Preparar un instalador Pro", "proSum": "Modo Pro: iconos del escritorio (opcional)", "proOn": "Elegir los iconos del escritorio", "proHelp": "Marca los programas que deben tener un icono en el escritorio y arrastra los iconos a la cuadrícula (o toca un icono y luego una casilla). Los iconos que ya están en el escritorio no se tocan.", "proPlace": "Colocar los iconos donde elegí", "proClean": "Quitar también los demás accesos directos añadidos durante la instalación", "don": "☕ Apoyar Instalyo", "donP": "¿Te ha sido útil Instalyo? Puedes apoyar el proyecto:", "altT": "Alternativas gratuitas a los programas de pago", "altP": "Sustituye Photoshop, Office, WinRAR… por equivalentes gratuitos, instalados de una vez."};
const UI_DE = {"allsw": "Alle Programme", "src": "Quellcode", "legal": "Impressum (auf Englisch)", "priv": "Datenschutz (auf Englisch)", "terms": "Nutzungsbedingungen (auf Englisch)", "cgu": "Mit dem Herunterladen akzeptieren Sie die <a href=\"en/terms/\">Nutzungsbedingungen</a> (auf Englisch): Das Installationsprogramm akzeptiert für Sie die Lizenzen der gewählten Programme.", "w4": "<a href=\"en/privacy/\">Datenschutzerklärung</a> (auf Englisch)", "cookies": "Cookie-Einstellungen", "nav1": "Programme", "nav3": "So funktioniert's", "nav4": "Programm vorschlagen", "heroT": "Alle Ihre Programme.<br>Ein Installationsprogramm.", "heroP": "Wählen Sie aus, was Sie brauchen, und installieren Sie alles auf einmal mit unserer .exe, mit Chocolatey oder von den offiziellen Websites. Immer die neueste stabile Version.", "trust": "Kostenlos · <span class=\"noads\">ohne Werbung · </span>keine Zusatzsoftware · <a href=\"#confiance\">öffentlicher Quellcode</a>", "st1": "Programme", "st2": "Kategorien", "st3": "Installationswege", "packsT": "Fertige Pakete", "packsP": "Ein Klick wählt eine ganze Gruppe von Programmen aus. Danach können Sie welche hinzufügen oder entfernen.", "catT": "Der Katalog", "catP": "Jedes Programm ist über winget (Microsoft), Chocolatey oder seine offizielle Website verfügbar. Die angezeigte Version ist die neueste stabile Version, die der Katalog kennt; die Installation holt immer die aktuellste.", "loading": "Katalog wird geladen…", "trT": "Warum Sie uns vertrauen können", "trP": "Ein Programm, das andere Programme installiert, sollte man prüfen. Genau das macht Instalyo, und das macht es nicht.", "tr1": "Hier wird nichts gehostet", "tr1p": "Jedes Programm wird über winget (Microsoft) oder Chocolatey von den offiziellen Servern seines Herstellers geladen. Instalyo verändert keine Dateien.", "tr2": "Keine Zusatzsoftware", "tr2p": "Keine Toolbars, keine „Partnerangebote“, keine versteckten Häkchen: Es wird nur installiert, was Sie auswählen.", "tr3": "Öffentlicher Quellcode", "tr3p": "Der gesamte Code der Website und des Installationsprogramms ist öffentlich. <a id=\"repoLink\" href=\"https://github.com/\" target=\"_blank\" rel=\"noopener\">Code auf GitHub ansehen ↗</a>", "tr4": "Prüfen Sie selbst", "tr4p": "Lassen Sie die Datei vor dem Start von über 60 Virenscannern prüfen: <a href=\"https://www.virustotal.com/gui/home/upload\" target=\"_blank\" rel=\"noopener\">VirusTotal ↗</a>", "ssT": "„Der Computer wurde durch Windows geschützt“?", "ssP": "Das ist normal: Windows zeigt diese Meldung bei jedem neuen Programm, das es noch nicht kennt, auch wenn es sicher ist. So geht es weiter:", "ssL": "<li>Klicken Sie auf <b>Weitere Informationen</b>.</li><li>Dann auf <b>Trotzdem ausführen</b>.</li>", "ssImg": "<strong>Der Computer wurde durch Windows geschützt</strong>Von Microsoft Defender SmartScreen wurde der Start einer unbekannten App verhindert.<br><u>Weitere Informationen</u><br><span>Trotzdem ausführen</span>", "howT": "So funktioniert's", "howP": "Instalyo nutzt winget (den Paketmanager von Windows) und Chocolatey. Beide laden die Installationsdateien von den offiziellen Servern der Hersteller.", "h1": "Auswählen", "h1p": "Wählen Sie Ihre Programme im Katalog oder starten Sie mit einem Paket.", "h2": "Herunterladen", "h2p": "Wählen Sie die Methode: unsere .exe (winget, dann Chocolatey), nur Chocolatey oder die Links der offiziellen Websites.", "h3": "Starten", "h3p": "Es fragt einmal nach Administratorrechten und installiert oder aktualisiert jedes Programm auf die neueste stabile Version.", "faq": "<details><summary>Funktioniert es auf meinem PC?</summary><p>Ja, unter Windows 10 (Version 1809 oder neuer) und Windows 11. Fehlt winget, erklärt das Installationsprogramm, wie Sie den „App-Installer“ aus dem Microsoft Store hinzufügen.</p></details>\n    <details><summary>Wie aktualisiere ich meine Programme später?</summary><p>Behalten Sie die heruntergeladene .exe-Datei. Starten Sie sie, wann Sie wollen: Sie aktualisiert jedes Programm auf die neueste stabile Version und lässt aktuelle Programme in Ruhe.</p></details>\n    <details><summary>Und wenn ein Programm schon installiert ist?</summary><p>Es wird auf die neueste stabile Version aktualisiert oder als „bereits aktuell“ gemeldet.</p></details>\n    <details><summary>Ist es wirklich die neueste Version?</summary><p>Ja. winget und Chocolatey installieren immer die zuletzt veröffentlichte Version und ignorieren Betas und Vorschauversionen. Die auf der Website angezeigte Nummer dient als Orientierung und kann einige Tage zurückliegen.</p></details>\n    <details><summary>Welche Methode soll ich wählen?</summary><p>„Automatisch“ passt fast immer: zuerst winget, bei Bedarf Chocolatey. „Chocolatey“ installiert Chocolatey, falls es fehlt. „Offizielle Websites“ gibt Ihnen einfach die Download-Links der Hersteller.</p></details>\n    <details><summary>Woher kommen die Dateien?</summary><p>Von den offiziellen Servern der Hersteller, über die Paketquellen von winget (Microsoft) und Chocolatey oder direkt von deren Website. Instalyo hostet keine Installationsdateien und fügt nichts hinzu.</p></details>\n    <details><summary>Warum zeigt Windows eine Warnung?</summary><p>Ein neues Programm, das SmartScreen noch nicht kennt, kann „Der Computer wurde durch Windows geschützt“ anzeigen. Klicken Sie auf „Weitere Informationen“ und dann auf „Trotzdem ausführen“.</p></details>", "reqT": "Fehlt Ihnen ein Programm?", "reqP": "Schlagen Sie es hier vor. Jeder Vorschlag wird geprüft und in den Katalog aufgenommen, wenn das Programm über winget oder Chocolatey verfügbar ist.", "w1": "Geben Sie die offizielle Website an: So prüfen wir, dass es der richtige Hersteller ist.", "w2": "Keine Raubkopien, Cracks oder veränderten Versionen.", "w3": "Ihre E-Mail-Adresse ist erforderlich: Sie dient dazu, den Vorschlag zu bestätigen und Sie zu benachrichtigen, wenn das Programm hinzugefügt wird. Sie wird nie angezeigt oder weitergegeben.", "reqs": "Eingegangene Vorschläge", "lName": "Name des Programms", "lUrl": "Offizielle Website", "lCat": "Kategorie", "lWhy": "Warum hinzufügen? <small>optional</small>", "lMail": "Ihre E-Mail-Adresse", "send": "Vorschlag senden", "marks": "Die genannten Marken gehören ihren jeweiligen Inhabern.", "share": "Teilen", "clear": "Alle abwählen", "go": "Mein Installationsprogramm erstellen", "g1": "Mit dem Instalyo-Installationsprogramm", "m1": "<b>Automatisch (empfohlen)</b><span>Zuerst winget, Chocolatey, wenn ein Programm fehlt oder scheitert.</span>", "m2": "<b>Chocolatey</b><span>Alles läuft über Chocolatey, das bei Bedarf automatisch installiert wird.</span>", "m3": "<b>Nur winget</b><span>Der in Windows 10 und 11 eingebaute Paketmanager.</span>", "exe": "Installationsprogramm (.exe) herunterladen", "g2": "Oder über die Befehlszeile", "g2c": "Chocolatey (PowerShell als Administrator)", "cp1": "Kopieren", "cp2": "Kopieren", "g3": "Oder von den offiziellen Websites", "close": "Schließen", "tag": "Windows-Programme auf einmal installieren", "qph": "Suchen: VLC, Discord, Python…", "nph": "z. B. Affinity Photo", "wph": "Was es macht, wer es nutzt…", "mph": "sie@beispiel.de", "shareT": "Einen Link kopieren, der diese Programme auswählt", "updT": "Schon eingerichtet? Alles aktualisieren", "updP": "Eine kleine Datei aktualisiert auf einmal alle auf Ihrem PC installierten Programme, auch solche, die nicht von Instalyo stammen. Starten Sie sie, wann Sie wollen.", "updBtn": "„Alles aktualisieren“ herunterladen", "proT": "Pro-Modus", "free": "kostenlos", "proP": "Für Schulen, Vereine und Unternehmen: ein einziges Installationsprogramm für alle Ihre PCs, mit den Desktop-Symbolen Ihrer Wahl, an der Stelle, die Sie möchten.", "proL": "<li>Dieselbe Datei auf 1 oder 100 PCs: Jeder erhält dieselben Programme, immer in der neuesten Version.</li><li>Wählen Sie, welche Symbole auf dem Desktop erscheinen, und platzieren Sie sie auf einem Raster.</li><li>Von den Installationen hinzugefügte, nicht gewünschte Verknüpfungen werden entfernt.</li><li>Kostenlos, ohne Konto und ohne Limit.</li>", "proBtn": "Pro-Installationsprogramm vorbereiten", "proSum": "Pro-Modus: Desktop-Symbole (optional)", "proOn": "Desktop-Symbole auswählen", "proHelp": "Wählen Sie die Programme aus, die ein Desktop-Symbol bekommen sollen, und ziehen Sie die Symbole auf das Raster (oder tippen Sie auf ein Symbol und dann auf ein Feld). Bereits vorhandene Desktop-Symbole bleiben unverändert.", "proPlace": "Symbole an den gewählten Stellen platzieren", "proClean": "Auch andere während der Installation hinzugefügte Verknüpfungen entfernen", "don": "☕ Instalyo unterstützen", "donP": "War Instalyo hilfreich? Sie können das Projekt unterstützen:", "altT": "Kostenlose Alternativen zu kostenpflichtiger Software", "altP": "Ersetzen Sie Photoshop, Office, WinRAR… durch kostenlose Gegenstücke, auf einmal installiert."};
const TR_ES = {"), try again later.": "), inténtalo más tarde.", "None of these apps are on Chocolatey.": "Ninguno de estos programas está en Chocolatey.", "None of these apps are on winget.": "Ninguno de estos programas está en winget.", "Other": "Otra", "This app is already available: look for it in the catalog.": "Este programa ya está disponible: búscalo en el catálogo.", "This e-mail address doesn't look valid.": "Esta dirección de correo no parece válida.", "Copy": "Copiar", "Copy this link:": "Copia este enlace:", "Copied": "Copiado", "Creating…": "Creando…", "Couldn't send, please try again.": "No se pudo enviar, inténtalo de nuevo.", "Couldn't create the installer": "No se pudo crear el instalador", "Enter the official website address, starting with https://": "Indica la dirección del sitio oficial, que empiece por https://", "Enter the app name.": "Indica el nombre del programa.", "Enter your e-mail address: it is required.": "Indica tu dirección de correo: es obligatoria.", "Install": "Instalar", "Sending failed (": "El envío falló (", "Sending isn't available in this view.": "El envío no está disponible en esta vista.", "The catalog is empty for now.": "El catálogo está vacío por ahora.", "The server refused the request (": "El servidor rechazó la solicitud (", "Downloading isn't available in this view.": "La descarga no está disponible en esta vista.", "Suggestions aren't open yet. Come back soon!": "Las solicitudes aún no están abiertas. ¡Vuelve pronto!", "Link copied: send it, it will check the same apps": "Enlace copiado: envíalo y marcará los mismos programas", "My Instalyo selection": "Mi selección Instalyo", "Open the .zip and extract the .exe.": "Abre el .zip y extrae el .exe.", "Advertisement": "Publicidad", "Try again in a moment.": "Inténtalo de nuevo en un momento.", "Official site": "Sitio oficial", "Selected": "Seleccionado", "All": "Todo", "Too many requests right now, try again in a minute.": "Demasiadas solicitudes ahora mismo, inténtalo en un minuto.", "Versions checked on": "Versiones comprobadas el", "Your installer is ready": "Tu instalador está listo", "up to date": "ya actualizado", "waiting": "en espera", "installing…": "en curso…", "en-US": "es-ES", "installed (winget)": "instalado (winget)", "app selected": "programa seleccionado", "app": "programa", "apps selected": "programas seleccionados", "apps": "programas", "result": "resultado"};
const TR_DE = {"), try again later.": "), bitte später erneut versuchen.", "None of these apps are on Chocolatey.": "Keines dieser Programme ist bei Chocolatey.", "None of these apps are on winget.": "Keines dieser Programme ist bei winget.", "Other": "Andere", "This app is already available: look for it in the catalog.": "Dieses Programm ist bereits verfügbar: Suchen Sie es im Katalog.", "This e-mail address doesn't look valid.": "Diese E-Mail-Adresse scheint ungültig zu sein.", "Copy": "Kopieren", "Copy this link:": "Kopieren Sie diesen Link:", "Copied": "Kopiert", "Creating…": "Wird erstellt…", "Couldn't send, please try again.": "Senden fehlgeschlagen, bitte erneut versuchen.", "Couldn't create the installer": "Das Installationsprogramm konnte nicht erstellt werden", "Enter the official website address, starting with https://": "Geben Sie die Adresse der offiziellen Website an, beginnend mit https://", "Enter the app name.": "Geben Sie den Namen des Programms an.", "Enter your e-mail address: it is required.": "Geben Sie Ihre E-Mail-Adresse an: Sie ist erforderlich.", "Install": "Installieren", "Sending failed (": "Senden fehlgeschlagen (", "Sending isn't available in this view.": "Senden ist in dieser Ansicht nicht verfügbar.", "The catalog is empty for now.": "Der Katalog ist vorerst leer.", "The server refused the request (": "Der Server hat die Anfrage abgelehnt (", "Downloading isn't available in this view.": "Herunterladen ist in dieser Ansicht nicht verfügbar.", "Suggestions aren't open yet. Come back soon!": "Vorschläge sind noch nicht geöffnet. Schauen Sie bald wieder vorbei!", "Link copied: send it, it will check the same apps": "Link kopiert: Senden Sie ihn, er wählt dieselben Programme aus", "My Instalyo selection": "Meine Instalyo-Auswahl", "Open the .zip and extract the .exe.": "Öffnen Sie die .zip-Datei und entpacken Sie die .exe.", "Advertisement": "Werbung", "Try again in a moment.": "Versuchen Sie es gleich noch einmal.", "Official site": "Offizielle Website", "Selected": "Ausgewählt", "All": "Alle", "Too many requests right now, try again in a minute.": "Gerade zu viele Anfragen, versuchen Sie es in einer Minute erneut.", "Versions checked on": "Versionen geprüft am", "Your installer is ready": "Ihr Installationsprogramm ist fertig", "up to date": "bereits aktuell", "waiting": "wartet", "installing…": "läuft…", "en-US": "de-DE", "installed (winget)": "installiert (winget)", "app selected": "Programm ausgewählt", "app": "Programm", "apps selected": "Programme ausgewählt", "apps": "Programme", "result": "Ergebnis"};
if (EN_) {
  document.documentElement.lang = LANG;
  const UI = {en:UI_EN, es:UI_ES, de:UI_DE}[LANG];
  const X = (window.INSTALYO_I18N||{})[LANG] || (LANG==="en" ? window.INSTALYO_EN : null) || {};
  (DATA.apps||[]).forEach(a=>{ const k=a.key||a.w||a.ch; if (X.apps && X.apps[k]) a.d = X.apps[k]; });
  (DATA.categories||[]).forEach(c=>{ if (X.categories && X.categories[c.id]) c.name = X.categories[c.id]; });
  (DATA.packs||[]).forEach(p=>{ const t = X.packs && X.packs[p.id]; if (t) { if (t.name) p.name = t.name; if (t.desc) p.desc = t.desc; } });
  if (DATA.theme) { delete DATA.theme.heroTitle; delete DATA.theme.heroText; }
  document.querySelectorAll("[data-i18n]").forEach(el=>{ const v=UI[el.dataset.i18n]; if (v!=null) el.innerHTML = v; });
  document.querySelectorAll("[data-i18n-ph]").forEach(el=>{ const v=UI[el.dataset.i18nPh]; if (v!=null) el.placeholder = v; });
  document.querySelectorAll("[data-i18n-title]").forEach(el=>{ const v=UI[el.dataset.i18nTitle]; if (v!=null) el.title = v; });
  document.title = {en:"Instalyo – install all your Windows apps at once", es:"Instalyo – instala todos tus programas de Windows de una vez", de:"Instalyo – alle Windows-Programme auf einmal installieren"}[LANG];
  { const h = document.getElementById("getT"); if (h && h.firstChild) h.firstChild.textContent = L("Installer ","Install ","Instalar ","Installieren: "); }
  [["allLink","list"],["legalLink","legal"],["privLink","priv"],["termsLink","terms"],["altsLink","alts"]].forEach(([id,k])=>{ const e=document.getElementById(id); if (e) e.setAttribute("href", PATHS[k]); });
  document.querySelectorAll("a[data-alt]").forEach(a=>a.setAttribute("href", PATHS.alt + a.dataset.alt + "/"));
  const md = document.querySelector('meta[name=description]'); if (md) md.content = {en:"Install all your Windows apps at once: check them, download one installer, and each one installs in its latest stable version. Free.",
    es:"Instala todos tus programas de Windows de una vez: márcalos, descarga un solo instalador y cada uno se instala en su última versión estable. Gratis.",
    de:"Alle Windows-Programme auf einmal installieren: auswählen, ein Installationsprogramm laden, jedes Programm in der neuesten stabilen Version. Kostenlos."}[LANG];
}
// changement de langue : la page se recharge en haut (sans ancre ni position de défilement gardée)
{ const sl = document.getElementById("langSel"); if (sl) { sl.value = LANG; sl.addEventListener("change", ()=>{
  const u = new URL(location.href); u.searchParams.set("lang", sl.value); u.hash = "";
  try { sessionStorage.setItem("instalyo.top", "1"); } catch(e){}
  location.href = u.pathname + u.search; }); } }
{ let top = false; try { top = sessionStorage.getItem("instalyo.top") === "1"; sessionStorage.removeItem("instalyo.top"); } catch(e){}
  if (top) { if ("scrollRestoration" in history) history.scrollRestoration = "manual";
    const up = () => window.scrollTo(0, 0); up(); addEventListener("load", up); setTimeout(up, 300); setTimeout(up, 1000); } }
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
const DON = safeUrl(window.INSTALYO_STATIC?.don || "");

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
    return `<button type="button" class="pack${on?" on":""}" data-p="${i}" aria-pressed="${!!on}"><h3>${esc(p.n)}</h3><p>${esc(p.d)} ${nApps(ids.length)}.</p><span class="ic">${ids.slice(0,7).map(id=>av(byId.get(id))).join("")}</span></button>`;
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
const openCats = new Set();
function renderCatalog(){
  if (!loaded) return;
  const nq = norm(q.trim());
  const list = APPS.filter(a=>(cat==="all"||a.cat===cat) && (!nq || norm(a.n+" "+a.d+" "+(a.w||"")+" "+(a.ch||"")).includes(nq)));
  $("qcount").textContent = nq ? `${list.length} ${L("résultat","result","resultado","Ergebnis")}${list.length>1?L("s","s","s","se"):""}` : "";
  if (!list.length){
    $("catalog").innerHTML = L(`<div class="empty">Aucun logiciel trouvé pour « ${esc(q)} ». <a href="#demande" id="askAdd">Proposez-le au catalogue</a></div>`, `<div class="empty">No app found for “${esc(q)}”. <a href="#demande" id="askAdd">Suggest it for the catalog</a></div>`, `<div class="empty">Ningún programa encontrado para «${esc(q)}». <a href="#demande" id="askAdd">Propónlo para el catálogo</a></div>`, `<div class="empty">Kein Programm für „${esc(q)}“ gefunden. <a href="#demande" id="askAdd">Für den Katalog vorschlagen</a></div>`);
    return;
  }
  // téléphone, vue « Tout » sans recherche : 6 logiciels par catégorie (plus ceux cochés), le reste derrière un bouton
  const compact = !nq && cat==="all" && matchMedia("(max-width:700px)").matches;
  $("catalog").innerHTML = CATS.filter(([k])=>list.some(a=>a.cat===k)).map(([k,v])=>{
    const items = list.filter(a=>a.cat===k);
    let shown = items, more = 0;
    if (compact && !openCats.has(k) && items.length > 8) { shown = items.filter((a,i)=>i<6 || sel.has(keyOf(a))); more = items.length - shown.length; }
    return `<div class="cat"><h3>${esc(v)} <small>${items.length}</small></h3><div class="grid">${shown.map(appHtml).join("")}</div>${more ? `<button class="more" type="button" data-more="${esc(k)}">${L(`Voir les ${more} autres`,`Show ${more} more`,`Ver ${more} más`,`${more} weitere anzeigen`)}</button>` : ""}</div>`;
  }).join("") + (UPDATED ? `<p class="sub" style="margin-top:20px;font-size:14px">${L("Versions vérifiées le","Versions checked on","Versiones comprobadas el","Versionen geprüft am")} ${esc(UPDATED)}.</p>` : "");
}
function renderDock(){
  const n = sel.size;
  $("dock").classList.toggle("show", n>0);
  $("dCount").textContent = n;
  $("dLbl").firstChild.textContent = n>1 ? L("logiciels sélectionnés","apps selected","programas seleccionados","Programme ausgewählt") : L("logiciel sélectionné","app selected","programa seleccionado","Programm ausgewählt");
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
  UPDATED = DATA.updated ? new Date(DATA.updated+"T12:00:00").toLocaleDateString(L("fr-FR","en-US","es-ES","de-DE")) : "";
  byId = new Map(APPS.map(a=>[keyOf(a),a]));
  // lien partagé : ?l=id1,id2 coche ces logiciels (prioritaire sur la sélection gardée)
  const shared = (new URLSearchParams(location.search).get("l")||"").split(",").filter(id=>byId.has(id));
  if (shared.length) { shared.forEach(id=>sel.add(id)); { const u = new URL(location.href); if (u.searchParams.get("go")==="1") setTimeout(()=>{ try { openGet(); } catch(e){} }, 400); u.searchParams.delete("l"); u.searchParams.delete("go"); history.replaceState(null,"",u.pathname+u.search+u.hash); } setTimeout(()=>{ toast(L(`${shared.length} logiciel${shared.length>1?"s":""} coché${shared.length>1?"s":""} grâce au lien partagé`, `${shared.length} app${shared.length>1?"s":""} checked from the shared link`, `${nApps(shared.length)} marcado${shared.length>1?"s":""} gracias al enlace compartido`, `${nApps(shared.length)} über den geteilten Link ausgewählt`));; }, 300); }
  else saved.forEach(id=>byId.has(id)&&sel.add(id));
  loaded = true;
  if (!APPS.length) { $("catalog").innerHTML = `<div class="empty">${L("Le catalogue est vide pour le moment.","The catalog is empty for now.")}</div>`; }
  $("stApps").textContent = APPS.length;
  $("stCats").textContent = CATS.length;
  renderDemo(); renderPacks(); renderChips(); renderCatalog(); renderDock();
})();

// ---------- interactions ----------
$("catalog").addEventListener("click", e=>{ const b = e.target.closest("[data-more]"); if (!b) return; openCats.add(b.dataset.more); renderCatalog(); refreshMarks(); });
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
  if (window.instalyoShare) { window.instalyoShare(); return; } // fenêtre de partage (lien, QR code, favori) : extras.js
  try { if (window.INSTALYO_STATIC?.stats) window.goatcounter?.count?.({path:"partage", title:"Lien de sélection partagé", event:true}); } catch(e){}
  window.instalyoTrack?.("share");
  const url = location.origin + location.pathname + "?l=" + [...sel].map(encodeURIComponent).join(",");
  const n = sel.size;
  if (navigator.share && matchMedia("(pointer:coarse)").matches) {
    try { await navigator.share({title:L("Ma sélection Instalyo","My Instalyo selection"), text:L(`${n} logiciel${n>1?"s":""} à installer d'un coup`, `${n} app${n>1?"s":""} to install at once`, `${nApps(n)} para instalar de una vez`, `${nApps(n)} auf einmal installieren`), url}); return; } catch(e){ if (e?.name==="AbortError") return; }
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
  $("getN").textContent = nApps(n);
  const noCh = apps.filter(a=>!a.ch).map(a=>a.n), noW = apps.filter(a=>!a.w).map(a=>a.n);
  const m = mode();
  const miss = m==="choco" ? noCh : m==="winget" ? noW : apps.filter(a=>!a.ch&&!a.w).map(a=>a.n);
  $("modeWarn").textContent = miss.length ? L(`Pas disponible avec cette méthode : ${miss.join(", ")}. Leur page officielle s'ouvrira à la place.`, `Not available with this method: ${miss.join(", ")}. Their official page will open instead.`, `No disponible con este método: ${miss.join(", ")}. Se abrirá su página oficial en su lugar.`, `Mit dieser Methode nicht verfügbar: ${miss.join(", ")}. Stattdessen öffnet sich die offizielle Seite.`) : "";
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

// ---------- mode Pro : icônes du bureau ----------
const DCOLS = 8, DROWS = 5;
const desk = { on:false, want:new Set(), pos:new Map(), pick:null, wanted:false };
function deskFree(){ const used = new Set([...desk.pos.values()].map(p=>p.c+","+p.r));
  for (let c=0;c<DCOLS;c++) for (let r=0;r<DROWS;r++) if (!used.has(c+","+r)) return {c,r};
  return {c:DCOLS-1,r:DROWS-1}; }
function deskSync(){ // garde la grille en phase avec la sélection
  const keys = new Set(chosen().map(keyOf));
  for (const k of [...desk.want]) if (!keys.has(k)) desk.want.delete(k);
  for (const k of [...desk.pos.keys()]) if (!desk.want.has(k)) desk.pos.delete(k);
  for (const k of desk.want) if (!desk.pos.has(k)) desk.pos.set(k, deskFree());
}
function renderDesk(){
  $("proBody").hidden = !desk.on;
  if (!desk.on) return;
  deskSync();
  const list = chosen();
  $("proApps").innerHTML = list.map(a=>`<label><input type="checkbox" data-k="${esc(keyOf(a))}"${desk.want.has(keyOf(a))?" checked":""}>${av(a)}${esc(a.n)}</label>`).join("");
  const at = new Map([...desk.pos].map(([k,p])=>[p.c+","+p.r,k]));
  let h = "";
  for (let r=0;r<DROWS;r++) for (let c=0;c<DCOLS;c++) {
    const k = at.get(c+","+r), a = k && byId.get(k);
    h += `<div class="cell" data-c="${c}" data-r="${r}">${a ? `<div class="tile${desk.pick===k?" sel":""}" draggable="true" data-k="${esc(k)}" title="${esc(a.n)}">${av(a)}<span>${esc(a.n)}</span></div>` : ""}</div>`;
  }
  $("desk").innerHTML = h;
  $("desk").style.opacity = $("proPlace").checked ? "1" : ".45";
}
function deskMove(k, c, r){
  const other = [...desk.pos].find(([kk,p])=>p.c===c && p.r===r && kk!==k);
  const old = desk.pos.get(k);
  if (other && old) desk.pos.set(other[0], old); // échange
  desk.pos.set(k, {c, r});
}
$("proOn").addEventListener("change", ()=>{ desk.on = $("proOn").checked; if (desk.on && !desk.want.size) chosen().forEach(a=>desk.want.add(keyOf(a))); renderDesk(); });
$("proPlace").addEventListener("change", renderDesk);
$("proApps").addEventListener("change", e=>{ const k = e.target.dataset.k; if (!k) return; e.target.checked ? desk.want.add(k) : desk.want.delete(k); renderDesk(); });
let dragKey = null;
$("desk").addEventListener("dragstart", e=>{ const t = e.target.closest(".tile"); if (!t) return; dragKey = t.dataset.k; t.classList.add("drag");
  try { e.dataTransfer.setData("text/plain", dragKey); e.dataTransfer.effectAllowed = "move"; } catch(err){} });
$("desk").addEventListener("dragend", ()=>{ dragKey = null; document.querySelectorAll("#desk .drag,#desk .over").forEach(el=>el.classList.remove("drag","over")); });
$("desk").addEventListener("dragover", e=>{ const c = e.target.closest(".cell"); if (c) { e.preventDefault(); c.classList.add("over"); } });
$("desk").addEventListener("dragleave", e=>{ const c = e.target.closest(".cell"); if (c) c.classList.remove("over"); });
$("desk").addEventListener("drop", e=>{ const c = e.target.closest(".cell"); if (!c) return; e.preventDefault();
  let k = dragKey; try { k = e.dataTransfer.getData("text/plain") || k; } catch(err){}
  if (desk.pos.has(k)) { deskMove(k, +c.dataset.c, +c.dataset.r); desk.pick = null; dragKey = null; renderDesk(); } });
$("desk").addEventListener("click", e=>{ // tactile : toucher une icône, puis une case
  const t = e.target.closest(".tile"), c = e.target.closest(".cell");
  if (t && desk.pick !== t.dataset.k) { desk.pick = t.dataset.k; renderDesk(); return; }
  if (c && desk.pick) { deskMove(desk.pick, +c.dataset.c, +c.dataset.r); desk.pick = null; renderDesk(); }
});
function deskPayload(){
  if (!desk.on) return null;
  deskSync();
  const place = $("proPlace").checked;
  const icons = chosen().filter(a=>desk.want.has(keyOf(a))).map(a=>{ const o = {n:a.n}; const p = desk.pos.get(keyOf(a)); if (place && p) { o.c = p.c; o.r = p.r; o.p = true; } return o; });
  return {icons, clean: $("proClean").checked};
}
$("proGo").addEventListener("click", ()=>{
  desk.wanted = true;
  if (sel.size) openGet(); else { document.getElementById("logiciels").scrollIntoView({behavior:"smooth"}); toast(L("Cochez vos logiciels, puis cliquez sur « Installer » : les options Pro seront ouvertes.","Check your apps, then click “Install”: the Pro options will be open.","Marca tus programas y haz clic en «Instalar»: las opciones Pro estarán abiertas.","Wählen Sie Ihre Programme und klicken Sie auf „Installieren“: Die Pro-Optionen sind dann geöffnet.")); }
});
function openGet(){ if(!sel.size) return; renderGet(); try { window.instalyoOnGet?.(); } catch(e){} if (desk.wanted) { $("proBox").open = true; if (!desk.on) { $("proOn").checked = true; $("proOn").dispatchEvent(new Event("change")); } desk.wanted = false; } renderDesk(); $("get").classList.add("show"); $("getClose").focus(); }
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

// interface pour extras.js (assistant, partage, Mac et Linux)
window.InstalyoAPI = { sel, byId, refreshMarks, openGet, L, LANG, esc, av, keyOf, toast, chosen, nApps, get apps(){ return APPS; } };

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
function showDlg(title, text, steps, ok=true){
  $("dlgT").textContent = title; $("dlgP").textContent = text;
  $("dlgSteps").innerHTML = steps.map(s=>`<li>${esc(s)}</li>`).join("");
  $("dlgDon").hidden = !(ok && DON);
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
    const obj = {v:3, mode: mode(), apps};
    if (LANG !== "fr") obj.lang = LANG;
    const dk = deskPayload(); if (dk && dk.icons.length) obj.desk = dk;
    const payload = new TextEncoder().encode(MARK + JSON.stringify(obj));
    const exe = new Uint8Array(s.length + payload.length); exe.set(s,0); exe.set(payload,s.length);
    const base = fileBase(), n = apps.length;
    // statistiques anonymes (GoatCounter, sans cookie) : un installateur créé, et quels logiciels
    window.instalyoTrack?.("installateur", {nb_logiciels: list.length, logiciels: list.map(a=>a.n).join(", ").slice(0,100)});
    if (window.INSTALYO_STATIC?.stats && window.goatcounter?.count) {
      try { window.goatcounter.count({path:"installateur", title:"Installateur créé", event:true});
        list.forEach(a=>window.goatcounter.count({path:"logiciel/"+keyOf(a), title:a.n, event:true})); } catch(e){}
    }
    const steps = [L("Lancez le fichier et acceptez la demande de droits administrateur.","Run the file and accept the administrator rights prompt.","Ejecuta el archivo y acepta la solicitud de derechos de administrador.","Starten Sie die Datei und bestätigen Sie die Abfrage nach Administratorrechten."),
      L("Laissez la fenêtre tourner jusqu'à « Terminé ».","Let the window run until it says it is done.","Deja la ventana abierta hasta que indique «Terminado».","Lassen Sie das Fenster laufen, bis „Fertig“ erscheint."),
      L("Chaque logiciel est installé ou mis à jour vers sa dernière version stable.","Each app is installed or updated to its latest stable version.","Cada programa se instala o actualiza a su última versión estable.","Jedes Programm wird installiert oder auf die neueste stabile Version aktualisiert."),
      L("Gardez ce fichier : relancez-le plus tard pour mettre à jour tous ces logiciels d'un coup.","Keep this file: run it again later to update all these apps at once.","Guarda este archivo: ejecútalo más tarde para actualizar todos estos programas de una vez.","Behalten Sie diese Datei: Starten Sie sie später erneut, um alle diese Programme auf einmal zu aktualisieren.")];
    if (dk && dk.icons.length) steps.push(L("Mode Pro : les icônes du bureau sont arrangées à la fin de l'installation.","Pro mode: the desktop icons are arranged at the end of the installation.","Modo Pro: los iconos del escritorio se organizan al final de la instalación.","Pro-Modus: Die Desktop-Symbole werden am Ende der Installation angeordnet."));
    if (inClaude) {
      // Dans Claude, un .exe ne peut pas être téléchargé directement : il est livré dans un .zip.
      if (!downloads) throw new Error(L("Le téléchargement n'est pas disponible dans cette vue.","Downloading isn't available in this view."));
      await downloads.save({filename: base + ".zip", data: zipOne(base + ".exe", exe)});
      closeGet();
      showDlg(L("Votre installateur est prêt","Your installer is ready"), L(`${n} logiciel${n>1?"s":""} dans ${base}.zip.`,`${n} app${n>1?"s":""} in ${base}.zip.`,`${nApps(n)} en ${base}.zip.`,`${nApps(n)} in ${base}.zip.`), [L("Ouvrez le .zip et extrayez le .exe.","Open the .zip and extract the .exe."), ...steps]);
    } else {
      const url = URL.createObjectURL(new Blob([exe],{type:"application/octet-stream"}));
      const a = document.createElement("a"); a.href = url; a.download = base + ".exe"; document.body.appendChild(a); a.click(); a.remove();
      setTimeout(()=>URL.revokeObjectURL(url), 30000);
      if (!window.INSTALYO_STATIC) fetch("api/stats/installer",{method:"POST"}).catch(()=>{});
      closeGet();
      showDlg(L("Votre installateur est prêt","Your installer is ready"), L(`${n} logiciel${n>1?"s":""} dans ${base}.exe.`,`${n} app${n>1?"s":""} in ${base}.exe.`,`${nApps(n)} en ${base}.exe.`,`${nApps(n)} in ${base}.exe.`), steps);
    }
  } catch (err) {
    if (err?.code !== "declined") showDlg(L("Impossible de créer l'installateur","Couldn't create the installer"), (err?.message || String(err)), [L("Réessayez dans un instant.","Try again in a moment.")], false);
  } finally { btn.disabled = false; btn.textContent = label; }
});

// ---------- « tout mettre à jour » ----------
$("updAll").addEventListener("click", async ()=>{
  const btn = $("updAll"); btn.disabled = true; const label = btn.innerHTML; btn.textContent = L("Création…","Creating…");
  try {
    const s = await getStub();
    const obj = {v:3, mode:"upgradeall", apps:[]}; if (LANG !== "fr") obj.lang = LANG;
    const payload = new TextEncoder().encode(MARK + JSON.stringify(obj));
    const exe = new Uint8Array(s.length + payload.length); exe.set(s,0); exe.set(payload,s.length);
    const base = L("Instalyo-Tout-mettre-a-jour","Instalyo-Update-everything","Instalyo-Actualizar-todo","Instalyo-Alles-aktualisieren");
    const steps = [L("Lancez le fichier et acceptez la demande de droits administrateur.","Run the file and accept the administrator rights prompt.","Ejecuta el archivo y acepta la solicitud de derechos de administrador.","Starten Sie die Datei und bestätigen Sie die Abfrage nach Administratorrechten."),
      L("Il cherche les mises à jour de tous vos logiciels, puis les installe une par une.","It looks for updates to all your apps, then installs them one by one.","Busca actualizaciones de todos tus programas y las instala una a una.","Es sucht nach Updates für alle Ihre Programme und installiert sie nacheinander."),
      L("Gardez ce fichier : relancez-le de temps en temps pour tout garder à jour.","Keep this file: run it now and then to keep everything up to date.","Guarda este archivo: ejecútalo de vez en cuando para mantener todo al día.","Behalten Sie diese Datei: Starten Sie sie ab und zu, um alles aktuell zu halten.")];
    window.instalyoTrack?.("tout_mettre_a_jour");
    const title = L("Votre fichier « Tout mettre à jour » est prêt","Your “Update everything” file is ready","Tu archivo «Actualizar todo» está listo","Ihre Datei „Alles aktualisieren“ ist fertig");
    if (inClaude) {
      if (!downloads) throw new Error(L("Le téléchargement n'est pas disponible dans cette vue.","Downloading isn't available in this view."));
      await downloads.save({filename: base + ".zip", data: zipOne(base + ".exe", exe)});
      showDlg(title, base + ".zip", [L("Ouvrez le .zip et extrayez le .exe.","Open the .zip and extract the .exe."), ...steps]);
    } else {
      const url = URL.createObjectURL(new Blob([exe],{type:"application/octet-stream"}));
      const a = document.createElement("a"); a.href = url; a.download = base + ".exe"; document.body.appendChild(a); a.click(); a.remove();
      setTimeout(()=>URL.revokeObjectURL(url), 30000);
      showDlg(title, base + ".exe", steps);
    }
  } catch (err) {
    if (err?.code !== "declined") showDlg(L("Impossible de créer l'installateur","Couldn't create the installer"), (err?.message || String(err)), [L("Réessayez dans un instant.","Try again in a moment.")], false);
  } finally { btn.disabled = false; btn.innerHTML = label; }
});

// ---------- dons (lien réglé dans le back-office) ----------
for (const id of ["donLink","dlgDonA"]) { const e = $(id); if (e && DON) e.href = DON; }
if (DON) $("donLink").hidden = false;

// ---------- demandes d'ajout ----------
function checkDup(){
  const v = norm($("rName").value.trim());
  const hit = v.length>1 && APPS.find(a=>norm(a.n)===v || norm(a.n).replace(/\s/g,"")===v.replace(/\s/g,""));
  $("dupNote").className = "note err" + (hit ? " show" : "");
  $("dupNote").textContent = hit ? L(`${hit.n} est déjà dans le catalogue (${catName[hit.cat]||""}).`, `${hit.n} is already in the catalog (${catName[hit.cat]||""}).`, `${hit.n} ya está en el catálogo (${catName[hit.cat]||""}).`, `${hit.n} ist bereits im Katalog (${catName[hit.cat]||""}).`) : "";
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
    note("ok", L(`Merci ! La demande pour « ${name} » a bien été envoyée.`, `Thanks! Your suggestion for “${name}” has been sent.`, `¡Gracias! Tu solicitud para «${name}» se ha enviado.`, `Danke! Ihr Vorschlag für „${name}“ wurde gesendet.`));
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

