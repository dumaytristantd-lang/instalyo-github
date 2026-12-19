package main

// Mode « site statique » (GitHub Pages, ou tout hébergement de fichiers) :
//   -refresh            met à jour versions et logos, puis quitte
//   -export DOSSIER     écrit le site complet en fichiers fixes
//   -form URL           adresse du service de formulaire (ex. Formspree) pour les demandes d'ajout
//   -cname DOMAINE      domaine personnalisé (fichier CNAME de GitHub Pages)

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Rafraîchit versions et logos et attend la fin (utilisé par GitHub Actions chaque jour).
func refreshAll(s *Server) {
	log.Println("recherche des logos manquants…")
	if started, n := s.logos.FillMissing(nil, true); started && n > 0 {
		for s.logos.Busy() {
			time.Sleep(time.Second)
		}
	}
	log.Println("vérification du catalogue et des versions…")
	if s.checker.Run(true) {
		time.Sleep(time.Second)
		for s.checker.Report().Running {
			time.Sleep(time.Second)
		}
	}
	r := s.checker.Report()
	log.Printf("terminé : %d version(s) mise(s) à jour, %d problème(s)", r.Updated, r.Problems)
	for _, x := range r.Results {
		if x.Winget == "absent" || x.Choco == "absent" || strings.HasPrefix(x.Site, "erreur") {
			log.Printf("  à vérifier : %s (winget %s, Chocolatey %s, site %s)", x.Name, x.Winget, x.Choco, x.Site)
		}
	}
}

var reDomain = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}$`)

func exportStatic(s *Server, dir, form, cname string) error {
	if form != "" {
		u, err := url.Parse(form)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return errors.New("-form doit être une adresse https://")
		}
	}
	cname = strings.ToLower(strings.TrimSpace(cname))
	if cname != "" && !reDomain.MatchString(cname) {
		return errors.New("-cname : domaine invalide (ex. instalyo.com)")
	}
	if err := os.MkdirAll(filepath.Join(dir, "icons"), 0o755); err != nil {
		return err
	}
	write := func(name string, b []byte) error { return os.WriteFile(filepath.Join(dir, name), b, 0o644) }

	// page : sans en-têtes HTTP sur GitHub Pages, la politique de sécurité passe par une balise meta
	idx, _ := webFS.ReadFile("web/index.html")
	connect := "'self'"
	if form != "" {
		u, _ := url.Parse(form)
		connect += " " + u.Scheme + "://" + u.Host
	}
	meta := `<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; img-src 'self' data:; connect-src ` + connect + `; base-uri 'none'; form-action 'self'; object-src 'none'">` + "\n" + `<meta name="referrer" content="strict-origin-when-cross-origin">` + "\n"
	// adresse publique : le domaine, sinon l'adresse GitHub Pages déduite du dépôt (dans GitHub Actions)
	base, repo := "", ""
	if gr := os.Getenv("GITHUB_REPOSITORY"); regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`).MatchString(gr) {
		repo = "https://github.com/" + gr
		owner, name, _ := strings.Cut(gr, "/")
		base = "https://" + strings.ToLower(owner) + ".github.io/" + name + "/"
		if strings.EqualFold(name, owner+".github.io") {
			base = "https://" + strings.ToLower(owner) + ".github.io/"
		}
	}
	if cname != "" {
		base = "https://" + cname + "/"
	}
	extra := meta
	if base != "" {
		extra += `<link rel="canonical" href="` + base + `">` + "\n" + `<meta property="og:url" content="` + base + `">` + "\n"
	}
	page := strings.Replace(string(idx), `<meta name="viewport"`, extra+`<meta name="viewport"`, 1)
	// liens fixes vers les pages du catalogue (pour Google et pour les visiteurs)
	page = strings.Replace(page, `<span data-i18n="marks">`, `<span><a href="logiciels/" data-i18n="allsw">Tous les logiciels</a>`+map[bool]string{true: ` · <a href="` + repo + `" rel="noopener" data-i18n="src">Code source</a>`, false: ""}[repo != ""]+`</span>
  <span data-i18n="marks">`, 1)
	if err := write("index.html", []byte(page)); err != nil {
		return err
	}
	for _, f := range []string{"app.js", "favicon.svg"} {
		b, _ := fs.ReadFile(webFS, "web/"+f)
		if err := write(f, b); err != nil {
			return err
		}
	}
	// données publiques + réglages du mode statique
	st, _ := json.Marshal(map[string]string{"form": form, "repo": repo})
	data := strings.TrimSuffix(string(s.store.PublicData()), ";") + ";\nwindow.INSTALYO_STATIC=" + string(st) + ";\n"
	if err := write("data.js", []byte(data)); err != nil {
		return err
	}
	if err := write("stub.js", s.stubJS); err != nil {
		return err
	}
	// icônes réellement utilisées
	n := 0
	for _, a := range s.store.Site().Apps {
		if a.Icon == "" || a.Hidden {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.store.dir, "icons", filepath.Base(a.Icon)))
		if err != nil {
			continue
		}
		if err := write(filepath.Join("icons", filepath.Base(a.Icon)), b); err != nil {
			return err
		}
		n++
	}
	// fichiers de vérification (Google Search Console, Bing…) déposés dans data/public : copiés tels quels à la racine
	if ents, err := os.ReadDir(filepath.Join(s.store.dir, "public")); err == nil {
		rePub := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,80}\.(html|txt|xml)$`)
		for _, e := range ents {
			if !e.Type().IsRegular() || !rePub.MatchString(e.Name()) || e.Name() == "index.html" || e.Name() == "sitemap.xml" || e.Name() == "robots.txt" {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(s.store.dir, "public", e.Name())); err == nil && len(b) < 64<<10 {
				write(e.Name(), b)
			}
		}
	}
	pages, err := writeSEO(s, dir, base)
	if err != nil {
		return err
	}
	robots := "User-agent: *\nAllow: /\n"
	if base != "" {
		robots += "Sitemap: " + base + "sitemap.xml\n"
	}
	write("robots.txt", []byte(robots))
	write(".nojekyll", nil) // GitHub Pages : servir les fichiers tels quels
	if cname != "" {
		write("CNAME", []byte(cname+"\n"))
	}
	log.Printf("site statique écrit dans %s (%d logos, %d pages logiciels/packs, adresse %q, formulaire : %s)", dir, n, pages, base, map[bool]string{true: form, false: "non configuré"}[form != ""])
	return nil
}
