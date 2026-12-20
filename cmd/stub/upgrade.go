package main

// Mode « tout mettre à jour » : cherche les logiciels qui ont une mise à jour (winget et Chocolatey),
// les affiche dans la fenêtre, puis les met à jour un par un vers la dernière version stable.

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// upgradable : un logiciel qui a une mise à jour, et l'outil qui s'en charge.
type upgradable struct {
	Name, ID, Source string
	Choco            bool // géré par Chocolatey
	All              bool // « tous les autres » : winget upgrade --all
}

// cleanLines découpe la sortie d'un outil en lignes, sans les animations de progression (\r, \b).
func cleanLines(out []byte) []string {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		if i := strings.LastIndex(l, "\r"); i >= 0 {
			l = l[i+1:]
		}
		l = strings.Map(func(r rune) rune {
			if r == '\b' {
				return -1
			}
			return r
		}, l)
		lines = append(lines, strings.TrimRight(l, " "))
	}
	return lines
}

// parseWingetUpgrade lit le tableau de « winget upgrade » (Nom, ID, Version, Disponible, Source, quelle que
// soit la langue de Windows). truncated : un identifiant coupé par winget (« … ») n'a pas pu être lu.
func parseWingetUpgrade(out []byte) (list []upgradable, truncated bool) {
	lines := cleanLines(out)
	sep := -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if len(t) >= 10 && strings.Trim(t, "-") == "" {
			sep = i
			break
		}
	}
	if sep < 1 {
		return nil, false
	}
	// débuts des colonnes : positions des mots de l'en-tête
	head := []rune(lines[sep-1])
	var starts []int
	for i, r := range head {
		if r != ' ' && (i == 0 || head[i-1] == ' ') {
			starts = append(starts, i)
		}
	}
	if len(starts) < 4 {
		return nil, false
	}
	col := func(row []rune, k int) string {
		if k >= len(starts) || starts[k] >= len(row) {
			return ""
		}
		end := len(row)
		if k+1 < len(starts) && starts[k+1] < end {
			end = starts[k+1]
		}
		return strings.TrimSpace(string(row[starts[k]:end]))
	}
	for _, l := range lines[sep+1:] {
		if strings.TrimSpace(l) == "" {
			break
		}
		row := []rune(l)
		name, id := col(row, 0), col(row, 1)
		src := ""
		if len(starts) >= 5 {
			src = col(row, len(starts)-1)
		}
		if strings.HasSuffix(id, "…") || strings.HasSuffix(id, "...") {
			truncated = true
			continue
		}
		if id == "" || strings.Contains(id, " ") || !reWinget.MatchString(id) {
			break // fin du tableau (ligne de résumé, autre section…)
		}
		if src != "winget" && src != "msstore" {
			src = ""
		}
		if name == "" || !utf8.ValidString(name) {
			name = id
		}
		list = append(list, upgradable{Name: strings.TrimSuffix(name, "…"), ID: id, Source: src})
	}
	return list, truncated
}

// parseChocoOutdated lit « choco outdated --limit-output » : nom|version|disponible|épinglé.
func parseChocoOutdated(out []byte) []upgradable {
	var list []upgradable
	for _, l := range cleanLines(out) {
		f := strings.Split(strings.TrimSpace(l), "|")
		if len(f) < 4 || !reChoco.MatchString(f[0]) || strings.EqualFold(f[3], "true") || f[0] == "chocolatey" {
			continue
		}
		list = append(list, upgradable{Name: f[0], ID: f[0], Choco: true})
	}
	return list
}

