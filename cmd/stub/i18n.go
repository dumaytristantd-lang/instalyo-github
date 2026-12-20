package main

// Langue de la fenêtre : choisie sur le site et transmise dans la liste (fr par défaut, en, es, de).
// tr(français, anglais) : l'espagnol et l'allemand sont cherchés à partir de la phrase anglaise.

var lang = "fr"

func setLang(l string) {
	switch l {
	case "en", "es", "de":
		lang = l
	default:
		lang = "fr"
	}
}

func tr(fr, en string) string {
	switch lang {
	case "en":
		return en
	case "es":
		if s, ok := trES[en]; ok {
			return s
		}
		return en
	case "de":
		if s, ok := trDE[en]; ok {
			return s
		}
		return en
	}
	return fr
}

var trES = map[string]string{
	"Stop now? The app being installed will be interrupted.": "¿Detener ahora? Se interrumpirá el programa que se está instalando.",
	"Interrupted":                                  "Interrumpido",
	"Placing the icons on the desktop…":            "Colocando los iconos en el escritorio…",
	"The icons couldn't be placed automatically.":  "No se pudieron colocar los iconos automáticamente.",
	"Icons placed: %s.":                            "Iconos colocados: %s.",
	"%d icon(s) not found.":                        "%d icono(s) no encontrado(s).",
	"%d app(s) · DEMO, nothing is installed":       "%d programa(s) · DEMOSTRACIÓN, no se instala nada",
	"%d app(s) · latest stable version":            "%d programa(s) · última versión estable",
	"Cancel":                                       "Cancelar",
	"Cancelled":                                    "Cancelado",
	"Stopping after the current app…":              "Deteniendo después del programa actual…",
	"Stop the installation after the current app?": "¿Detener la instalación después del programa actual?",
	"Stopping…":                                    "Deteniendo…",
	"No method available":                          "Ningún método disponible",
	"Other apps (winget)":                          "Otros programas (winget)",
	"Desktop: %d icon(s) added, %d removed.":       "Escritorio: %d icono(s) añadido(s), %d quitado(s).",
	"Chocolatey unavailable":                       "Chocolatey no disponible",
	"Already up to date":                           "Ya está actualizado",
	"Waiting":                                      "En espera",
	"Installing…":                                  "En curso…",
	"Close":                                        "Cerrar",
	"Installation stopped: %d app(s) installed.":   "Instalación detenida: %d programa(s) instalado(s).",
	"Installing %s (%d of %d)…":                    "Instalando %s (%d de %d)…",
	"Installing Chocolatey (official script)…":     "Instalando Chocolatey (script oficial)…",
	"Installing your apps":                         "Instalación de tus programas",
	"Installation complete":                        "Instalación terminada",
	"Installation complete, with items to check":   "Instalación terminada, con puntos que revisar",
	"Installed (Chocolatey)":                       "Instalado (Chocolatey)",
	"Installed (demo)":                             "Instalado (demostración)",
	"Installed (winget)":                           "Instalado (winget)",
	"Installed, restart recommended":               "Instalado, se recomienda reiniciar",
	"App":                                          "Programa",
	"Updated (Chocolatey)":                         "Actualizado (Chocolatey)",
	"Updated (winget)":                             "Actualizado (winget)",
	"Updated, restart recommended":                 "Actualizado, se recomienda reiniciar",
	"Update stopped: %d app(s) updated.":           "Actualización detenida: %d programa(s) actualizado(s).",
	"Updating %s (%d of %d)…":                      "Actualizando %s (%d de %d)…",
	"Updating your apps":                           "Actualización de tus programas",
	"Update complete":                              "Actualización terminada",
	"Update complete, with items to check":         "Actualización terminada, con puntos que revisar",
	"Official page opened":                         "Página oficial abierta",
	"Arranging the desktop…":                       "Organizando el escritorio…",
	"Preparing…":                                   "Preparando…",
	"Looking for updates…":                         "Buscando actualizaciones…",
	"No administrator rights: some apps will ask for confirmation.":                                                                                  "Sin derechos de administrador: algunos programas pedirán confirmación.",
	"Done in %s: %d app(s) updated. Run this file now and then to keep everything up to date.":                                                       "Terminado en %s: %d programa(s) actualizado(s). Ejecuta este archivo de vez en cuando para mantener todo al día.",
	"Done in %s: %d updated. To check: %s.":                                                                                                          "Terminado en %s: %d actualizado(s). Por revisar: %s.",
	"Done in %s: %d of %d installed. To finish by hand: %s.":                                                                                         "Terminado en %s: %d de %d instalados. Por terminar a mano: %s.",
	"Done in %s: all %d apps are installed and up to date. Keep this file: run it again later to update everything.":                                 "Terminado en %s: los %d programas están instalados y al día. Guarda este archivo: ejecútalo más tarde para actualizarlo todo.",
	"Everything is already up to date. Run this file now and then to keep your apps up to date.":                                                     "Todo está ya actualizado. Ejecuta este archivo de vez en cuando para mantener tus programas al día.",
	"You can keep using your PC during the installation.":                                                                                            "Puedes seguir usando tu PC durante la instalación.",
	"all installed apps · latest stable version":                                                                                                     "todos los programas instalados · última versión estable",
	"winget is missing on this PC. Install “App Installer” from the Microsoft Store, or run Instalyo again with the Automatic or Chocolatey method.": "winget no está en este PC. Instala «Instalador de aplicación» desde Microsoft Store, o vuelve a ejecutar Instalyo con el método Automático o Chocolatey.",
	"winget is missing on this PC. Install “App Installer” from the Microsoft Store, then run this file again.":                                      "winget no está en este PC. Instala «Instalador de aplicación» desde Microsoft Store y vuelve a ejecutar este archivo.",
	"Failed (demo example)":  "Error (ejemplo de demostración)",
	"Chocolatey failed (%d)": "Error de Chocolatey (%d)",
	"winget failed (0x%X)":   "Error de winget (0x%X)",
	"Status":                 "Estado",
}

