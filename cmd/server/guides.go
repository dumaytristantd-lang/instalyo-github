package main

// Pages « guides » : PC neuf par profil, réinstaller Windows, désinstaller proprement,
// nouveautés (historique des versions), Mac et Linux, badge pour les éditeurs.

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

type gBtn struct{ Href, Label string }

type gSection struct {
	ID     string
	H      string
	P      []template.HTML
	Apps   []*seoApp
	Checks []template.HTML
	Pre    []string
	Rows   []gRow
	Btns   []gBtn
}

type gRow struct {
	App       *seoApp
	Mac, Lin  string
	From, To  string
	Date      string
	DateLabel string
}

type gLink struct{ Href, Name, Small string }

type guidePage struct {
	Crumb  string // dernier élément du fil d'Ariane
	Parent *gLink // élément intermédiaire (facultatif)
	H1     string
	Lead   template.HTML
	Btns   []gBtn
	Secs   []gSection
	More   []gLink // autres guides
	Badge  bool    // générateur de badge
	Badges []gLink // liste des logiciels pour le générateur
}

// platform : correspondance Mac (Homebrew) et Linux (Flathub) d'un logiciel (data/platforms.json).
type platform struct {
	Mac   string `json:"mac,omitempty"`   // "c:jeton" (cask) ou "f:jeton" (formule)
	Linux string `json:"linux,omitempty"` // identifiant Flathub
}

func brewCmd(m string) string {
	switch {
	case strings.HasPrefix(m, "c:"):
		return "brew install --cask " + m[2:]
	case strings.HasPrefix(m, "f:"):
		return "brew install " + m[2:]
	}
	return ""
}

func flatpakCmd(id string) string {
	if id == "" {
		return ""
	}
	return "flatpak install -y flathub " + id
}

// chemins des guides dans chaque langue
var guidePath = map[string]map[string]string{
	"fr": {"hub": "guides/", "pc": "guides/pc-neuf/", "reinstall": "guides/reinstaller-windows/", "uninstall": "guides/desinstaller-un-logiciel/", "news": "nouveautes/", "maclinux": "mac-linux/", "badge": "badge/"},
	"en": {"hub": "en/guides/", "pc": "en/guides/new-pc/", "reinstall": "en/guides/reinstall-windows/", "uninstall": "en/guides/uninstall-apps/", "news": "en/whats-new/", "maclinux": "en/mac-linux/", "badge": "en/badge/"},
	"es": {"hub": "es/guias/", "pc": "es/guias/pc-nuevo/", "reinstall": "es/guias/reinstalar-windows/", "uninstall": "es/guias/desinstalar-programas/", "news": "es/novedades/", "maclinux": "es/mac-linux/", "badge": "es/insignia/"},
	"de": {"hub": "de/ratgeber/", "pc": "de/ratgeber/neuer-pc/", "reinstall": "de/ratgeber/windows-neu-installieren/", "uninstall": "de/ratgeber/programme-deinstallieren/", "news": "de/neuigkeiten/", "maclinux": "de/mac-linux/", "badge": "de/abzeichen/"},
}

// ---------- profils « PC neuf » ----------

type pcProfile struct {
	ID       string
	Slug     map[string]string
	Must     []string
	Optional []string
}

var pcProfiles = []pcProfile{
	{"gamer", map[string]string{"fr": "gamer", "en": "gamer", "es": "gamer", "de": "gamer"},
		[]string{"Valve.Steam", "Discord.Discord", "EpicGames.EpicGamesLauncher", "Microsoft.VCRedist.2015+.x64", "Microsoft.VCRedist.2015+.x86", "Microsoft.DirectX", "Guru3D.Afterburner", "Brave.Brave"},
		[]string{"GOG.Galaxy", "Ubisoft.Connect", "ElectronicArts.EADesktop", "Blizzard.BattleNet", "Playnite.Playnite", "Overwolf.CurseForge", "Mojang.MinecraftLauncher", "OBSProject.OBSStudio", "MoonlightGameStreamingProject.Moonlight", "Parsec.Parsec", "TeamSpeakSystems.TeamSpeakClient", "REALiX.HWiNFO"}},
	{"student", map[string]string{"fr": "etudiant", "en": "student", "es": "estudiante", "de": "student"},
		[]string{"Mozilla.Firefox", "TheDocumentFoundation.LibreOffice", "SumatraPDF.SumatraPDF", "Zoom.Zoom", "Anki.Anki", "Obsidian.Obsidian", "7zip.7zip", "VideoLAN.VLC"},
		[]string{"DigitalScholar.Zotero", "Xournal++.Xournal++", "Notion.Notion", "Microsoft.Teams", "Cyanfish.NAPS2", "Bitwarden.Bitwarden", "Google.GoogleDrive", "Joplin.Joplin", "Spotify.Spotify", "Discord.Discord"}},
	{"family", map[string]string{"fr": "famille", "en": "family", "es": "familia", "de": "familie"},
		[]string{"Google.Chrome", "VideoLAN.VLC", "7zip.7zip", "TheDocumentFoundation.LibreOffice", "Adobe.Acrobat.Reader.64-bit", "Bitwarden.Bitwarden", "Malwarebytes.Malwarebytes", "Spotify.Spotify"},
		[]string{"9NKSQGP7F2NH", "Zoom.Zoom", "Google.GoogleDrive", "IrfanSkiljan.IrfanView", "calibre.calibre", "Cyanfish.NAPS2", "AnyDesk.AnyDesk", "Microsoft.OneDrive", "Stremio.Stremio"}},
	{"remote", map[string]string{"fr": "teletravail", "en": "remote-work", "es": "teletrabajo", "de": "homeoffice"},
		[]string{"Microsoft.Teams", "Zoom.Zoom", "SlackTechnologies.Slack", "ONLYOFFICE.DesktopEditors", "Bitwarden.Bitwarden", "ShareX.ShareX", "Microsoft.PowerToys", "Mozilla.Firefox"},
		[]string{"Microsoft.OneDrive", "Dropbox.Dropbox", "Notion.Notion", "Obsidian.Obsidian", "AnyDesk.AnyDesk", "Flameshot.Flameshot", "Ditto.Ditto", "voidtools.Everything", "KeePassXCTeam.KeePassXC", "Proton.ProtonVPN"}},
	{"creator", map[string]string{"fr": "createur", "en": "creator", "es": "creador", "de": "kreative"},
		[]string{"GIMP.GIMP", "KDE.Krita", "Inkscape.Inkscape", "BlenderFoundation.Blender", "darktable.darktable", "OBSProject.OBSStudio", "KDE.Kdenlive", "Audacity.Audacity"},
		[]string{"ArtCraft.ArtCraft", "Upscayl.Upscayl", "Meltytech.Shotcut", "HandBrake.HandBrake", "Figma.Figma", "Canva.Canva", "XnSoft.XnViewMP", "Cockos.REAPER", "LMMS.LMMS", "FreeCAD.FreeCAD"}},
	{"dev", map[string]string{"fr": "developpeur", "en": "developer", "es": "desarrollador", "de": "entwickler"},
		[]string{"Microsoft.VisualStudioCode", "Git.Git", "GitHub.cli", "Python.Python.3.13", "OpenJS.NodeJS.LTS", "Microsoft.WindowsTerminal", "Docker.DockerDesktop", "Microsoft.PowerToys"},
		[]string{"Notepad++.Notepad++", "JetBrains.Toolbox", "Postman.Postman", "DBeaver.DBeaver.Community", "WinSCP.WinSCP", "PuTTY.PuTTY", "Rustlang.Rustup", "GoLang.Go", "OpenAI.Codex", "Anysphere.Cursor", "ZedIndustries.Zed"}},
}

// textes de chaque profil : nom, titre, introduction, conseils
type pcText struct {
	Name, Title, Intro string
	Tips               []string
}