func upgradeOne(u upgradable) (string, bool) {
	if u.Choco {
		_, err := run(chocoPath(), "upgrade", u.ID, "-y", "--no-progress", "--limit-output")
		if err == nil {
			return tr("Mis à jour (Chocolatey)", "Updated (Chocolatey)"), true
		}
		code, _ := exitCode(err)
		if code == 1641 || code == 3010 {
			return tr("Mis à jour, redémarrage conseillé", "Updated, restart recommended"), true
		}
		return fmt.Sprintf(tr("Échec Chocolatey (%d)", "Chocolatey failed (%d)"), code), false
	}
	args := []string{"upgrade"}
	if u.All {
		args = append(args, "--all")
	} else {
		args = append(args, "--id", u.ID, "--exact")
		if u.Source != "" {
			args = append(args, "--source", u.Source)
		}
	}
	args = append(args, "--silent", "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
	out, err := run("winget", args...)
	if err == nil {
		return tr("Mis à jour (winget)", "Updated (winget)"), true
	}
	code, _ := exitCode(err)
	if code == wgNoUpgrade || bytes.Contains(bytes.ToLower(out), []byte("no available upgrade")) {
		return tr("Déjà à jour", "Already up to date"), true
	}
	return fmt.Sprintf(tr("Échec winget (0x%X)", "winget failed (0x%X)"), code), false
}

var upgradeMode bool

func upgradeWorker(ui UI, p *Payload) {
	ui.Step(tr("Recherche des mises à jour…", "Looking for updates…"))
	var items []upgradable
	if hasWinget {
		out, _ := run("winget", "upgrade", "--accept-source-agreements", "--disable-interactivity")
		list, truncated := parseWingetUpgrade(out)
		items = append(items, list...)
		if truncated {
			items = append(items, upgradable{Name: tr("Autres logiciels (winget)", "Other apps (winget)"), All: true})
		}
	}
	if cp := chocoPath(); cp != "" {
		out, _ := run(cp, "outdated", "--limit-output")
		items = append(items, parseChocoOutdated(out)...)
	}
	if !hasWinget && chocoPath() == "" {
		ui.Finish(tr("winget est absent de ce PC. Installez « App Installer » depuis le Microsoft Store, puis relancez ce fichier.", "winget is missing on this PC. Install “App Installer” from the Microsoft Store, then run this file again."), false)
		return
	}
	if len(items) == 0 {
		ui.Finish(tr("Tout est déjà à jour. Relancez ce fichier de temps en temps pour garder vos logiciels à jour.", "Everything is already up to date. Run this file now and then to keep your apps up to date."), true)
		return
	}
	apps := make([]App, len(items))
	for i, it := range items {
		apps[i] = App{Name: it.Name}
	}
	ui.SetApps(apps)
	start := time.Now()
	ok, ko := 0, []string{}
	for i, it := range items {
		if ui.Cancelled() {
			for j := i; j < len(items); j++ {
				ui.Item(j, Waiting, tr("Annulé", "Cancelled"))
			}
			break
		}
		ui.Step(fmt.Sprintf(tr("Mise à jour de %s (%d sur %d)…", "Updating %s (%d of %d)…"), it.Name, i+1, len(items)))
		ui.Item(i, Running, tr("En cours…", "Installing…"))
		msg, success := upgradeOne(it)
		switch {
		case success:
			ok++
			ui.Item(i, Done, msg)
		case ui.Cancelled():
			ui.Item(i, Failed, tr("Interrompu", "Interrupted"))
		default:
			ko = append(ko, it.Name)
			ui.Item(i, Failed, msg)
		}
		ui.Progress(i+1, len(items))
	}
	d := time.Since(start).Round(time.Second)
	switch {
	case ui.Cancelled():
		ui.Finish(fmt.Sprintf(tr("Mise à jour arrêtée : %d logiciel(s) mis à jour.", "Update stopped: %d app(s) updated."), ok), false)
	case len(ko) == 0:
		ui.Finish(fmt.Sprintf(tr("Terminé en %s : %d logiciel(s) mis à jour. Relancez ce fichier de temps en temps pour garder tout à jour.", "Done in %s: %d app(s) updated. Run this file now and then to keep everything up to date."), d, ok), true)
	default:
		ui.Finish(fmt.Sprintf(tr("Terminé en %s : %d mis à jour. À vérifier : %s.", "Done in %s: %d updated. To check: %s."), d, ok, strings.Join(ko, ", ")), false)
	}
}