var trDE = map[string]string{
	"Stop now? The app being installed will be interrupted.": "Jetzt beenden? Das gerade installierte Programm wird unterbrochen.",
	"Interrupted":                                  "Unterbrochen",
	"Placing the icons on the desktop…":            "Symbole werden auf dem Desktop platziert…",
	"The icons couldn't be placed automatically.":  "Die Symbole konnten nicht automatisch platziert werden.",
	"Icons placed: %s.":                            "Platzierte Symbole: %s.",
	"%d icon(s) not found.":                        "%d Symbol(e) nicht gefunden.",
	"%d app(s) · DEMO, nothing is installed":       "%d Programm(e) · DEMO, es wird nichts installiert",
	"%d app(s) · latest stable version":            "%d Programm(e) · neueste stabile Version",
	"Cancel":                                       "Abbrechen",
	"Cancelled":                                    "Abgebrochen",
	"Stopping after the current app…":              "Stopp nach dem aktuellen Programm…",
	"Stop the installation after the current app?": "Installation nach dem aktuellen Programm beenden?",
	"Stopping…":                                    "Wird beendet…",
	"No method available":                          "Keine Methode verfügbar",
	"Other apps (winget)":                          "Weitere Programme (winget)",
	"Desktop: %d icon(s) added, %d removed.":       "Desktop: %d Symbol(e) hinzugefügt, %d entfernt.",
	"Chocolatey unavailable":                       "Chocolatey nicht verfügbar",
	"Already up to date":                           "Bereits aktuell",
	"Waiting":                                      "Wartet",
	"Installing…":                                  "Läuft…",
	"Close":                                        "Schließen",
	"Installation stopped: %d app(s) installed.":   "Installation beendet: %d Programm(e) installiert.",
	"Installing %s (%d of %d)…":                    "%s wird installiert (%d von %d)…",
	"Installing Chocolatey (official script)…":     "Chocolatey wird installiert (offizielles Skript)…",
	"Installing your apps":                         "Installation Ihrer Programme",
	"Installation complete":                        "Installation abgeschlossen",
	"Installation complete, with items to check":   "Installation abgeschlossen, mit Punkten zur Prüfung",
	"Installed (Chocolatey)":                       "Installiert (Chocolatey)",
	"Installed (demo)":                             "Installiert (Demo)",
	"Installed (winget)":                           "Installiert (winget)",
	"Installed, restart recommended":               "Installiert, Neustart empfohlen",
	"App":                                          "Programm",
	"Updated (Chocolatey)":                         "Aktualisiert (Chocolatey)",
	"Updated (winget)":                             "Aktualisiert (winget)",
	"Updated, restart recommended":                 "Aktualisiert, Neustart empfohlen",
	"Update stopped: %d app(s) updated.":           "Aktualisierung beendet: %d Programm(e) aktualisiert.",
	"Updating %s (%d of %d)…":                      "%s wird aktualisiert (%d von %d)…",
	"Updating your apps":                           "Aktualisierung Ihrer Programme",
	"Update complete":                              "Aktualisierung abgeschlossen",
	"Update complete, with items to check":         "Aktualisierung abgeschlossen, mit Punkten zur Prüfung",
	"Official page opened":                         "Offizielle Seite geöffnet",
	"Arranging the desktop…":                       "Desktop wird eingerichtet…",
	"Preparing…":                                   "Vorbereitung…",
	"Looking for updates…":                         "Suche nach Updates…",
	"No administrator rights: some apps will ask for confirmation.":                                                                                  "Keine Administratorrechte: Einige Programme fragen nach einer Bestätigung.",
	"Done in %s: %d app(s) updated. Run this file now and then to keep everything up to date.":                                                       "Fertig in %s: %d Programm(e) aktualisiert. Starten Sie diese Datei ab und zu, um alles aktuell zu halten.",
	"Done in %s: %d updated. To check: %s.":                                                                                                          "Fertig in %s: %d aktualisiert. Zu prüfen: %s.",
	"Done in %s: %d of %d installed. To finish by hand: %s.":                                                                                         "Fertig in %s: %d von %d installiert. Von Hand abzuschließen: %s.",
	"Done in %s: all %d apps are installed and up to date. Keep this file: run it again later to update everything.":                                 "Fertig in %s: alle %d Programme sind installiert und aktuell. Behalten Sie diese Datei: Starten Sie sie später erneut, um alles zu aktualisieren.",
	"Everything is already up to date. Run this file now and then to keep your apps up to date.":                                                     "Alles ist bereits aktuell. Starten Sie diese Datei ab und zu, um Ihre Programme aktuell zu halten.",
	"You can keep using your PC during the installation.":                                                                                            "Sie können Ihren PC während der Installation weiter benutzen.",
	"all installed apps · latest stable version":                                                                                                     "alle installierten Programme · neueste stabile Version",
	"winget is missing on this PC. Install “App Installer” from the Microsoft Store, or run Instalyo again with the Automatic or Chocolatey method.": "winget fehlt auf diesem PC. Installieren Sie „App-Installer“ aus dem Microsoft Store oder starten Sie Instalyo erneut mit der Methode Automatisch oder Chocolatey.",
	"winget is missing on this PC. Install “App Installer” from the Microsoft Store, then run this file again.":                                      "winget fehlt auf diesem PC. Installieren Sie „App-Installer“ aus dem Microsoft Store und starten Sie diese Datei dann erneut.",
	"Failed (demo example)":  "Fehler (Demo-Beispiel)",
	"Chocolatey failed (%d)": "Chocolatey-Fehler (%d)",
	"winget failed (0x%X)":   "winget-Fehler (0x%X)",
	"Status":                 "Status",
}
