// Instalyo — installateur Windows.
//
// Le site ajoute à la fin de ce .exe un marqueur suivi d'un JSON :
//
//	{"v":3,"mode":"auto","apps":[{"n":"Firefox","w":"Mozilla.Firefox","ch":"firefox","u":"https://...","i":"<png base64>"}]}
//
// Une petite fenêtre montre l'avancement : logo et état de chaque logiciel, barre de progression.
//
// Modes : auto (winget puis Chocolatey), winget, choco. Toujours la dernière version stable :
// winget et Chocolatey ignorent les préversions, et un logiciel déjà présent est mis à jour.
// Si aucune méthode ne marche, la page officielle de téléchargement s'ouvre.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type App struct {
	Name   string `json:"n"`
	Winget string `json:"w,omitempty"`
	Store  int    `json:"ms,omitempty"`
	Choco  string `json:"ch,omitempty"`
	URL    string `json:"u,omitempty"`
	Icon   string `json:"i,omitempty"` // logo PNG en base64 (affiché dans la fenêtre)
}

var (
	reWinget = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$`)
	reChoco  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
)

type Payload struct {
	V    int    `json:"v"`
	Mode string `json:"mode"`
	Demo bool   `json:"demo,omitempty"` // démonstration : montre la fenêtre sans rien installer
	Lang string `json:"lang,omitempty"` // "en", "es", "de" : langue de la fenêtre (sinon français)
	Apps []App  `json:"apps"`
	Desk *Desk  `json:"desk,omitempty"` // mode Pro : icônes du bureau et leur place
}

// Construit à l'exécution pour que le marqueur n'apparaisse pas tel quel dans le binaire.
func marker() []byte { return []byte(strings.Join([]string{"#INSTALYO", "-PAYLOAD#"}, "")) }

func readPayload() (*Payload, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(exe)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	start := st.Size() - 6*1024*1024 // la liste (avec les logos) tient dans les derniers Mo
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil, err
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	i := bytes.LastIndex(buf, marker())
	if i < 0 {
		return nil, errors.New("aucune liste de logiciels trouvée dans ce fichier")
	}
	var p Payload
	if err := json.Unmarshal(bytes.TrimSpace(buf[i+len(marker()):]), &p); err != nil {
		return nil, fmt.Errorf("liste illisible : %v", err)
	}
	if p.Mode == "upgradeall" { // « tout mettre à jour » : la liste vient de winget et Chocolatey
		p.Apps, p.Desk = nil, nil
		return &p, nil
	}
	if p.Mode != "winget" && p.Mode != "choco" {
		p.Mode = "auto"
	}
	// Sécurité : identifiants « propres » uniquement (pas d'option déguisée comme « --override »)
	// et liens https. Un logo invalide est simplement ignoré à l'affichage.
	clean := p.Apps[:0]
	for _, a := range p.Apps {
		if a.Winget != "" && !reWinget.MatchString(a.Winget) {
			a.Winget = ""
		}
		if a.Choco != "" && !reChoco.MatchString(a.Choco) {
			a.Choco = ""
		}
		if !strings.HasPrefix(a.URL, "https://") || strings.ContainsAny(a.URL, " \"\r\n") {
			a.URL = ""
		}
		if r := []rune(a.Name); len(r) > 60 {
			a.Name = string(r[:60])
		}
		if len(a.Icon) > 200_000 {
			a.Icon = ""
		}
		if a.Winget != "" || a.Choco != "" || a.URL != "" {
			clean = append(clean, a)
		}
		if len(clean) == 300 {
			break
		}
	}
	if len(clean) == 0 {
		return nil, errors.New("aucun logiciel valide dans la liste")
	}
	p.Apps = clean
	if p.Desk != nil {
		p.Desk.sanitize(p.Apps)
	}
	return &p, nil
}

func exitCode(err error) (uint32, bool) {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return uint32(ee.ExitCode()), true
	}
	return 0, false
}

var (
	curMu  sync.Mutex
	curCmd *exec.Cmd // commande en cours (winget, choco…), arrêtée si l'utilisateur annule
)

var errCancelled = errors.New("annulé")

func run(name string, args ...string) ([]byte, error) {
	if cancelFlag.Load() {
		return nil, errCancelled
	}
	cmd := exec.Command(name, args...)
	hideWindow(cmd) // pas de fenêtre noire qui clignote
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	curMu.Lock()
	curCmd = cmd
	curMu.Unlock()
	err := cmd.Wait()
	curMu.Lock()
	curCmd = nil
	curMu.Unlock()
	if cancelFlag.Load() && err != nil {
		err = errCancelled
	}
	return out.Bytes(), err
}

// stopCurrent arrête la commande en cours et tout ce qu'elle a lancé.
func stopCurrent() {
	curMu.Lock()
	c := curCmd
	curMu.Unlock()
	if c != nil && c.Process != nil {
		killTree(c.Process.Pid)
	}
}

// ---------- winget ----------

const (
	wgNoUpgrade        = 0x8A15002B // aucune mise à jour applicable : déjà la dernière version
	wgAlreadyInstalled = 0x8A150061 // déjà installé : on tente une mise à jour
)

var hasWinget = func() bool { _, err := exec.LookPath("winget"); return err == nil }()

func wingetArgs(verb string, a App) []string {
	src := "winget"
	if a.Store == 1 {
		src = "msstore"
	}
	return []string{verb, "--id", a.Winget, "--exact", "--source", src, "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity"}
}

func viaWinget(a App) (string, bool) {
	out, err := run("winget", wingetArgs("install", a)...)
	if err == nil {
		return tr("Installé (winget)", "Installed (winget)"), true
	}
	code, _ := exitCode(err)
	low := bytes.ToLower(out)
	if code == wgNoUpgrade || bytes.Contains(low, []byte("no available upgrade")) || bytes.Contains(low, []byte("no newer package")) {
		return tr("Déjà à jour", "Already up to date"), true
	}
	if code == wgAlreadyInstalled || bytes.Contains(low, []byte("already installed")) {
		out2, err2 := run("winget", wingetArgs("upgrade", a)...)
		if err2 == nil {
			return tr("Mis à jour (winget)", "Updated (winget)"), true
		}
		c2, _ := exitCode(err2)
		if c2 == wgNoUpgrade || bytes.Contains(bytes.ToLower(out2), []byte("no available upgrade")) {
			return tr("Déjà à jour", "Already up to date"), true
		}
		return fmt.Sprintf(tr("Échec winget (0x%X)", "winget failed (0x%X)"), c2), false
	}
	return fmt.Sprintf(tr("Échec winget (0x%X)", "winget failed (0x%X)"), code), false
}

// ---------- Chocolatey ----------

func chocoPath() string {
	if p, err := exec.LookPath("choco"); err == nil {
		return p
	}
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	p := filepath.Join(pd, "chocolatey", "bin", "choco.exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

var chocoReady bool

// Installe Chocolatey avec le script officiel s'il n'est pas présent.
func ensureChoco(ui UI) bool {
	if chocoReady || chocoPath() != "" {
		chocoReady = true
		return true
	}
	ui.Step(tr("Installation de Chocolatey (script officiel)…", "Installing Chocolatey (official script)…"))
	ps := `Set-ExecutionPolicy Bypass -Scope Process -Force; ` +
		`[System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; ` +
		`iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))`
	if _, err := run("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps); err != nil {
		return false
	}
	chocoReady = chocoPath() != ""
	return chocoReady
}

func viaChoco(ui UI, a App) (string, bool) {
	if !ensureChoco(ui) {
		return tr("Chocolatey indisponible", "Chocolatey unavailable"), false
	}
	// « upgrade » installe le logiciel s'il manque, ou le met à jour vers la dernière version stable.
	_, err := run(chocoPath(), "upgrade", a.Choco, "-y", "--no-progress", "--limit-output")
	if err == nil {
		return tr("Installé (Chocolatey)", "Installed (Chocolatey)"), true
	}
	code, _ := exitCode(err)
	if code == 1641 || code == 3010 {
		return tr("Installé, redémarrage conseillé", "Installed, restart recommended"), true
	}
	return fmt.Sprintf(tr("Échec Chocolatey (%d)", "Chocolatey failed (%d)"), code), false
}

func openOfficial(a App) string {
	if a.URL == "" {
		return tr("Aucune méthode disponible", "No method available")
	}
	openURL(a.URL)
	return tr("Page officielle ouverte", "Official page opened")
}

func install(ui UI, a App, mode string) (string, bool) {
	tryW := a.Winget != "" && hasWinget && mode != "choco"
	tryC := a.Choco != "" && mode != "winget"
	last := ""
	if tryW {
		m, ok := viaWinget(a)
		if ok {
			return m, true
		}
		last = m
	}
	if cancelFlag.Load() {
		return tr("Interrompu", "Interrupted"), false
	}
	if tryC {
		m, ok := viaChoco(ui, a)
		if ok {
			return m, true
		}
		last = m
	}
	if cancelFlag.Load() {
		return tr("Interrompu", "Interrupted"), false
	}
	if m := openOfficial(a); m != tr("Aucune méthode disponible", "No method available") || last == "" {
		return m, false
	}
	return last, false
}

// ---------- interface (fenêtre sous Windows, console ailleurs pour les tests) ----------

type Status int

const (
	Waiting Status = iota
	Running
	Done
	Failed
)

type UI interface {
	Start(title, subtitle string, apps []App) // affiche la fenêtre
	Step(text string)                         // ligne « étape en cours »
	Item(i int, st Status, text string)       // état d'un logiciel
	Progress(done, total int)
	Finish(summary string, ok bool)
	Cancelled() bool
	Wait()              // attend la fermeture de la fenêtre
	SetApps(apps []App) // remplace la liste (mode « tout mettre à jour »)
}

func worker(ui UI, p *Payload, elevated bool) {
	n := len(p.Apps)
	if !elevated && !p.Demo {
		ui.Step(tr("Sans droits administrateur : certains logiciels demanderont une confirmation.", "No administrator rights: some apps will ask for confirmation."))
		time.Sleep(1500 * time.Millisecond)
	}
	if p.Mode == "winget" && !hasWinget && !p.Demo {
		for i := range p.Apps {
			ui.Item(i, Failed, "winget absent")
		}
		ui.Finish(tr("winget est absent de ce PC. Installez « App Installer » depuis le Microsoft Store, ou relancez Instalyo avec la méthode Automatique ou Chocolatey.", "winget is missing on this PC. Install “App Installer” from the Microsoft Store, or run Instalyo again with the Automatic or Chocolatey method."), false)
		return
	}
	var sd shellDirs
	var before map[string]bool
	if p.Desk != nil && !p.Demo {
		if d, ok := getShellDirs(); ok {
			sd, before = d, deskFiles(d)
		}
	}
	start := time.Now()
	ok, ko := 0, []string{}
	for i, a := range p.Apps {
		if ui.Cancelled() {
			for j := i; j < n; j++ {
				ui.Item(j, Waiting, tr("Annulé", "Cancelled"))
			}
			break
		}
		ui.Step(fmt.Sprintf(tr("Installation de %s (%d sur %d)…", "Installing %s (%d of %d)…"), a.Name, i+1, n))
		ui.Item(i, Running, tr("En cours…", "Installing…"))
		var msg string
		var success bool
		if p.Demo {
			time.Sleep(1500 * time.Millisecond)
			msg, success = tr("Installé (démonstration)", "Installed (demo)"), true
			if i == n-1 && n > 2 {
				msg, success = tr("Échec (exemple de démonstration)", "Failed (demo example)"), false
			}
		} else {
			msg, success = install(ui, a, p.Mode)
			if success {
				ensureStartMenu(a, elevated) // logiciel portable : icône dans le menu Démarrer
			}
		}
		switch {
		case success:
			ok++
			ui.Item(i, Done, msg)
		case ui.Cancelled():
			ui.Item(i, Failed, tr("Interrompu", "Interrupted"))
		default:
			ko = append(ko, a.Name)
			ui.Item(i, Failed, msg)
		}
		ui.Progress(i+1, n)
	}
	deskNote := ""
	if before != nil && !ui.Cancelled() {
		ui.Step(tr("Préparation du bureau…", "Arranging the desktop…"))
		plan, summary := deskApply(p, sd, before)
		deskNote = " " + summary
		if p.Desk.hasPositions() && len(plan) > 0 {
			ui.Step(tr("Placement des icônes sur le bureau…", "Placing the icons on the desktop…"))
			if planPath != "" {
				writePlan(planPath, plan) // le processus de l'utilisateur place les icônes
				deskNote += positionsNote(waitPositions(planPath))
			} else {
				path := filepath.Join(os.TempDir(), fmt.Sprintf("instalyo-bureau-%d.txt", os.Getpid()))
				writePlan(path, plan)
				deskNote += positionsNote(applyPositions(path))
				os.Remove(path)
			}
		}
	}
	d := time.Since(start).Round(time.Second)
	switch {
	case ui.Cancelled():
		ui.Finish(fmt.Sprintf(tr("Installation arrêtée : %d logiciel(s) installé(s).", "Installation stopped: %d app(s) installed."), ok), false)
	case len(ko) == 0:
		ui.Finish(fmt.Sprintf(tr("Terminé en %s : les %d logiciels sont installés et à jour. Gardez ce fichier : relancez-le plus tard pour tout mettre à jour.", "Done in %s: all %d apps are installed and up to date. Keep this file: run it again later to update everything."), d, n)+deskNote, true)
	default:
		ui.Finish(fmt.Sprintf(tr("Terminé en %s : %d sur %d installés. À finir à la main : %s.", "Done in %s: %d of %d installed. To finish by hand: %s."), d, ok, n, strings.Join(ko, ", "))+deskNote, false)
	}
}

var cancelFlag atomic.Bool

// planPath : fichier où la copie administrateur écrit les positions des icônes (mode Pro).
var planPath string

func main() {
	p, err := readPayload()
	if err != nil {
		fatal("Instalyo", "Erreur : "+err.Error()+"\n\nRetéléchargez votre installateur sur le site.")
		return
	}
	setLang(p.Lang)
	child := false
	for _, a := range os.Args[1:] {
		if a == "--elevated" {
			child = true
		}
		if v, ok := strings.CutPrefix(a, "--plan="); ok && filepath.IsAbs(v) && strings.HasPrefix(filepath.Base(v), "instalyo-bureau-") {
			planPath = v
		}
	}
	elevated := isAdmin() || p.Demo
	if !elevated && !child {
		plan := ""
		args := "--elevated"
		if p.Desk != nil && p.Desk.hasPositions() {
			plan = filepath.Join(os.TempDir(), fmt.Sprintf("instalyo-bureau-%d.txt", os.Getpid()))
			args += ` "--plan=` + plan + `"`
		}
		if ok, wait := relaunchElevated(args); ok {
			// la copie avec droits administrateur prend le relais ; ce processus (celui de l'utilisateur)
			// attend seulement le plan des icônes pour les placer sur le bureau.
			if plan != "" && wait != nil {
				place := func() {
					res := applyPositions(plan)
					os.Remove(plan)
					os.WriteFile(plan+".ok", []byte(res), 0o644) // réponse pour la fenêtre d'installation
				}
				for {
					if _, err := os.Stat(plan); err == nil {
						place()
						break
					}
					if wait(1000) {
						if _, err := os.Stat(plan); err == nil {
							place()
						}
						os.Remove(plan + ".ok")
						break
					}
				}
			}
			return
		}
	}
	ui := newUI()
	if p.Mode == "upgradeall" {
		upgradeMode = true
		ui.Start(tr("Mise à jour de vos logiciels", "Updating your apps"), tr("tous les logiciels installés · dernière version stable", "all installed apps · latest stable version"),
			[]App{{Name: tr("Recherche des mises à jour…", "Looking for updates…")}})
		go upgradeWorker(ui, p)
		ui.Wait()
		return
	}
	sub := fmt.Sprintf(tr("%d logiciel(s) · dernière version stable", "%d app(s) · latest stable version"), len(p.Apps))
	if p.Demo {
		sub = fmt.Sprintf(tr("%d logiciel(s) · DÉMONSTRATION, rien n'est installé", "%d app(s) · DEMO, nothing is installed"), len(p.Apps))
	}
	ui.Start(tr("Installation de vos logiciels", "Installing your apps"), sub, p.Apps)
	go worker(ui, p, elevated)
	ui.Wait()
}