var pcTexts = map[string]map[string]pcText{
	"fr": {
		"gamer":   {"Gamer", "PC gamer neuf : les logiciels à installer", "Les boutiques de jeux, le chat vocal et les composants dont les jeux ont besoin pour démarrer. De quoi jouer dès le premier soir.", []string{"Installez Visual C++ et DirectX avant vos jeux : beaucoup refusent de démarrer sans eux.", "Mettez à jour le pilote de votre carte graphique (NVIDIA, AMD ou Intel) depuis le site du fabricant.", "Gardez l'installateur Instalyo : relancé plus tard, il remet toutes vos boutiques à jour."}},
		"student": {"Étudiant", "PC étudiant : les logiciels gratuits indispensables", "Une suite bureautique, de quoi lire et annoter les PDF, prendre des notes, réviser et suivre les cours à distance. Tout est gratuit.", []string{"LibreOffice ouvre et enregistre les fichiers Word, Excel et PowerPoint.", "Anki aide à réviser avec la répétition espacée : quelques minutes par jour suffisent.", "Zotero crée votre bibliographie automatiquement pour vos mémoires."}},
		"family":  {"Famille", "Ordinateur familial : les logiciels à installer", "L'essentiel pour toute la maison : naviguer, regarder des vidéos, ouvrir les documents, et protéger les comptes et l'ordinateur.", []string{"Un gestionnaire de mots de passe comme Bitwarden évite d'utiliser le même mot de passe partout.", "AnyDesk permet d'aider un proche à distance, avec son accord.", "Créez un compte Windows par personne : chacun garde ses fichiers et ses réglages."}},
		"remote":  {"Télétravail", "Télétravail : les logiciels pour travailler de chez soi", "Visioconférence, messagerie d'équipe, bureautique, captures d'écran et mots de passe : tout ce qu'il faut pour un poste de télétravail.", []string{"Vérifiez avec votre employeur quels outils sont autorisés avant d'installer.", "PowerToys ajoute des raccourcis utiles : disposition des fenêtres, sélecteur de couleur, renommage en masse.", "ShareX fait des captures annotées et des enregistrements d'écran en un raccourci."}},
		"creator": {"Créateur", "Création graphique et vidéo : les logiciels gratuits", "Retouche photo, dessin, vectoriel, 3D, montage vidéo, son et diffusion en direct, avec des logiciels gratuits qui rivalisent avec les payants.", []string{"GIMP remplace Photoshop pour la retouche ; Krita est fait pour le dessin et la peinture.", "Kdenlive et Shotcut montent vos vidéos ; OBS Studio les enregistre et les diffuse.", "Blender couvre la 3D, l'animation et même le montage."}},
		"dev":     {"Développeur", "PC de développeur : les outils à installer", "Éditeur de code, Git, langages, terminal et conteneurs : un poste de développement prêt en une seule installation.", []string{"Configurez Git juste après : git config --global user.name et user.email.", "Windows Terminal et PowerShell 7 remplacent avantageusement l'invite de commandes.", "Docker Desktop demande WSL 2 : Windows vous propose de l'activer au premier lancement."}},
	},
	"en": {
		"gamer":   {"Gamer", "New gaming PC: the apps to install", "Game stores, voice chat and the components games need to start. Everything to play on the very first night.", []string{"Install Visual C++ and DirectX before your games: many won't start without them.", "Update your graphics driver (NVIDIA, AMD or Intel) from the manufacturer's website.", "Keep the Instalyo installer: run it again later to update all your stores."}},
		"student": {"Student", "Student PC: the essential free apps", "An office suite, apps to read and annotate PDFs, take notes, revise and attend online classes. All free.", []string{"LibreOffice opens and saves Word, Excel and PowerPoint files.", "Anki helps you revise with spaced repetition: a few minutes a day is enough.", "Zotero builds your bibliography automatically."}},
		"family":  {"Family", "Family computer: the apps to install", "The essentials for the whole household: browsing, watching videos, opening documents, and protecting accounts and the computer.", []string{"A password manager like Bitwarden avoids using the same password everywhere.", "AnyDesk lets you help a relative remotely, with their consent.", "Create one Windows account per person: everyone keeps their own files and settings."}},
		"remote":  {"Remote work", "Remote work: the apps to work from home", "Video calls, team chat, office apps, screenshots and passwords: everything a home-office PC needs.", []string{"Check with your employer which tools are allowed before installing.", "PowerToys adds handy shortcuts: window layouts, color picker, bulk rename.", "ShareX takes annotated screenshots and screen recordings with one shortcut."}},
		"creator": {"Creator", "Graphic design and video: the free apps", "Photo editing, drawing, vector, 3D, video editing, audio and live streaming, with free apps that rival paid ones.", []string{"GIMP replaces Photoshop for photo editing; Krita is made for drawing and painting.", "Kdenlive and Shotcut edit your videos; OBS Studio records and streams them.", "Blender covers 3D, animation and even video editing."}},
		"dev":     {"Developer", "Developer PC: the tools to install", "Code editor, Git, languages, terminal and containers: a development machine ready in a single install.", []string{"Set up Git right away: git config --global user.name and user.email.", "Windows Terminal and PowerShell 7 are a big upgrade over the old command prompt.", "Docker Desktop needs WSL 2: Windows offers to enable it on first launch."}},
	},
	"es": {
		"gamer":   {"Gamer", "PC gamer nuevo: los programas que instalar", "Las tiendas de juegos, el chat de voz y los componentes que los juegos necesitan para arrancar. Todo para jugar desde la primera noche.", []string{"Instala Visual C++ y DirectX antes que tus juegos: muchos no arrancan sin ellos.", "Actualiza el controlador de tu tarjeta gráfica (NVIDIA, AMD o Intel) desde la web del fabricante.", "Guarda el instalador de Instalyo: si lo vuelves a abrir, actualiza todas tus tiendas."}},
		"student": {"Estudiante", "PC de estudiante: los programas gratuitos imprescindibles", "Una suite ofimática, programas para leer y anotar PDF, tomar apuntes, repasar y seguir clases en línea. Todo gratis.", []string{"LibreOffice abre y guarda archivos de Word, Excel y PowerPoint.", "Anki te ayuda a repasar con repetición espaciada: bastan unos minutos al día.", "Zotero crea tu bibliografía automáticamente."}},
		"family":  {"Familia", "Ordenador familiar: los programas que instalar", "Lo esencial para toda la casa: navegar, ver vídeos, abrir documentos y proteger las cuentas y el ordenador.", []string{"Un gestor de contraseñas como Bitwarden evita usar la misma contraseña en todas partes.", "AnyDesk permite ayudar a un familiar a distancia, con su permiso.", "Crea una cuenta de Windows por persona: cada uno conserva sus archivos y ajustes."}},
		"remote":  {"Teletrabajo", "Teletrabajo: los programas para trabajar desde casa", "Videollamadas, chat de equipo, ofimática, capturas de pantalla y contraseñas: todo lo que necesita un puesto de teletrabajo.", []string{"Consulta con tu empresa qué herramientas están permitidas antes de instalar.", "PowerToys añade atajos útiles: diseño de ventanas, selector de color, renombrado masivo.", "ShareX hace capturas anotadas y grabaciones de pantalla con un atajo."}},
		"creator": {"Creador", "Diseño gráfico y vídeo: los programas gratuitos", "Retoque fotográfico, dibujo, vectorial, 3D, edición de vídeo, audio y directos, con programas gratuitos que compiten con los de pago.", []string{"GIMP sustituye a Photoshop para el retoque; Krita está hecho para dibujar y pintar.", "Kdenlive y Shotcut editan tus vídeos; OBS Studio los graba y los emite.", "Blender cubre el 3D, la animación e incluso la edición de vídeo."}},
		"dev":     {"Desarrollador", "PC de desarrollador: las herramientas que instalar", "Editor de código, Git, lenguajes, terminal y contenedores: un equipo de desarrollo listo en una sola instalación.", []string{"Configura Git enseguida: git config --global user.name y user.email.", "Windows Terminal y PowerShell 7 mejoran mucho el antiguo símbolo del sistema.", "Docker Desktop necesita WSL 2: Windows propone activarlo al primer inicio."}},
	},
	"de": {
		"gamer":   {"Gamer", "Neuer Gaming-PC: diese Programme installieren", "Spiele-Stores, Sprachchat und die Komponenten, die Spiele zum Starten brauchen. Alles, um schon am ersten Abend zu spielen.", []string{"Installieren Sie Visual C++ und DirectX vor Ihren Spielen: Viele starten ohne sie nicht.", "Aktualisieren Sie den Grafiktreiber (NVIDIA, AMD oder Intel) auf der Website des Herstellers.", "Behalten Sie das Instalyo-Installationsprogramm: Erneut gestartet, aktualisiert es alle Ihre Stores."}},
		"student": {"Studium", "PC fürs Studium: die wichtigsten kostenlosen Programme", "Eine Office-Suite, Programme zum Lesen und Kommentieren von PDFs, für Notizen, zum Lernen und für Online-Vorlesungen. Alles kostenlos.", []string{"LibreOffice öffnet und speichert Word-, Excel- und PowerPoint-Dateien.", "Anki hilft beim Lernen mit verteilter Wiederholung: ein paar Minuten am Tag genügen.", "Zotero erstellt Ihr Literaturverzeichnis automatisch."}},
		"family":  {"Familie", "Familien-PC: diese Programme installieren", "Das Wichtigste für den ganzen Haushalt: surfen, Videos ansehen, Dokumente öffnen und Konten und Computer schützen.", []string{"Ein Passwort-Manager wie Bitwarden verhindert, dass überall dasselbe Passwort benutzt wird.", "Mit AnyDesk helfen Sie Angehörigen aus der Ferne, mit deren Einverständnis.", "Legen Sie für jede Person ein eigenes Windows-Konto an: So behält jeder seine Dateien und Einstellungen."}},
		"remote":  {"Homeoffice", "Homeoffice: die Programme fürs Arbeiten von zu Hause", "Videokonferenzen, Team-Chat, Office, Screenshots und Passwörter: alles, was ein Homeoffice-PC braucht.", []string{"Klären Sie vor der Installation mit Ihrem Arbeitgeber, welche Programme erlaubt sind.", "PowerToys bringt nützliche Werkzeuge: Fensterlayouts, Farbwähler, Massen-Umbenennung.", "ShareX erstellt kommentierte Screenshots und Bildschirmaufnahmen per Tastenkürzel."}},
		"creator": {"Kreative", "Grafik und Video: die kostenlosen Programme", "Bildbearbeitung, Zeichnen, Vektorgrafik, 3D, Videoschnitt, Audio und Livestreaming, mit kostenlosen Programmen auf Augenhöhe mit kostenpflichtigen.", []string{"GIMP ersetzt Photoshop für die Bildbearbeitung; Krita ist fürs Zeichnen und Malen gemacht.", "Kdenlive und Shotcut schneiden Ihre Videos; OBS Studio nimmt sie auf und streamt sie.", "Blender deckt 3D, Animation und sogar Videoschnitt ab."}},
		"dev":     {"Entwicklung", "Entwickler-PC: die Werkzeuge zum Installieren", "Code-Editor, Git, Sprachen, Terminal und Container: eine Entwicklungsumgebung mit einer einzigen Installation.", []string{"Richten Sie Git gleich ein: git config --global user.name und user.email.", "Windows Terminal und PowerShell 7 sind ein großer Fortschritt gegenüber der alten Eingabeaufforderung.", "Docker Desktop braucht WSL 2: Windows bietet beim ersten Start an, es zu aktivieren."}},
	},
}

