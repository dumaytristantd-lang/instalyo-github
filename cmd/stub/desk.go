package main

// Mode Pro : icônes du bureau.
//
// Avant les installations, on note les raccourcis déjà présents sur le bureau. Après :
//   - les raccourcis ajoutés pour un logiciel sans icône demandée sont retirés ;
//   - un logiciel qui doit avoir son icône la reçoit (copie de son raccourci du menu Démarrer) ;
//   - avec « clean », les autres raccourcis ajoutés pendant l'installation sont retirés aussi.
// Les raccourcis déjà présents avant l'installation ne sont jamais touchés.
// Les positions sont appliquées par le processus sans droits administrateur (celui de l'utilisateur,
// qui seul peut piloter l'Explorateur), à partir d'un petit fichier « plan » ; il répond dans « plan.ok ».

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

type DeskIcon struct {
	N string `json:"n"`           // nom du logiciel (comme dans la liste)
	C int    `json:"c,omitempty"` // colonne (0 = la plus à gauche)
	R int    `json:"r,omitempty"` // ligne (0 = en haut)
	P bool   `json:"p,omitempty"` // une place a été choisie
}

type Desk struct {
	Icons []DeskIcon `json:"icons"`           // logiciels qui doivent avoir leur icône
	Clean bool       `json:"clean,omitempty"` // retirer les autres raccourcis ajoutés pendant l'installation
}

func (d *Desk) sanitize(apps []App) {
	known := map[string]bool{}
	for _, a := range apps {
		known[a.Name] = true
	}
	clean := d.Icons[:0]
	for _, ic := range d.Icons {
		if !known[ic.N] || ic.C < 0 || ic.C > 40 || ic.R < 0 || ic.R > 30 {
			continue
		}
		clean = append(clean, ic)
		if len(clean) == 300 {
			break
		}
	}
	d.Icons = clean
}

func (d *Desk) hasPositions() bool {
	for _, ic := range d.Icons {
		if ic.P {
			return true
		}
	}
	return false
}

type shellDirs struct{ desktop, commonDesktop, startMenu, commonStartMenu string }

func isShortcut(name string) bool {
	e := strings.ToLower(filepath.Ext(name))
	return e == ".lnk" || e == ".url"
}

// deskFiles : raccourcis du bureau de l'utilisateur et du bureau commun.
func deskFiles(sd shellDirs) map[string]bool {
	m := map[string]bool{}
	for _, dir := range []string{sd.desktop, sd.commonDesktop} {
		if dir == "" {
			continue
		}
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !e.IsDir() && isShortcut(e.Name()) {
				m[filepath.Join(dir, e.Name())] = true
			}
		}
	}
	return m
}

