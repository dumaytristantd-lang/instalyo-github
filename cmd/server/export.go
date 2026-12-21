package main

// Mode « site statique » (GitHub Pages, ou tout hébergement de fichiers) :
//   -refresh            met à jour versions et logos, puis quitte
//   -export DOSSIER     écrit le site complet en fichiers fixes
//   -form URL           adresse du service de formulaire (ex. Formspree) pour les demandes d'ajout
//   -cname DOMAINE      domaine personnalisé (fichier CNAME de GitHub Pages)

import (
	"encoding/json"
	"errors"
	"html"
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
	before := versionsOf(s.store.Site())
	defer func() {
		if n, err := recordHistory(s.store.dir, before, versionsOf(s.store.Site()), time.Now()); err != nil {
			log.Printf("historique des versions : %v", err)
		} else if n > 0 {
			log.Printf("historique des versions : %d nouveauté(s)", n)
		}
	}()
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
	// publicité AdSense (facultative) : réglée dans reglages.json, à côté du dossier data
	var ads struct {
		Pub     string `json:"pub"`
		Slot    string `json:"slot"`
		Stats   string `json:"stats"`
		GA      string `json:"ga"`
		Don     string `json:"don"`
		Editeur string `json:"editeur"`
		Contact string `json:"contact"`
	}
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Clean(s.store.dir)), "reglages.json")); err == nil {
		json.Unmarshal(b, &ads)
	}
	if !reAdPub.MatchString(ads.Pub) || !reAdSlot.MatchString(ads.Slot) {
		ads.Pub, ads.Slot = "", ""
	}
	script, frame, img := "'self'", "", "'self' data:"
	adTag := ""
	if !reStatsCode.MatchString(ads.Stats) {
		ads.Stats = ""
	}
	if ads.Stats != "" { // statistiques GoatCounter, sans cookie
		script += " https://gc.zgo.at"
		connect += " https://" + ads.Stats + ".goatcounter.com"
		img += " https://" + ads.Stats + ".goatcounter.com"
		adTag += `<script data-goatcounter="https://` + ads.Stats + `.goatcounter.com/count" async src="https://gc.zgo.at/count.js"></script>` + "\n"
	}
	if !reGA.MatchString(ads.GA) {
		ads.GA = ""
	}
	if !validDonURL(ads.Don) {
		ads.Don = ""
	}
	if ads.GA != "" { // Google Analytics : chargé par consent.js seulement après accord du visiteur
		g := " https://*.google-analytics.com https://*.analytics.google.com https://*.googletagmanager.com"
		script += " https://www.googletagmanager.com"
		connect += g
		img += g
		adTag += `<script src="consent.js" data-ga="` + ads.GA + `" data-privacy="confidentialite/" data-privacy-en="en/privacy/" defer></script>` + "\n"
	}
	if ads.Pub != "" {
		// domaines exigés par Google pour afficher les annonces (et le message de consentement RGPD)
		g := " https://pagead2.googlesyndication.com https://*.googlesyndication.com https://*.doubleclick.net https://*.google.com https://*.gstatic.com https://*.adtrafficquality.google https://fundingchoicesmessages.google.com"
		script += g
		connect += g
		frame = "; frame-src" + g
		img = "'self' data: https:"
		adTag += `<script async src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=` + ads.Pub + `" crossorigin="anonymous"></script>` + "\n"
	}
	meta := `<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src ` + script + `; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src ` + img + `; connect-src ` + connect + frame + `; base-uri 'none'; form-action 'self'; object-src 'none'">` + "\n" + `<meta name="referrer" content="strict-origin-when-cross-origin">` + "\n" + adTag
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
		// nom du site pour Google (pris en compte sur un domaine ou un sous-domaine, pas sur un sous-dossier github.io)
		siteName := "Instalyo"
		if n := s.store.Site().Theme.SiteName; n != "" {
			siteName = strings.ToUpper(n[:1]) + n[1:]
		}
		ld, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@type": "WebSite", "name": siteName, "alternateName": []string{siteName + " – installateur de logiciels Windows"}, "url": base})
		extra += `<meta property="og:site_name" content="` + html.EscapeString(siteName) + `">` + "\n" +
			`<script type="application/ld+json">` + strings.ReplaceAll(string(ld), "<", `\u003c`) + `</script>` + "\n"
		extra += `<link rel="canonical" href="` + base + `">` + "\n" + `<meta property="og:url" content="` + base + `">` + "\n" +
			`<meta property="og:image" content="` + base + `og.png"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="630">` + "\n" +
			`<meta name="twitter:card" content="summary_large_image"><meta name="twitter:image" content="` + base + `og.png">` + "\n" +
			`<link rel="alternate" hreflang="fr" href="` + base + `?lang=fr"><link rel="alternate" hreflang="en" href="` + base + `?lang=en"><link rel="alternate" hreflang="x-default" href="` + base + `">` + "\n"
	}
	page := strings.Replace(string(idx), `<meta name="viewport"`, extra+`<meta name="viewport"`, 1)
	// liens fixes vers les pages du catalogue (pour Google et pour les visiteurs)
	page = strings.Replace(page, `<span data-i18n="marks">`, `<span><a href="logiciels/" data-i18n="allsw" id="allLink">Tous les logiciels</a> · <a href="guides/" data-g="hub" data-x="guides">Guides</a> · <a href="nouveautes/" data-g="news" data-x="newsN">Nouveautés</a>`+map[bool]string{true: ` · <a href="` + repo + `" rel="noopener" data-i18n="src">Code source</a>`, false: ""}[repo != ""]+` · <a href="mentions-legales/" id="legalLink" data-i18n="legal">Mentions légales</a> · <a href="confidentialite/" id="privLink" data-i18n="priv">Confidentialité</a> · <a href="conditions/" id="termsLink" data-i18n="terms">Conditions d'utilisation</a>`+map[bool]string{true: ` · <a href="#" data-cookies data-i18n="cookies">Gérer les cookies</a>`, false: ""}[ads.GA != ""]+`</span>
  <span data-i18n="marks">`, 1)
	// accueil : liens vers les pages « alternatives gratuites à … »
	var altLinks []altEntry
	if b, err := os.ReadFile(filepath.Join(s.store.dir, "alternatives.json")); err == nil {
		json.Unmarshal(b, &altLinks)
	}
	if len(altLinks) > 0 {
		var ab strings.Builder
		ab.WriteString(`<style>.altc{display:flex;flex-wrap:wrap;gap:8px}.altc a{border:var(--bw) solid var(--line);border-radius:999px;padding:8px 14px;text-decoration:none;font-weight:600;background:var(--card)}.altc a:hover{border-color:var(--ink)}</style>` + "\n")
		ab.WriteString(`<section class="sec" id="alternatives"><div class="wrap"><h2 data-i18n="altT">Alternatives gratuites aux logiciels payants</h2><p data-i18n="altP" class="sub">Remplacez Photoshop, Office, WinRAR… par des équivalents gratuits, installés d'un coup.</p><div class="altc">`)
		for _, a := range altLinks {
			if !reSlug.MatchString(a.Slug) || a.Name == "" {
				continue
			}
			ab.WriteString(`<a data-alt="` + a.Slug + `" href="alternative/` + a.Slug + `/">` + html.EscapeString(a.Name) + `</a>`)
		}
		ab.WriteString("</div></div></section>\n\n")
		page = strings.Replace(page, `<section class="sec" id="logiciels">`, ab.String()+`<section class="sec" id="logiciels">`, 1)
	}
	// avant le téléchargement : l'installateur accepte les licences des logiciels pour l'utilisateur
	exeBtn := `<button data-i18n="exe" class="btn mint" id="getExe"`
	if i := strings.Index(page, exeBtn); i >= 0 {
		if j := strings.Index(page[i:], "</button>"); j >= 0 {
			k := i + j + len("</button>")
			page = page[:k] + "\n" + `    <p data-i18n="cgu" style="margin:8px 0 0;font-size:13px;color:var(--soft)">En téléchargeant, vous acceptez les <a href="conditions/">conditions d'utilisation</a> : l'installateur accepte pour vous les licences des logiciels choisis.</p>` + page[k:]
		}
	}
	// sous le formulaire : lien vers la politique de confidentialité
	// (une ligne à part de la liste de conseils, après celle de l'e-mail)
	if i := strings.Index(page, `<p data-i18n="w3"`); i >= 0 {
		if j := strings.Index(page[i:], "</div>"); j >= 0 {
			k := i + j + len("</div>")
			page = page[:k] + `<div><b></b><p data-i18n="w4" style="margin:0"><a href="confidentialite/">Politique de confidentialité</a></p></div>` + page[k:]
		}
	}
	if err := write("index.html", []byte(page)); err != nil {
		return err
	}
	os.MkdirAll(filepath.Join(dir, "fonts"), 0o755)
	if ents, err := fs.ReadDir(webFS, "web/fonts"); err == nil {
		for _, e := range ents {
			b, _ := fs.ReadFile(webFS, "web/fonts/"+e.Name())
			if err := write(filepath.Join("fonts", e.Name()), b); err != nil {
				return err
			}
		}
	}
	for _, f := range []string{"app.js", "extras.js", "qr.js", "guide.js", "consent.js", "favicon.svg", "og.png", "badge-fr.svg", "badge-en.svg", "badge-es.svg", "badge-de.svg"} {
		b, _ := fs.ReadFile(webFS, "web/"+f)
		if err := write(f, b); err != nil {
			return err
		}
	}
	// données publiques + réglages du mode statique
	stm := map[string]any{"form": form, "repo": repo}
	if ads.Stats != "" {
		stm["stats"] = true
	}
	if ads.GA != "" {
		stm["ga"] = true
	}
	if ads.Don != "" {
		stm["don"] = ads.Don
	}
	if ads.Pub != "" {
		stm["ads"] = map[string]string{"pub": ads.Pub, "slot": ads.Slot}
		write("ads.txt", []byte("google.com, "+strings.TrimPrefix(ads.Pub, "ca-")+", DIRECT, f08c47fec0942fa0\n"))
	}
	st, _ := json.Marshal(stm)
	data := strings.TrimSuffix(string(s.store.PublicData()), ";") + ";\nwindow.INSTALYO_STATIC=" + string(st) + ";\n"
	// équivalents Mac (Homebrew) et Linux (Flathub), pour la fenêtre « Installer »
	if pl := loadPlatforms(s.store.dir); len(pl) > 0 {
		short := map[string]map[string]string{}
		for k, p := range pl {
			m := map[string]string{}
			if p.Mac != "" {
				m["m"] = p.Mac
			}
			if p.Linux != "" {
				m["l"] = p.Linux
			}
			short[k] = m
		}
		pb, _ := json.Marshal(short)
		data += "window.INSTALYO_PLAT=" + strings.ReplaceAll(string(pb), "<", `\u003c`) + ";\n"
	}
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
	opt := seoOpts{Stats: ads.Stats, GA: ads.GA, Don: ads.Don, Editor: ads.Editeur, Contact: ads.Contact, Form: form != "", Ads: ads.Pub != "",
		I18N: map[string]enData{}}
	for _, l := range []string{"en", "es", "de"} {
		var t enData
		if b, err := os.ReadFile(filepath.Join(s.store.dir, "i18n-"+l+".json")); err == nil {
			json.Unmarshal(b, &t)
		}
		opt.I18N[l] = t
	}
	if b, err := os.ReadFile(filepath.Join(s.store.dir, "alternatives.json")); err == nil {
		json.Unmarshal(b, &opt.Alts)
	}
	opt.Plat = loadPlatforms(s.store.dir)
	opt.Hist = loadHistory(s.store.dir)
	pages, err := writeSEO(s, dir, base, opt)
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