// textes communs des guides
var guideText = map[string]map[string]string{
	"fr": {
		"moreGuides": "Autres guides", "guides": "Guides", "hubT": "Guides Instalyo : installer, réinstaller et entretenir son PC", "hubD": "Guides pratiques pour bien équiper un PC neuf, réinstaller Windows, désinstaller proprement un logiciel et suivre les nouveautés.", "hubH": "Guides", "hubL": "Des guides courts et pratiques pour équiper, réinstaller et entretenir votre PC Windows.",
		"pcName": "PC neuf : quoi installer ?", "pcT": "PC neuf : quels logiciels installer ? Listes par profil", "pcD": "Les logiciels à installer sur un PC neuf selon votre profil : gamer, étudiant, famille, télétravail, créateur ou développeur. Installés d'un coup.", "pcH": "PC neuf : quels logiciels installer ?", "pcL": "Choisissez votre profil : chaque liste rassemble les logiciels indispensables, et des options si vous voulez aller plus loin. Un bouton les coche tous pour les installer en une fois.",
		"must": "Les indispensables", "opt": "En option", "tips": "Nos conseils", "btnMust": "Installer les %d indispensables", "btnAll": "Tout installer (%d logiciels)", "profiles": "Les autres profils",
		"reName": "Réinstaller Windows sans rien perdre", "unName": "Désinstaller un logiciel proprement", "newsName": "Nouveautés", "mlName": "Mac et Linux", "badgeName": "Badge pour les éditeurs",
		"reSmall": "La liste de contrôle avant, pendant et après", "unSmall": "Sans laisser de traces", "newsSmall": "Les dernières versions du catalogue", "mlSmall": "Homebrew et Flatpak", "badgeSmall": "« Disponible sur Instalyo »",
		"newsT": "Nouveautés : les dernières mises à jour des logiciels – %s", "newsD": "Les nouvelles versions des logiciels du catalogue, repérées automatiquement chaque nuit : navigateurs, jeux, bureautique, outils.", "newsH": "Nouveautés", "newsL": "Les nouvelles versions repérées chaque nuit dans le catalogue. Instalyo installe toujours la dernière : relancez votre installateur pour tout mettre à jour.", "newsEmpty": "Le suivi des versions vient de commencer : les prochaines mises à jour apparaîtront ici.", "newsUpd": "Tout mettre à jour", "newsCount": "%d mise(s) à jour",
		"mlT": "Logiciels sur Mac et Linux : commandes Homebrew et Flatpak", "mlD": "Les commandes Homebrew (Mac) et Flatpak (Linux) pour installer plus de 180 logiciels du catalogue Instalyo d'un seul coup.", "mlH": "Sur Mac et Linux", "mlL": "L'installateur Instalyo est fait pour Windows. Sur Mac et Linux, la plupart des logiciels du catalogue s'installent aussi en une commande, avec Homebrew ou Flatpak. Cochez vos logiciels sur l'accueil : la fenêtre « Installer » vous donne la commande toute prête.",
		"mlMac": "Mac : Homebrew", "mlMacP": "Installez d'abord Homebrew, le gestionnaire de paquets de référence sur Mac, en collant cette commande dans le Terminal :", "mlLin": "Linux : Flatpak", "mlLinP": "Flatpak est inclus dans la plupart des distributions (Fedora, Linux Mint, Ubuntu après installation). Ajoutez la source Flathub une fois :", "mlList": "Les logiciels et leurs commandes", "mlBtn": "Choisir mes logiciels",
		"badgeT": "Badge « Disponible sur Instalyo » pour les éditeurs – %s", "badgeD": "Éditeurs de logiciels : ajoutez le badge « Disponible sur Instalyo » à votre site pour que vos utilisateurs installent votre logiciel en un clic.", "badgeH": "Badge « Disponible sur Instalyo »", "badgeL": "Votre logiciel est dans le catalogue ? Ajoutez ce badge à votre site ou à votre page GitHub : un clic, et vos visiteurs l'installent avec Instalyo, dans sa dernière version.", "badgePick": "Votre logiciel", "badgeHtml": "Code HTML", "badgeMd": "Markdown (README GitHub)", "badgeMissing": "Votre logiciel n'y est pas encore ? Proposez-le depuis le formulaire en bas de l'accueil.", "badgeAlt": "Disponible sur Instalyo",
		"unInApp": "Désinstaller %s proprement", "unInApp1": "Ouvrez Paramètres › Applications › Applications installées, cherchez %s, puis « Désinstaller ».", "unInApp2": "Ou en ligne de commande :", "unInApp3": "Pour effacer les fichiers et réglages laissés derrière, voir notre guide",
		"mlInApp": "Sur Mac et Linux",
	},
	"en": {
		"moreGuides": "More guides", "guides": "Guides", "hubT": "Instalyo guides: set up, reinstall and maintain your PC", "hubD": "Practical guides to set up a new PC, reinstall Windows, cleanly uninstall apps and follow what's new.", "hubH": "Guides", "hubL": "Short, practical guides to set up, reinstall and maintain your Windows PC.",
		"pcName": "New PC: what to install?", "pcT": "New PC: which apps to install? Lists by profile", "pcD": "The apps to install on a new PC for your profile: gamer, student, family, remote work, creator or developer. Installed in one go.", "pcH": "New PC: which apps to install?", "pcL": "Pick your profile: each list gathers the essential apps, plus options if you want more. One button checks them all to install them at once.",
		"must": "The essentials", "opt": "Optional", "tips": "Our tips", "btnMust": "Install the %d essentials", "btnAll": "Install everything (%d apps)", "profiles": "Other profiles",
		"reName": "Reinstall Windows without losing anything", "unName": "Cleanly uninstall an app", "newsName": "What's new", "mlName": "Mac and Linux", "badgeName": "Badge for publishers",
		"reSmall": "The checklist before, during and after", "unSmall": "Without leaving traces", "newsSmall": "The latest versions in the catalog", "mlSmall": "Homebrew and Flatpak", "badgeSmall": "\"Available on Instalyo\"",
		"newsT": "What's new: the latest app updates – %s", "newsD": "New versions of the apps in the catalog, spotted automatically every night: browsers, games, office apps, tools.", "newsH": "What's new", "newsL": "New versions spotted every night in the catalog. Instalyo always installs the latest one: run your installer again to update everything.", "newsEmpty": "Version tracking has just started: upcoming updates will show up here.", "newsUpd": "Update everything", "newsCount": "%d update(s)",
		"mlT": "Apps on Mac and Linux: Homebrew and Flatpak commands", "mlD": "The Homebrew (Mac) and Flatpak (Linux) commands to install more than 180 apps from the Instalyo catalog at once.", "mlH": "On Mac and Linux", "mlL": "The Instalyo installer is made for Windows. On Mac and Linux, most apps in the catalog also install with one command, through Homebrew or Flatpak. Check your apps on the home page: the \"Install\" window gives you the ready-made command.",
		"mlMac": "Mac: Homebrew", "mlMacP": "First install Homebrew, the standard package manager on Mac, by pasting this command into Terminal:", "mlLin": "Linux: Flatpak", "mlLinP": "Flatpak comes with most distributions (Fedora, Linux Mint, Ubuntu once installed). Add the Flathub source once:", "mlList": "The apps and their commands", "mlBtn": "Choose my apps",
		"badgeT": "\"Available on Instalyo\" badge for publishers – %s", "badgeD": "Software publishers: add the \"Available on Instalyo\" badge to your website so your users can install your app in one click.", "badgeH": "\"Available on Instalyo\" badge", "badgeL": "Is your app in the catalog? Add this badge to your website or GitHub page: one click and your visitors install it with Instalyo, in its latest version.", "badgePick": "Your app", "badgeHtml": "HTML code", "badgeMd": "Markdown (GitHub README)", "badgeMissing": "Your app isn't there yet? Suggest it with the form at the bottom of the home page.", "badgeAlt": "Available on Instalyo",
		"unInApp": "Cleanly uninstall %s", "unInApp1": "Open Settings › Apps › Installed apps, find %s, then choose \"Uninstall\".", "unInApp2": "Or from the command line:", "unInApp3": "To remove the files and settings left behind, see our guide",
		"mlInApp": "On Mac and Linux",
	},
	"es": {
		"moreGuides": "Más guías", "guides": "Guías", "hubT": "Guías de Instalyo: equipar, reinstalar y mantener tu PC", "hubD": "Guías prácticas para equipar un PC nuevo, reinstalar Windows, desinstalar programas a fondo y seguir las novedades.", "hubH": "Guías", "hubL": "Guías cortas y prácticas para equipar, reinstalar y mantener tu PC con Windows.",
		"pcName": "PC nuevo: ¿qué instalar?", "pcT": "PC nuevo: ¿qué programas instalar? Listas por perfil", "pcD": "Los programas que instalar en un PC nuevo según tu perfil: gamer, estudiante, familia, teletrabajo, creador o desarrollador. De una vez.", "pcH": "PC nuevo: ¿qué programas instalar?", "pcL": "Elige tu perfil: cada lista reúne los programas imprescindibles y opciones si quieres más. Un botón los marca todos para instalarlos de una vez.",
		"must": "Los imprescindibles", "opt": "Opcionales", "tips": "Nuestros consejos", "btnMust": "Instalar los %d imprescindibles", "btnAll": "Instalarlo todo (%d programas)", "profiles": "Otros perfiles",
		"reName": "Reinstalar Windows sin perder nada", "unName": "Desinstalar un programa a fondo", "newsName": "Novedades", "mlName": "Mac y Linux", "badgeName": "Insignia para desarrolladores",
		"reSmall": "La lista de control antes, durante y después", "unSmall": "Sin dejar rastro", "newsSmall": "Las últimas versiones del catálogo", "mlSmall": "Homebrew y Flatpak", "badgeSmall": "«Disponible en Instalyo»",
		"newsT": "Novedades: las últimas actualizaciones de programas – %s", "newsD": "Las nuevas versiones de los programas del catálogo, detectadas automáticamente cada noche: navegadores, juegos, ofimática, utilidades.", "newsH": "Novedades", "newsL": "Las nuevas versiones detectadas cada noche en el catálogo. Instalyo instala siempre la última: vuelve a abrir tu instalador para actualizarlo todo.", "newsEmpty": "El seguimiento de versiones acaba de empezar: las próximas actualizaciones aparecerán aquí.", "newsUpd": "Actualizarlo todo", "newsCount": "%d actualización(es)",
		"mlT": "Programas en Mac y Linux: comandos Homebrew y Flatpak", "mlD": "Los comandos Homebrew (Mac) y Flatpak (Linux) para instalar más de 180 programas del catálogo de Instalyo de una vez.", "mlH": "En Mac y Linux", "mlL": "El instalador de Instalyo está hecho para Windows. En Mac y Linux, la mayoría de los programas del catálogo también se instalan con un comando, mediante Homebrew o Flatpak. Marca tus programas en la portada: la ventana «Instalar» te da el comando listo.",
		"mlMac": "Mac: Homebrew", "mlMacP": "Instala primero Homebrew, el gestor de paquetes de referencia en Mac, pegando este comando en el Terminal:", "mlLin": "Linux: Flatpak", "mlLinP": "Flatpak viene en la mayoría de las distribuciones (Fedora, Linux Mint, Ubuntu tras instalarlo). Añade la fuente Flathub una vez:", "mlList": "Los programas y sus comandos", "mlBtn": "Elegir mis programas",
		"badgeT": "Insignia «Disponible en Instalyo» para desarrolladores – %s", "badgeD": "Desarrolladores: añadid la insignia «Disponible en Instalyo» a vuestra web para que los usuarios instalen vuestro programa en un clic.", "badgeH": "Insignia «Disponible en Instalyo»", "badgeL": "¿Tu programa está en el catálogo? Añade esta insignia a tu web o a tu página de GitHub: con un clic, tus visitantes lo instalan con Instalyo, en su última versión.", "badgePick": "Tu programa", "badgeHtml": "Código HTML", "badgeMd": "Markdown (README de GitHub)", "badgeMissing": "¿Tu programa aún no está? Propónlo con el formulario al final de la portada.", "badgeAlt": "Disponible en Instalyo",
		"unInApp": "Desinstalar %s a fondo", "unInApp1": "Abre Configuración › Aplicaciones › Aplicaciones instaladas, busca %s y elige «Desinstalar».", "unInApp2": "O desde la línea de comandos:", "unInApp3": "Para borrar los archivos y ajustes que quedan, consulta nuestra guía",
		"mlInApp": "En Mac y Linux",
	},
	"de": {
		"moreGuides": "Weitere Ratgeber", "guides": "Ratgeber", "hubT": "Instalyo-Ratgeber: PC einrichten, neu installieren und pflegen", "hubD": "Praktische Ratgeber zum Einrichten eines neuen PCs, zur Neuinstallation von Windows, zum sauberen Deinstallieren und zu den Neuigkeiten.", "hubH": "Ratgeber", "hubL": "Kurze, praktische Ratgeber zum Einrichten, Neuinstallieren und Pflegen Ihres Windows-PCs.",
		"pcName": "Neuer PC: was installieren?", "pcT": "Neuer PC: welche Programme installieren? Listen nach Profil", "pcD": "Die Programme für einen neuen PC je nach Profil: Gamer, Studium, Familie, Homeoffice, Kreative oder Entwicklung. Auf einmal installiert.", "pcH": "Neuer PC: welche Programme installieren?", "pcL": "Wählen Sie Ihr Profil: Jede Liste enthält die wichtigsten Programme und Optionen für mehr. Ein Klick wählt alle aus, um sie auf einmal zu installieren.",
		"must": "Das Wichtigste", "opt": "Optional", "tips": "Unsere Tipps", "btnMust": "Die %d wichtigsten installieren", "btnAll": "Alles installieren (%d Programme)", "profiles": "Andere Profile",
		"reName": "Windows neu installieren, ohne etwas zu verlieren", "unName": "Programme sauber deinstallieren", "newsName": "Neuigkeiten", "mlName": "Mac und Linux", "badgeName": "Abzeichen für Hersteller",
		"reSmall": "Die Checkliste davor, währenddessen und danach", "unSmall": "Ohne Rückstände", "newsSmall": "Die neuesten Versionen im Katalog", "mlSmall": "Homebrew und Flatpak", "badgeSmall": "„Erhältlich bei Instalyo“",
		"newsT": "Neuigkeiten: die neuesten Programm-Updates – %s", "newsD": "Neue Versionen der Programme im Katalog, jede Nacht automatisch erkannt: Browser, Spiele, Office, Werkzeuge.", "newsH": "Neuigkeiten", "newsL": "Jede Nacht erkannte neue Versionen im Katalog. Instalyo installiert immer die neueste: Starten Sie Ihr Installationsprogramm erneut, um alles zu aktualisieren.", "newsEmpty": "Die Versionsverfolgung hat gerade begonnen: Kommende Updates erscheinen hier.", "newsUpd": "Alles aktualisieren", "newsCount": "%d Update(s)",
		"mlT": "Programme auf Mac und Linux: Homebrew- und Flatpak-Befehle", "mlD": "Die Homebrew- (Mac) und Flatpak-Befehle (Linux), um über 180 Programme aus dem Instalyo-Katalog auf einmal zu installieren.", "mlH": "Auf Mac und Linux", "mlL": "Das Instalyo-Installationsprogramm ist für Windows gemacht. Auf Mac und Linux lassen sich die meisten Programme des Katalogs ebenfalls mit einem Befehl installieren, über Homebrew oder Flatpak. Wählen Sie Ihre Programme auf der Startseite: Das Fenster „Installieren“ liefert den fertigen Befehl.",
		"mlMac": "Mac: Homebrew", "mlMacP": "Installieren Sie zuerst Homebrew, den Standard-Paketmanager auf dem Mac, indem Sie diesen Befehl ins Terminal einfügen:", "mlLin": "Linux: Flatpak", "mlLinP": "Flatpak ist in den meisten Distributionen enthalten (Fedora, Linux Mint, Ubuntu nach Installation). Fügen Sie einmal die Quelle Flathub hinzu:", "mlList": "Die Programme und ihre Befehle", "mlBtn": "Meine Programme wählen",
		"badgeT": "Abzeichen „Erhältlich bei Instalyo“ für Hersteller – %s", "badgeD": "Software-Hersteller: Fügen Sie das Abzeichen „Erhältlich bei Instalyo“ zu Ihrer Website hinzu, damit Nutzer Ihr Programm mit einem Klick installieren.", "badgeH": "Abzeichen „Erhältlich bei Instalyo“", "badgeL": "Ist Ihr Programm im Katalog? Fügen Sie dieses Abzeichen zu Ihrer Website oder GitHub-Seite hinzu: Ein Klick, und Ihre Besucher installieren es mit Instalyo, in der neuesten Version.", "badgePick": "Ihr Programm", "badgeHtml": "HTML-Code", "badgeMd": "Markdown (GitHub-README)", "badgeMissing": "Ihr Programm fehlt noch? Schlagen Sie es über das Formular unten auf der Startseite vor.", "badgeAlt": "Erhältlich bei Instalyo",
		"unInApp": "%s sauber deinstallieren", "unInApp1": "Öffnen Sie Einstellungen › Apps › Installierte Apps, suchen Sie %s und wählen Sie „Deinstallieren“.", "unInApp2": "Oder über die Befehlszeile:", "unInApp3": "Um zurückgebliebene Dateien und Einstellungen zu entfernen, siehe unseren Ratgeber",
		"mlInApp": "Auf Mac und Linux",
	},
}