// normName : minuscules, lettres et chiffres seulement (« VLC media player » → « vlcmediaplayer »).
func normName(s string) string {
	s = strings.TrimSuffix(s, filepath.Ext(s))
	for _, cut := range []string{" - Raccourci", " - Shortcut", " - Verknüpfung", " - Acceso directo"} {
		s = strings.TrimSuffix(s, cut)
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var vendorWords = []string{"microsoft", "google", "mozilla", "adobe", "the"}

// matchScore : à quel point un nom de raccourci correspond à un logiciel (0 = pas du tout).
func matchScore(shortcut, app string) int {
	n := normName(shortcut)
	best := 0
	cands := []string{normName(app)}
	low := strings.ToLower(app)
	for _, v := range vendorWords {
		if strings.HasPrefix(low, v+" ") {
			cands = append(cands, normName(app[len(v)+1:]))
		}
	}
	for _, a := range cands {
		switch {
		case a == "" || n == "":
		case n == a:
			best = max(best, 3)
		case len(a) >= 3 && len(n) >= 3 && (strings.HasPrefix(n, a) || strings.HasPrefix(a, n)):
			best = max(best, 2)
		case len(a) >= 4 && len(n) >= 4 && (strings.Contains(n, a) || strings.Contains(a, n)):
			best = max(best, 1)
		}
	}
	return best
}

// bestApp : le logiciel de la liste qui correspond le mieux à ce raccourci (-1 si aucun).
func bestApp(shortcut string, apps []App) int {
	bi, bs := -1, 0
	for i, a := range apps {
		s := matchScore(shortcut, a.Name)
		if s > bs || (s == bs && s > 0 && len(a.Name) > len(apps[bi].Name)) {
			bi, bs = i, s
		}
	}
	return bi
}

var skipWords = []string{"uninstall", "désinstall", "desinstal", "deinstall", "readme", "lisez", "help", "aide", "manual", "manuel",
	"website", "site web", "documentation", "release notes", "license", "licence", "changelog", "safe mode", "mode sans"}

// startMenuShortcut : le raccourci du menu Démarrer d'un logiciel (le plus proche de son nom).
func startMenuShortcut(sd shellDirs, app string) string {
	best, bestScore := "", 0
	for _, root := range []string{sd.commonStartMenu, sd.startMenu} {
		if root == "" {
			continue
		}
		filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || strings.ToLower(filepath.Ext(p)) != ".lnk" {
				return nil
			}
			low := strings.ToLower(e.Name())
			for _, w := range skipWords {
				if strings.Contains(low, w) {
					return nil
				}
			}
			s := matchScore(e.Name(), app)
			if s > bestScore || (s == bestScore && s > 0 && len(e.Name()) < len(filepath.Base(best))) {
				best, bestScore = p, s
			}
			return nil
		})
	}
	if bestScore < 2 { // une simple ressemblance ne suffit pas pour ajouter une icône
		return ""
	}
	return best
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

// deskApply arrange le bureau après les installations et renvoie le plan des positions
// (une ligne « nom du raccourci <tab> colonne <tab> ligne » par icône placée).
func deskApply(p *Payload, sd shellDirs, before map[string]bool) (plan []string, summary string) {
	want := map[int]DeskIcon{} // index dans p.Apps → icône voulue
	for _, ic := range p.Desk.Icons {
		for i, a := range p.Apps {
			if a.Name == ic.N {
				want[i] = ic
			}
		}
	}
	have := map[int]string{} // logiciel → raccourci sur le bureau
	removed, added := 0, 0
	after := deskFiles(sd)
	// raccourcis ajoutés pendant l'installation
	for f := range after {
		if before[f] {
			continue
		}
		i := bestApp(filepath.Base(f), p.Apps)
		_, wanted := want[i]
		switch {
		case i >= 0 && wanted && have[i] == "":
			have[i] = f
		case i >= 0 || p.Desk.Clean:
			if os.Remove(f) == nil {
				removed++
				notifyShell(f, false)
			}
		}
	}
	// raccourcis déjà présents avant (on ne les touche pas, mais ils comptent comme « icône présente »)
	for f := range after {
		if !before[f] {
			continue
		}
		if i := bestApp(filepath.Base(f), p.Apps); i >= 0 {
			if _, ok := want[i]; ok && have[i] == "" && matchScore(filepath.Base(f), p.Apps[i].Name) >= 2 {
				have[i] = f
			}
		}
	}
	// icônes voulues mais absentes : copie du raccourci du menu Démarrer
	for i := range want {
		if have[i] != "" {
			continue
		}
		if src := startMenuShortcut(sd, p.Apps[i].Name); src != "" {
			dst := filepath.Join(sd.desktop, filepath.Base(src))
			if _, err := os.Stat(dst); err == nil {
				have[i] = dst
			} else if copyFile(src, dst) == nil {
				have[i] = dst
				added++
				notifyShell(dst, true)
			}
		}
	}
	for i, ic := range want {
		if ic.P && have[i] != "" {
			plan = append(plan, fmt.Sprintf("%s\t%d\t%d", filepath.Base(have[i]), ic.C, ic.R))
		}
	}
	missing := 0
	for i := range want {
		if have[i] == "" {
			missing++
		}
	}
	summary = fmt.Sprintf(tr("Bureau : %d icône(s) ajoutée(s), %d retirée(s).", "Desktop: %d icon(s) added, %d removed."), added, removed)
	if missing > 0 {
		summary += " " + fmt.Sprintf(tr("%d icône(s) introuvable(s).", "%d icon(s) not found."), missing)
	}
	return plan, summary
}

func writePlan(path string, plan []string) {
	tmp := path + ".tmp"
	if os.WriteFile(tmp, []byte("\ufeff"+strings.Join(plan, "\r\n")+"\r\n"), 0o644) == nil {
		os.Rename(tmp, path)
	}
}

// waitPositions attend la réponse du processus de l'utilisateur (au plus 45 s) : « placées/prévues ».
func waitPositions(planPath string) string {
	for i := 0; i < 90; i++ {
		if b, err := os.ReadFile(planPath + ".ok"); err == nil {
			os.Remove(planPath + ".ok")
			return strings.TrimSpace(string(b))
		}
		time.Sleep(500 * time.Millisecond)
	}
	return ""
}

// positionsNote : phrase du résumé final sur le placement des icônes.
func positionsNote(res string) string {
	if res == "" {
		return " " + tr("Les icônes n'ont pas pu être placées automatiquement.", "The icons couldn't be placed automatically.")
	}
	return " " + fmt.Sprintf(tr("Icônes placées : %s.", "Icons placed: %s."), res)
}