const brewInstall = `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`
const flathubAdd = `flatpak remote-add --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo`

// guideSections : textes des guides « réinstaller » et « désinstaller ».
func reinstallGuide(lang string) (title, desc, h1 string, lead template.HTML, secs []gSection) {
	h := func(s string) template.HTML { return template.HTML(s) }
	hs := func(ss ...string) []template.HTML {
		out := make([]template.HTML, len(ss))
		for i, s := range ss {
			out[i] = h(s)
		}
		return out
	}
	switch lang {
	case "fr":
		return "Réinstaller Windows sans rien perdre : la liste de contrôle", "Sauvegarde, licences, clé USB, installation, pilotes et logiciels : la liste de contrôle pour réinstaller Windows 10 ou 11 sans rien oublier.",
			"Réinstaller Windows sans rien perdre", h("Cochez chaque étape au fur et à mesure : vos cases restent cochées sur cet appareil. Comptez une à deux heures, téléchargements compris."),
			[]gSection{
				{ID: "avant", H: "1. Avant : sauvegarder", Checks: hs(
					"Copiez vos dossiers Documents, Images, Vidéos, Musique, Bureau et Téléchargements sur un disque externe ou dans le cloud.",
					"Synchronisez votre navigateur avec votre compte (Chrome, Firefox, Edge…) pour garder favoris et mots de passe, ou exportez-les.",
					"Notez les clés de licence de vos logiciels payants et désactivez ceux qui sont liés à l'ordinateur (Adobe, jeux, antivirus…).",
					"Vérifiez que Windows est activé avec votre compte Microsoft : Paramètres › Système › Activation.",
					"Sauvegardez ce qui est rangé ailleurs : sauvegardes de jeux hors cloud, profil de messagerie (Thunderbird, Outlook), fichiers de configuration.",
					"Préparez votre liste de logiciels sur Instalyo et gardez le lien (bouton « Partager » › « Mettre en favori »).")},
				{ID: "cle", H: "2. Préparer la clé USB", Checks: hs(
					`Téléchargez l'outil officiel de Microsoft sur <a href="https://www.microsoft.com/software-download/windows11" rel="noopener">microsoft.com/software-download</a> (Windows 11) ou la page Windows 10.`,
					"Branchez une clé USB d'au moins 8 Go (son contenu sera effacé) et créez le support d'installation.",
					"Téléchargez le pilote réseau (Wi-Fi ou Ethernet) de votre PC sur une autre clé si vous avez un doute : sans réseau, rien ne s'installe.")},
				{ID: "pendant", H: "3. Pendant l'installation", Checks: hs(
					"Débranchez les disques de sauvegarde pour ne pas les effacer par erreur.",
					"Démarrez sur la clé USB (touche F12, F11, F8 ou Échap au démarrage, selon le fabricant).",
					"Choisissez « Personnalisé » et ne supprimez que les partitions du disque où se trouve Windows.",
					"Si on vous demande une clé produit et que Windows était déjà activé, cliquez sur « Je n'ai pas de clé de produit » : l'activation se fera toute seule.")},
				{ID: "apres", H: "4. Après : remettre tout en place", Checks: hs(
					"Lancez Windows Update jusqu'à ce qu'il n'y ait plus rien à installer (redémarrez entre deux passages).",
					"Installez le pilote de votre carte graphique depuis le site de NVIDIA, AMD ou Intel.",
					"Lancez votre installateur Instalyo : tous vos logiciels s'installent d'un coup, en dernière version.",
					"Remettez vos fichiers en place, reconnectez votre navigateur et réactivez vos licences.",
					"Créez un point de restauration : Panneau de configuration › Récupération › Configurer la restauration du système.")},
				{ID: "reset", H: "Plus simple : « Réinitialiser ce PC »", P: hs("Windows peut se réinstaller tout seul, sans clé USB : Paramètres › Système › Récupération › Réinitialiser ce PC. Choisissez « Conserver mes fichiers » pour garder vos documents (vos logiciels, eux, seront supprimés : Instalyo les réinstalle en une fois). Faites quand même une sauvegarde avant.")},
			}
	case "es":
		return "Reinstalar Windows sin perder nada: la lista de control", "Copia de seguridad, licencias, memoria USB, instalación, controladores y programas: la lista para reinstalar Windows 10 u 11 sin olvidar nada.",
			"Reinstalar Windows sin perder nada", h("Marca cada paso a medida que avanzas: las casillas quedan marcadas en este dispositivo. Cuenta una o dos horas, descargas incluidas."),
			[]gSection{
				{ID: "avant", H: "1. Antes: hacer una copia de seguridad", Checks: hs(
					"Copia tus carpetas Documentos, Imágenes, Vídeos, Música, Escritorio y Descargas en un disco externo o en la nube.",
					"Sincroniza tu navegador con tu cuenta (Chrome, Firefox, Edge…) para conservar favoritos y contraseñas, o expórtalos.",
					"Apunta las claves de licencia de tus programas de pago y desactiva los que están ligados al equipo (Adobe, juegos, antivirus…).",
					"Comprueba que Windows está activado con tu cuenta de Microsoft: Configuración › Sistema › Activación.",
					"Guarda lo que esté en otros sitios: partidas sin nube, perfil de correo (Thunderbird, Outlook), archivos de configuración.",
					"Prepara tu lista de programas en Instalyo y guarda el enlace (botón «Compartir» › «Guardar en favoritos»).")},
				{ID: "cle", H: "2. Preparar la memoria USB", Checks: hs(
					`Descarga la herramienta oficial de Microsoft en <a href="https://www.microsoft.com/software-download/windows11" rel="noopener">microsoft.com/software-download</a> (Windows 11) o la página de Windows 10.`,
					"Conecta una memoria USB de al menos 8 GB (se borrará) y crea el medio de instalación.",
					"Si tienes dudas, descarga el controlador de red (Wi-Fi o Ethernet) de tu PC en otra memoria: sin red, no se instala nada.")},
				{ID: "pendant", H: "3. Durante la instalación", Checks: hs(
					"Desconecta los discos de copia de seguridad para no borrarlos por error.",
					"Arranca desde la memoria USB (tecla F12, F11, F8 o Esc al encender, según el fabricante).",
					"Elige «Personalizada» y borra solo las particiones del disco donde está Windows.",
					"Si te pide una clave de producto y Windows ya estaba activado, pulsa «No tengo clave de producto»: se activará solo.")},
				{ID: "apres", H: "4. Después: dejarlo todo como antes", Checks: hs(
					"Ejecuta Windows Update hasta que no quede nada por instalar (reinicia entre pasadas).",
					"Instala el controlador de tu tarjeta gráfica desde la web de NVIDIA, AMD o Intel.",
					"Abre tu instalador de Instalyo: todos tus programas se instalan de una vez, en su última versión.",
					"Vuelve a poner tus archivos, conecta tu navegador y reactiva tus licencias.",
					"Crea un punto de restauración: Panel de control › Recuperación › Configurar Restaurar sistema.")},
				{ID: "reset", H: "Más fácil: «Restablecer este PC»", P: hs("Windows puede reinstalarse solo, sin memoria USB: Configuración › Sistema › Recuperación › Restablecer este PC. Elige «Mantener mis archivos» para conservar tus documentos (los programas se eliminarán: Instalyo los reinstala de una vez). Haz una copia de seguridad antes de todos modos.")},
			}
	case "de":
		return "Windows neu installieren ohne Datenverlust: Checkliste", "Sicherung, Lizenzen, USB-Stick, Installation, Treiber und Programme: die Checkliste, um Windows 10 oder 11 neu zu installieren, ohne etwas zu vergessen.",
			"Windows neu installieren, ohne etwas zu verlieren", h("Haken Sie jeden Schritt ab: Die Häkchen bleiben auf diesem Gerät gespeichert. Rechnen Sie mit ein bis zwei Stunden, Downloads inklusive."),
			[]gSection{
				{ID: "avant", H: "1. Vorher: sichern", Checks: hs(
					"Kopieren Sie die Ordner Dokumente, Bilder, Videos, Musik, Desktop und Downloads auf eine externe Festplatte oder in die Cloud.",
					"Synchronisieren Sie Ihren Browser mit Ihrem Konto (Chrome, Firefox, Edge…), um Lesezeichen und Passwörter zu behalten, oder exportieren Sie sie.",
					"Notieren Sie die Lizenzschlüssel Ihrer Kaufprogramme und deaktivieren Sie die, die an den Rechner gebunden sind (Adobe, Spiele, Virenschutz…).",
					"Prüfen Sie, ob Windows mit Ihrem Microsoft-Konto aktiviert ist: Einstellungen › System › Aktivierung.",
					"Sichern Sie, was woanders liegt: Spielstände ohne Cloud, E-Mail-Profil (Thunderbird, Outlook), Konfigurationsdateien.",
					"Stellen Sie Ihre Programmliste auf Instalyo zusammen und behalten Sie den Link (Schaltfläche „Teilen“ › „Als Lesezeichen“).")},
				{ID: "cle", H: "2. Den USB-Stick vorbereiten", Checks: hs(
					`Laden Sie das offizielle Microsoft-Tool von <a href="https://www.microsoft.com/software-download/windows11" rel="noopener">microsoft.com/software-download</a> (Windows 11) oder der Windows-10-Seite herunter.`,
					"Stecken Sie einen USB-Stick mit mindestens 8 GB ein (er wird gelöscht) und erstellen Sie das Installationsmedium.",
					"Laden Sie im Zweifel den Netzwerktreiber (WLAN oder Ethernet) Ihres PCs auf einen anderen Stick: Ohne Netzwerk wird nichts installiert.")},
				{ID: "pendant", H: "3. Während der Installation", Checks: hs(
					"Trennen Sie Sicherungsfestplatten, damit sie nicht versehentlich gelöscht werden.",
					"Starten Sie vom USB-Stick (je nach Hersteller F12, F11, F8 oder Esc beim Einschalten).",
					"Wählen Sie „Benutzerdefiniert“ und löschen Sie nur die Partitionen der Festplatte, auf der Windows liegt.",
					"Fragt Windows nach einem Produktschlüssel und war es schon aktiviert, klicken Sie auf „Ich habe keinen Produktschlüssel“: Die Aktivierung erfolgt automatisch.")},
				{ID: "apres", H: "4. Danach: alles wieder einrichten", Checks: hs(
					"Führen Sie Windows Update aus, bis nichts mehr zu installieren ist (zwischendurch neu starten).",
					"Installieren Sie den Grafiktreiber von der Website von NVIDIA, AMD oder Intel.",
					"Starten Sie Ihr Instalyo-Installationsprogramm: Alle Programme werden auf einmal installiert, in der neuesten Version.",
					"Spielen Sie Ihre Dateien zurück, melden Sie den Browser an und aktivieren Sie Ihre Lizenzen.",
					"Legen Sie einen Wiederherstellungspunkt an: Systemsteuerung › Wiederherstellung › Systemwiederherstellung konfigurieren.")},
				{ID: "reset", H: "Einfacher: „Diesen PC zurücksetzen“", P: hs("Windows kann sich ohne USB-Stick selbst neu installieren: Einstellungen › System › Wiederherstellung › PC zurücksetzen. Wählen Sie „Eigene Dateien beibehalten“, um Ihre Dokumente zu behalten (die Programme werden entfernt: Instalyo installiert sie auf einmal neu). Machen Sie trotzdem vorher eine Sicherung.")},
			}
	}
	return "Reinstall Windows without losing anything: the checklist", "Backup, licenses, USB drive, installation, drivers and apps: the checklist to reinstall Windows 10 or 11 without forgetting anything.",
		"Reinstall Windows without losing anything", h("Tick each step as you go: your boxes stay ticked on this device. Allow one to two hours, downloads included."),
		[]gSection{
			{ID: "avant", H: "1. Before: back up", Checks: hs(
				"Copy your Documents, Pictures, Videos, Music, Desktop and Downloads folders to an external drive or the cloud.",
				"Sync your browser with your account (Chrome, Firefox, Edge…) to keep bookmarks and passwords, or export them.",
				"Write down the license keys of your paid apps and deactivate those tied to the computer (Adobe, games, antivirus…).",
				"Check that Windows is activated with your Microsoft account: Settings › System › Activation.",
				"Back up what lives elsewhere: game saves without cloud sync, mail profile (Thunderbird, Outlook), configuration files.",
				"Prepare your app list on Instalyo and keep the link (\"Share\" button › \"Bookmark it\").")},
			{ID: "cle", H: "2. Prepare the USB drive", Checks: hs(
				`Download Microsoft's official tool from <a href="https://www.microsoft.com/software-download/windows11" rel="noopener">microsoft.com/software-download</a> (Windows 11) or the Windows 10 page.`,
				"Plug in a USB drive of at least 8 GB (it will be erased) and create the installation media.",
				"If in doubt, download your PC's network driver (Wi-Fi or Ethernet) to another drive: without a network, nothing installs.")},
			{ID: "pendant", H: "3. During installation", Checks: hs(
				"Unplug your backup drives so you don't erase them by mistake.",
				"Boot from the USB drive (F12, F11, F8 or Esc at startup, depending on the manufacturer).",
				"Choose \"Custom\" and delete only the partitions of the drive where Windows is.",
				"If asked for a product key and Windows was already activated, click \"I don't have a product key\": activation happens automatically.")},
			{ID: "apres", H: "4. After: put everything back", Checks: hs(
				"Run Windows Update until there's nothing left to install (restart between passes).",
				"Install your graphics driver from the NVIDIA, AMD or Intel website.",
				"Run your Instalyo installer: all your apps install at once, in their latest version.",
				"Restore your files, sign back into your browser and reactivate your licenses.",
				"Create a restore point: Control Panel › Recovery › Configure System Restore.")},
			{ID: "reset", H: "Simpler: \"Reset this PC\"", P: hs("Windows can reinstall itself without a USB drive: Settings › System › Recovery › Reset this PC. Choose \"Keep my files\" to keep your documents (your apps will be removed: Instalyo reinstalls them in one go). Back up first anyway.")},
		}
}

func uninstallGuide(lang string) (title, desc, h1 string, lead template.HTML, secs []gSection) {
	h := func(s string) template.HTML { return template.HTML(s) }
	switch lang {
	case "fr":
		return "Désinstaller un logiciel proprement sur Windows", "Comment désinstaller complètement un logiciel sur Windows 10 et 11 : Paramètres, winget, puis nettoyage des fichiers et du registre laissés derrière.",
			"Désinstaller un logiciel proprement", h("La désinstallation classique laisse souvent des dossiers, des réglages et des entrées dans le registre. Voici comment tout retirer, du plus simple au plus complet."),
			[]gSection{
				{H: "1. Depuis les Paramètres de Windows", P: []template.HTML{h("Ouvrez <b>Paramètres › Applications › Applications installées</b>, cherchez le logiciel, cliquez sur <b>…</b> puis <b>Désinstaller</b>. C'est la méthode à essayer en premier.")}},
				{H: "2. En ligne de commande avec winget", P: []template.HTML{h("Dans le Terminal (clic droit sur le bouton Démarrer), cherchez puis désinstallez le logiciel. Chaque page logiciel d'Instalyo donne la commande exacte.")}, Pre: []string{"winget list", "winget uninstall --id Mozilla.Firefox -e"}},
				{H: "3. Retirer ce qui reste", P: []template.HTML{h("Ces outils gratuits repèrent les dossiers et les entrées de registre laissés derrière, et les suppriment après votre accord. Créez un point de restauration avant un gros nettoyage.")}},
				{H: "4. Les cas difficiles", P: []template.HTML{h("<b>Antivirus</b> : utilisez l'outil de suppression de l'éditeur (Norton Remove and Reinstall, ESET Uninstaller, McAfee MCPR…). <b>Logiciel qui refuse de partir</b> : redémarrez, réessayez, puis passez par Bulk Crap Uninstaller qui force la désinstallation. <b>Applications du Microsoft Store</b> : clic droit dans le menu Démarrer › Désinstaller.")}},
			}
	case "es":
		return "Desinstalar un programa a fondo en Windows", "Cómo desinstalar por completo un programa en Windows 10 y 11: Configuración, winget y limpieza de los archivos y del registro que quedan.",
			"Desinstalar un programa a fondo", h("La desinstalación normal suele dejar carpetas, ajustes y entradas en el registro. Así se elimina todo, de lo más sencillo a lo más completo."),
			[]gSection{
				{H: "1. Desde la Configuración de Windows", P: []template.HTML{h("Abre <b>Configuración › Aplicaciones › Aplicaciones instaladas</b>, busca el programa, pulsa <b>…</b> y luego <b>Desinstalar</b>. Es lo primero que hay que probar.")}},
				{H: "2. Con winget en la línea de comandos", P: []template.HTML{h("En el Terminal (clic derecho en el botón Inicio), busca y desinstala el programa. Cada página de programa de Instalyo da el comando exacto.")}, Pre: []string{"winget list", "winget uninstall --id Mozilla.Firefox -e"}},
				{H: "3. Eliminar lo que queda", P: []template.HTML{h("Estas herramientas gratuitas detectan las carpetas y entradas del registro que quedan, y las borran con tu permiso. Crea un punto de restauración antes de una limpieza grande.")}},
				{H: "4. Los casos difíciles", P: []template.HTML{h("<b>Antivirus</b>: usa la herramienta de eliminación del fabricante (Norton Remove and Reinstall, ESET Uninstaller, McAfee MCPR…). <b>Programa que no se va</b>: reinicia, vuelve a intentarlo y usa Bulk Crap Uninstaller, que fuerza la desinstalación. <b>Aplicaciones de Microsoft Store</b>: clic derecho en el menú Inicio › Desinstalar.")}},
			}
	case "de":
		return "Programme unter Windows sauber deinstallieren", "So deinstallieren Sie ein Programm unter Windows 10 und 11 vollständig: Einstellungen, winget und Bereinigung zurückgebliebener Dateien und Registry-Einträge.",
			"Programme sauber deinstallieren", h("Die normale Deinstallation hinterlässt oft Ordner, Einstellungen und Registry-Einträge. So entfernen Sie alles, vom Einfachsten bis zum Gründlichsten."),
			[]gSection{
				{H: "1. Über die Windows-Einstellungen", P: []template.HTML{h("Öffnen Sie <b>Einstellungen › Apps › Installierte Apps</b>, suchen Sie das Programm, klicken Sie auf <b>…</b> und dann auf <b>Deinstallieren</b>. Das sollten Sie zuerst versuchen.")}},
				{H: "2. Per Befehlszeile mit winget", P: []template.HTML{h("Suchen und deinstallieren Sie das Programm im Terminal (Rechtsklick auf die Start-Schaltfläche). Jede Programmseite von Instalyo nennt den genauen Befehl.")}, Pre: []string{"winget list", "winget uninstall --id Mozilla.Firefox -e"}},
				{H: "3. Reste entfernen", P: []template.HTML{h("Diese kostenlosen Werkzeuge finden zurückgebliebene Ordner und Registry-Einträge und löschen sie nach Ihrer Zustimmung. Legen Sie vor einer großen Bereinigung einen Wiederherstellungspunkt an.")}},
				{H: "4. Schwierige Fälle", P: []template.HTML{h("<b>Virenschutz</b>: Nutzen Sie das Entfernungstool des Herstellers (Norton Remove and Reinstall, ESET Uninstaller, McAfee MCPR…). <b>Programm, das sich nicht entfernen lässt</b>: neu starten, erneut versuchen, dann Bulk Crap Uninstaller, das die Deinstallation erzwingt. <b>Microsoft-Store-Apps</b>: Rechtsklick im Startmenü › Deinstallieren.")}},
			}
	}
	return "Cleanly uninstall an app on Windows, without traces", "How to completely uninstall an app on Windows 10 and 11: Settings, winget, then cleaning up the files and registry entries left behind.",
		"Cleanly uninstall an app", h("A regular uninstall often leaves folders, settings and registry entries behind. Here's how to remove everything, from the simplest to the most thorough."),
		[]gSection{
			{H: "1. From Windows Settings", P: []template.HTML{h("Open <b>Settings › Apps › Installed apps</b>, find the app, click <b>…</b> then <b>Uninstall</b>. Try this first.")}},
			{H: "2. From the command line with winget", P: []template.HTML{h("In Terminal (right-click the Start button), find and uninstall the app. Every app page on Instalyo gives the exact command.")}, Pre: []string{"winget list", "winget uninstall --id Mozilla.Firefox -e"}},
			{H: "3. Remove what's left", P: []template.HTML{h("These free tools find the folders and registry entries left behind, and delete them once you agree. Create a restore point before a big cleanup.")}},
			{H: "4. Tricky cases", P: []template.HTML{h("<b>Antivirus</b>: use the publisher's removal tool (Norton Remove and Reinstall, ESET Uninstaller, McAfee MCPR…). <b>An app that won't go</b>: restart, try again, then use Bulk Crap Uninstaller, which forces the uninstall. <b>Microsoft Store apps</b>: right-click in the Start menu › Uninstall.")}},
		}
}

// writeGuides écrit les guides d'une langue. page et render sont ceux de writeSEO.
func writeGuides(lang string, T map[string]string, apps []*seoApp, byKey map[string]*seoApp,
	plat map[string]platform, hist []histEntry, name string, homeOf func(seoPage) string,
	page func(title, desc string, relOf func(l string) string) seoPage, render func(tname, rel string, data seoPage) error) error {
	G := guideText[lang]
	GP := guidePath[lang]
	withName := func(t string) string {
		if len([]rune(t))+3+len([]rune(name)) > 65 {
			return t
		}
		return t + " – " + name
	}
	same := func(kind, suffix string) func(string) string {
		return func(l string) string { return guidePath[l][kind] + suffix }
	}
	pick := func(keys []string) []*seoApp {
		var out []*seoApp
		for _, k := range keys {
			if a := byKey[k]; a != nil {
				out = append(out, a)
			}
		}
		return out
	}
	keysOf := func(list []*seoApp) []string {
		k := make([]string, len(list))
		for i, a := range list {
			k[i] = a.Key
		}
		return k
	}
	// liens vers tous les guides (pour le bas de page et la page d'accueil des guides)
	all := func(root string) []gLink {
		return []gLink{
			{root + GP["pc"], G["pcName"], ""},
			{root + GP["reinstall"], G["reName"], G["reSmall"]},
			{root + GP["uninstall"], G["unName"], G["unSmall"]},
			{root + GP["news"], G["newsName"], G["newsSmall"]},
			{root + GP["maclinux"], G["mlName"], G["mlSmall"]},
			{root + GP["badge"], G["badgeName"], G["badgeSmall"]},
		}
	}
	others := func(root, self string) []gLink {
		var out []gLink
		for _, l := range all(root) {
			if l.Href != root+self {
				out = append(out, l)
			}
		}
		return out
	}

	// 1. profils PC neuf
	texts := pcTexts[lang]
	var profLinks func(root, self string) []gLink = func(root, self string) []gLink {
		var out []gLink
		for _, p := range pcProfiles {
			if p.ID == self {
				continue
			}
			out = append(out, gLink{root + GP["pc"] + p.Slug[lang] + "/", texts[p.ID].Name, texts[p.ID].Title})
		}
		return out
	}
	for _, p := range pcProfiles {
		tx := texts[p.ID]
		must, opt := pick(p.Must), pick(p.Optional)
		if len(must) == 0 {
			continue
		}
		id := p.ID
		pg := page(withName(tx.Title), clipText(tx.Intro, 158), func(l string) string {
			for _, q := range pcProfiles {
				if q.ID == id {
					return guidePath[l]["pc"] + q.Slug[l] + "/"
				}
			}
			return ""
		})
		home := homeOf(pg)
		g := &guidePage{H1: tx.Title, Lead: template.HTML(template.HTMLEscapeString(tx.Intro)), Crumb: tx.Name,
			Parent: &gLink{Href: pg.Root + GP["pc"], Name: G["pcName"]},
			Btns:   []gBtn{{installURL(home, keysOf(must)), fmt.Sprintf(G["btnMust"], len(must))}, {installURL(home, append(keysOf(must), keysOf(opt)...)), fmt.Sprintf(G["btnAll"], len(must)+len(opt))}}}
		g.Secs = append(g.Secs, gSection{H: G["must"], Apps: must})
		if len(opt) > 0 {
			g.Secs = append(g.Secs, gSection{H: G["opt"], Apps: opt})
		}
		var tips []template.HTML
		for _, t := range tx.Tips {
			tips = append(tips, template.HTML(template.HTMLEscapeString(t)))
		}
		g.Secs = append(g.Secs, gSection{H: G["tips"], P: tips})
		g.More = profLinks(pg.Root, p.ID)
		pg.Guide = g
		if err := render("guide", GP["pc"]+p.Slug[lang]+"/", pg); err != nil {
			return err
		}
	}
	{
		pg := page(withName(G["pcT"]), G["pcD"], same("pc", ""))
		g := &guidePage{H1: G["pcH"], Lead: template.HTML(template.HTMLEscapeString(G["pcL"])), Crumb: G["pcName"]}
		home := homeOf(pg)
		for _, p := range pcProfiles {
			tx := texts[p.ID]
			must := pick(p.Must)
			if len(must) == 0 {
				continue
			}
			g.Secs = append(g.Secs, gSection{H: tx.Name, P: []template.HTML{template.HTML(template.HTMLEscapeString(tx.Intro))}, Apps: must,
				Btns: []gBtn{{pg.Root + GP["pc"] + p.Slug[lang] + "/", tx.Title + " →"}, {installURL(home, keysOf(must)), fmt.Sprintf(G["btnMust"], len(must))}}})
		}
		g.More = others(pg.Root, GP["pc"])
		pg.Guide = g
		if err := render("guide", GP["pc"], pg); err != nil {
			return err
		}
	}

	// 2. réinstaller Windows (liste de contrôle)
	{
		title, desc, h1, lead, secs := reinstallGuide(lang)
		pg := page(withName(title), desc, same("reinstall", ""))
		pg.Script = "guide.js"
		g := &guidePage{H1: h1, Lead: lead, Crumb: G["reName"], Secs: secs, Btns: []gBtn{{homeOf(pg), T["choose"]}}}
		g.More = others(pg.Root, GP["reinstall"])
		pg.Guide = g
		if err := render("guide", GP["reinstall"], pg); err != nil {
			return err
		}
	}

	// 3. désinstaller proprement
	{
		title, desc, h1, lead, secs := uninstallGuide(lang)
		pg := page(withName(title), desc, same("uninstall", ""))
		if len(secs) > 2 {
			secs[2].Apps = pick([]string{"RevoUninstaller.RevoUninstaller", "Klocman.BulkCrapUninstaller", "BleachBit.BleachBit"})
		}
		g := &guidePage{H1: h1, Lead: lead, Crumb: G["unName"], Secs: secs}
		g.More = others(pg.Root, GP["uninstall"])
		pg.Guide = g
		if err := render("guide", GP["uninstall"], pg); err != nil {
			return err
		}
	}

	// 4. nouveautés
	{
		pg := page(fmt.Sprintf(G["newsT"], name), G["newsD"], same("news", ""))
		g := &guidePage{H1: G["newsH"], Lead: template.HTML(template.HTMLEscapeString(G["newsL"])), Crumb: G["newsName"],
			Btns: []gBtn{{homeOf(pg) + "#maj", G["newsUpd"]}}}
		byDate := map[string][]gRow{}
		var dates []string
		shown := map[string]bool{}
		for _, e := range hist {
			a := byKey[e.Key]
			if a == nil || len(e.Date) != 10 || shown[e.Key+"\x00"+e.To] {
				continue
			}
			shown[e.Key+"\x00"+e.To] = true
			if _, ok := byDate[e.Date]; !ok {
				dates = append(dates, e.Date)
			}
			byDate[e.Date] = append(byDate[e.Date], gRow{App: a, From: e.From, To: e.To})
		}
		sort.Sort(sort.Reverse(sort.StringSlice(dates)))
		if len(dates) > 30 {
			dates = dates[:30]
		}
		for _, d := range dates {
			rows := byDate[d]
			sort.SliceStable(rows, func(i, j int) bool { return strings.ToLower(rows[i].App.N) < strings.ToLower(rows[j].App.N) })
			g.Secs = append(g.Secs, gSection{H: fmtDate(lang, d) + " · " + fmt.Sprintf(G["newsCount"], len(rows)), Rows: rows})
		}
		if len(g.Secs) == 0 {
			g.Secs = []gSection{{P: []template.HTML{template.HTML(template.HTMLEscapeString(G["newsEmpty"]))}}}
		}
		g.More = others(pg.Root, GP["news"])
		pg.Guide = g
		if err := render("guide", GP["news"], pg); err != nil {
			return err
		}
	}

	// 5. Mac et Linux
	{
		pg := page(withName(G["mlT"]), G["mlD"], same("maclinux", ""))
		pg.Script = "guide.js"
		g := &guidePage{H1: G["mlH"], Lead: template.HTML(template.HTMLEscapeString(G["mlL"])), Crumb: G["mlName"], Btns: []gBtn{{homeOf(pg), G["mlBtn"]}}}
		g.Secs = append(g.Secs,
			gSection{H: G["mlMac"], P: []template.HTML{template.HTML(template.HTMLEscapeString(G["mlMacP"]))}, Pre: []string{brewInstall}},
			gSection{H: G["mlLin"], P: []template.HTML{template.HTML(template.HTMLEscapeString(G["mlLinP"]))}, Pre: []string{flathubAdd}})
		var rows []gRow
		for _, a := range apps {
			pl := plat[a.Key]
			if pl.Mac == "" && pl.Linux == "" {
				continue
			}
			rows = append(rows, gRow{App: a, Mac: brewCmd(pl.Mac), Lin: flatpakCmd(pl.Linux)})
		}
		sort.SliceStable(rows, func(i, j int) bool { return strings.ToLower(rows[i].App.N) < strings.ToLower(rows[j].App.N) })
		g.Secs = append(g.Secs, gSection{ID: "liste", H: G["mlList"] + " (" + itoa(len(rows)) + ")", Rows: rows})
		g.More = others(pg.Root, GP["maclinux"])
		pg.Guide = g
		pg.Platforms = true
		if err := render("guide", GP["maclinux"], pg); err != nil {
			return err
		}
	}

	// 6. badge pour les éditeurs
	{
		pg := page(fmt.Sprintf(G["badgeT"], name), G["badgeD"], same("badge", ""))
		pg.Script = "guide.js"
		g := &guidePage{H1: G["badgeH"], Lead: template.HTML(template.HTMLEscapeString(G["badgeL"])), Crumb: G["badgeName"], Badge: true}
		for _, a := range apps {
			g.Badges = append(g.Badges, gLink{Href: seoPath[lang]["app"] + a.Slug + "/", Name: a.N})
		}
		sort.SliceStable(g.Badges, func(i, j int) bool { return strings.ToLower(g.Badges[i].Name) < strings.ToLower(g.Badges[j].Name) })
		g.More = others(pg.Root, GP["badge"])
		pg.Guide = g
		if err := render("guide", GP["badge"], pg); err != nil {
			return err
		}
	}

	// 7. page d'accueil des guides
	{
		pg := page(G["hubT"], G["hubD"], same("hub", ""))
		g := &guidePage{H1: G["hubH"], Lead: template.HTML(template.HTMLEscapeString(G["hubL"])), Crumb: G["guides"]}
		g.More = all(pg.Root)
		for _, p := range pcProfiles {
			g.More = append(g.More, gLink{pg.Root + GP["pc"] + p.Slug[lang] + "/", texts[p.ID].Name, texts[p.ID].Title})
		}
		pg.Guide = g
		pg.Hub = true
		if err := render("guide", GP["hub"], pg); err != nil {
			return err
		}
	}
	return nil
}

func fmtDate(lang, d string) string {
	if len(d) != 10 {
		return d
	}
	y, m, dd := d[0:4], d[5:7], d[8:10]
	switch lang {
	case "fr", "es":
		return dd + "/" + m + "/" + y
	case "de":
		return dd + "." + m + "." + y
	}
	return d
}

const seoGuideTpl = `{{template "head" .}}{{$t := .T}}{{$r := .Root}}{{$ap := index .T "appPath"}}{{with .Guide}}
<p class="crumb"><a href="{{$.Home}}">{{index $t "home"}}</a> › {{if not $.Hub}}<a href="{{$r}}{{index $t "hubPath"}}">{{index $t "guides"}}</a> › {{end}}{{with .Parent}}<a href="{{.Href}}">{{.Name}}</a> › {{end}}{{.Crumb}}</p>
<h1>{{.H1}}</h1>
<p class="lead">{{.Lead}}</p>
{{if .Btns}}<div class="row">{{range $i, $b := .Btns}}<a class="btn{{if $i}} g{{end}}" href="{{$b.Href}}">{{$b.Label}}</a>{{end}}</div>{{end}}
{{range .Secs}}<section class="gs"{{if .ID}} id="{{.ID}}"{{end}}>{{if .H}}<h2>{{.H}}</h2>{{end}}
{{range .P}}<p>{{.}}</p>{{end}}
{{range .Pre}}<pre class="cp">{{.}}</pre>{{end}}
{{if .Checks}}<ul class="check">{{range $i, $c := .Checks}}<li><label><input type="checkbox"><span>{{$c}}</span></label></li>{{end}}</ul>{{end}}
{{if .Apps}}<div class="grid">{{range .Apps}}{{template "card" (dict "A" . "R" $r "P" $ap)}}{{end}}</div>{{end}}
{{if .Rows}}<div class="rows">{{range .Rows}}<div class="rw"><a href="{{$r}}{{$ap}}{{.App.Slug}}/">{{template "av" (dict "A" .App "S" true "R" $r)}}<b>{{.App.N}}</b></a>{{if .To}}<span class="vv">{{if .From}}<s>{{.From}}</s> → {{end}}<b>{{.To}}</b></span>{{end}}{{if .Mac}}<code>{{.Mac}}</code>{{end}}{{if .Lin}}<code>{{.Lin}}</code>{{end}}</div>{{end}}</div>{{end}}
{{if .Btns}}<div class="row">{{range $i, $b := .Btns}}<a class="btn{{if $i}} g{{end}}" href="{{$b.Href}}">{{$b.Label}}</a>{{end}}</div>{{end}}
</section>{{end}}
{{if .Badge}}<section class="gs badge" id="badge" data-base="{{$.Canonical}}" data-root="{{$r}}">
<p><img id="bImg" src="{{$r}}badge-{{$.Lang}}.svg" alt="{{index $t "badgeAlt"}}" width="200" height="56"></p>
<label class="pick">{{index $t "badgePick"}} <select id="bApp">{{range .Badges}}<option value="{{.Href}}">{{.Name}}</option>{{end}}</select></label>
<p class="lbl">{{index $t "badgeHtml"}}</p><pre class="cp" id="bHtml"></pre>
<p class="lbl">{{index $t "badgeMd"}}</p><pre class="cp" id="bMd"></pre>
<p style="color:var(--soft)">{{index $t "badgeMissing"}}</p></section>{{end}}
{{if .More}}<h2>{{if $.Hub}}{{index $t "guides"}}{{else}}{{index $t "moreGuides"}}{{end}}</h2><div class="grid">{{range .More}}<a href="{{.Href}}"><span>{{.Name}}{{if .Small}}<small>{{.Small}}</small>{{end}}</span></a>{{end}}</div>{{end}}
{{end}}{{if .Script}}<script src="{{.Root}}{{.Script}}" defer></script>{{end}}{{template "foot" .}}`

// CSS propre aux guides
const guideCSS = `.gs{margin-top:10px}.gs pre.cp{position:relative}.check{list-style:none;padding:0;margin:8px 0;display:grid;gap:8px}.check label{display:flex;gap:12px;align-items:flex-start;border:1px solid var(--line);border-radius:12px;padding:12px 14px;cursor:pointer;background:var(--card)}.check input{width:20px;height:20px;margin-top:2px;flex:none;accent-color:var(--a)}.check label:has(input:checked) span{color:var(--soft);text-decoration:line-through}.rows{display:grid;gap:0;border-top:1px solid var(--line)}.rw{display:flex;flex-wrap:wrap;align-items:center;gap:6px 14px;padding:10px 2px;border-bottom:1px solid var(--line)}.rw a{display:flex;align-items:center;gap:10px;text-decoration:none;color:var(--ink);min-width:200px}.rw .vv{margin-left:auto;color:var(--soft);font-variant-numeric:tabular-nums}.rw .vv b{color:var(--ink)}.rw code{font:13px ui-monospace,Consolas,monospace;background:var(--card);border:1px solid var(--line);border-radius:8px;padding:4px 8px;word-break:break-all}.badge select{font:inherit;padding:8px 10px;border-radius:10px;border:1px solid var(--line);background:var(--bg);color:var(--ink);max-width:100%}.badge .lbl{margin:16px 0 4px;color:var(--soft);font-size:14px}.pick{display:flex;gap:10px;align-items:center;flex-wrap:wrap;font-weight:600}.cpb{position:absolute;top:8px;right:8px;background:var(--a);color:#0b0b0b;border:0;border-radius:8px;padding:6px 10px;font:600 13px Inter,sans-serif;cursor:pointer}@media(max-width:640px){.rw a{min-width:0}.rw .vv{margin-left:0;width:100%}}`
