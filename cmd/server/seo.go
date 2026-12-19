package main

// Pages fixes pour les moteurs de recherche (site statique) :
//   logiciel/<nom>/   une page par logiciel   (« Installer VLC sur Windows »)
//   pack/<nom>/       une page par pack       (« Pack Gamer »)
//   logiciels/        la liste complète, avec un lien vers chaque page
//   sitemap.xml       si l'adresse publique du site est connue
// Ces pages n'ont aucun script : chaque bouton renvoie vers l'accueil avec ?l=…, qui coche les logiciels.

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var reSlugBad = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	fold := strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
		"î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u", "ÿ", "y", "ñ", "n", "œ", "oe", "æ", "ae")
	var b strings.Builder
	for _, r := range fold.Replace(strings.ToLower(s)) {
		switch r {
		case '+':
			b.WriteString("plus")
		case '#':
			b.WriteString("sharp")
		default:
			b.WriteRune(r)
		}
	}
	out := strings.Trim(reSlugBad.ReplaceAllString(b.String(), "-"), "-")
	if out == "" {
		out = "logiciel"
	}
	return out
}

func appKey(a App) string {
	switch {
	case a.Key != "":
		return a.Key
	case a.W != "":
		return a.W
	}
	return a.Ch
}

type seoApp struct {
	App
	Slug, KeyQ, CatName, IconPath, Initials, Bg string
	Winget, Choco                               string
	Related                                     []*seoApp
}

type seoPack struct {
	Pack
	Slug, KeyQ string
	Items      []*seoApp
}

type seoPage struct {
	Title, Desc, Canonical, Root, Accent, Dark, SiteName, Updated string
	App                                                           *seoApp
	Pack                                                          *seoPack
	Cats                                                          []seoCat
	Packs                                                         []*seoPack
	Count                                                         int
}

type seoCat struct {
	Name string
	Apps []*seoApp
}

const seoCSS = `:root{color-scheme:light dark;--a:{{.Accent}};--d:{{.Dark}};--bg:light-dark(#fff,var(--d));--ink:light-dark(var(--d),#f4f4f4);--soft:light-dark(#5c5c5c,#a3a3a3);--line:light-dark(#e6e6e6,#262626);--card:light-dark(#fafafa,#141414)}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.6 Inter,system-ui,"Segoe UI",sans-serif}
a{color:inherit}.w{max-width:960px;margin:0 auto;padding:0 20px}
header{border-bottom:1px solid var(--line)}header .w{display:flex;align-items:center;gap:16px;height:64px}
.brand{font:700 20px "Space Grotesk",Inter,sans-serif;text-decoration:none;display:flex;align-items:center;gap:10px}
.brand i{width:28px;height:28px;border-radius:8px;background:var(--ink);display:grid;place-items:center}.brand i:after{content:"";width:12px;height:12px;border-radius:3px;background:var(--a)}
header nav{margin-left:auto;display:flex;gap:6px}header nav a{text-decoration:none;padding:8px 12px;border-radius:8px;font-weight:500}
header nav a.cta{background:var(--ink);color:var(--bg)}
main{padding:36px 0 64px}.crumb{font-size:14px;color:var(--soft);margin-bottom:18px}.crumb a{color:var(--soft)}
h1{font:700 clamp(30px,4.4vw,46px)/1.08 "Space Grotesk",Inter,sans-serif;margin:0 0 12px;letter-spacing:-.01em}
h2{font:700 24px/1.2 "Space Grotesk",Inter,sans-serif;margin:40px 0 14px}
.lead{font-size:18px;color:var(--soft);max-width:44em;margin:0 0 22px}
.top{display:flex;gap:20px;align-items:center;margin-bottom:8px}
.av{width:64px;height:64px;border-radius:16px;display:grid;place-items:center;color:#fff;font-weight:700;font-size:22px;flex:none;overflow:hidden}
.av img{width:100%;height:100%;object-fit:contain}.av.s{width:36px;height:36px;border-radius:9px;font-size:13px}
.btn{display:inline-block;background:var(--a);color:#0b0b0b;font-weight:700;text-decoration:none;padding:16px 24px;border-radius:14px;font-size:17px}
.btn.g{background:transparent;color:var(--ink);border:1px solid var(--line);font-weight:600}
.row{display:flex;gap:10px;flex-wrap:wrap;align-items:center}
.facts{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:10px;margin:26px 0 0}
.facts div{border:1px solid var(--line);background:var(--card);border-radius:12px;padding:14px}.facts small{display:block;color:var(--soft);font-size:13px}
pre{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:14px;overflow:auto;font-size:14px;margin:8px 0 0}
ol.st{padding-left:22px}ol.st li{margin:6px 0}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(210px,1fr));gap:8px}
.grid a{display:flex;gap:10px;align-items:center;text-decoration:none;border:1px solid var(--line);border-radius:12px;padding:10px;background:var(--card)}
.grid a span small{display:block;color:var(--soft);font-size:13px;line-height:1.3}
.cats h2{font-size:21px;margin:30px 0 10px}
footer{border-top:1px solid var(--line);padding:24px 0;color:var(--soft);font-size:14px}`

const seoHead = `{{define "head"}}<!DOCTYPE html>
<html lang="fr"><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; base-uri 'none'; form-action 'none'">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title><meta name="description" content="{{.Desc}}">
{{if .Canonical}}<link rel="canonical" href="{{.Canonical}}"><meta property="og:url" content="{{.Canonical}}">{{end}}
<meta property="og:type" content="website"><meta property="og:title" content="{{.Title}}"><meta property="og:description" content="{{.Desc}}">
<meta name="robots" content="index, follow"><link rel="icon" href="{{.Root}}favicon.svg" type="image/svg+xml">
<style>` + seoCSS + `</style></head><body>
<header><div class="w"><a class="brand" href="{{.Root}}"><i></i>{{.SiteName}}</a><nav><a href="{{.Root}}logiciels/">Tous les logiciels</a><a class="cta" href="{{.Root}}">Choisir mes logiciels</a></nav></div></header>
<main><div class="w">{{end}}
{{define "foot"}}</div></main>
<footer><div class="w">{{.SiteName}} · installez vos logiciels Windows en une fois, en dernière version stable, depuis les sources officielles. Les marques citées appartiennent à leurs propriétaires respectifs.</div></footer>
</body></html>{{end}}
{{define "av"}}<span class="av{{if .S}} s{{end}}" style="background:{{.A.Bg | safeCSS}}">{{if .A.IconPath}}<img src="{{.A.IconPath}}" alt="" loading="lazy">{{else}}{{.A.Initials}}{{end}}</span>{{end}}`

const seoAppTpl = `{{template "head" .}}{{with .App}}
<p class="crumb"><a href="{{$.Root}}">Accueil</a> › <a href="{{$.Root}}logiciels/">Logiciels</a> › {{.CatName}}</p>
<div class="top">{{template "av" (dict "A" . "S" false)}}<div><h1>Installer {{.N}} sur Windows</h1></div></div>
<p class="lead">{{.D}}. Téléchargez {{.N}} dans sa dernière version stable, depuis la source officielle, seul ou avec vos autres logiciels en un seul installateur.</p>
<div class="row"><a class="btn" href="{{$.Root}}?l={{.KeyQ}}">Installer {{.N}} avec {{$.SiteName}}</a>{{if .U}}<a class="btn g" href="{{.U}}" rel="noopener nofollow">Site officiel ↗</a>{{end}}</div>
<div class="facts">
<div><small>Catégorie</small>{{.CatName}}</div>
{{if .V}}<div><small>Dernière version repérée</small>{{.V}}{{if $.Updated}} <small>vérifiée le {{$.Updated}}</small>{{end}}</div>{{end}}
<div><small>Système</small>Windows 10 et 11</div>
<div><small>Prix</small>Instalyo est gratuit</div>
</div>
<h2>Comment installer {{.N}}</h2>
<ol class="st"><li>Cliquez sur « Installer {{.N}} avec {{$.SiteName}} » : {{.N}} est déjà coché.</li><li>Ajoutez d'autres logiciels si vous le souhaitez, puis cliquez sur « Créer mon installateur ».</li><li>Lancez le fichier téléchargé : il installe ou met à jour {{.N}} vers la dernière version stable.</li></ol>
{{if or .Winget .Choco}}<h2>Ou en ligne de commande</h2>
{{if .Winget}}<p style="margin:0">Avec winget (inclus dans Windows) :</p><pre>{{.Winget}}</pre>{{end}}
{{if .Choco}}<p style="margin:16px 0 0">Avec Chocolatey :</p><pre>{{.Choco}}</pre>{{end}}{{end}}
{{if .Related}}<h2>Souvent installés avec {{.N}}</h2>
<div class="grid">{{range .Related}}<a href="{{$.Root}}logiciel/{{.Slug}}/">{{template "av" (dict "A" . "S" true)}}<span>{{.N}}<small>{{.D}}</small></span></a>{{end}}</div>{{end}}
{{end}}{{template "foot" .}}`

const seoPackTpl = `{{template "head" .}}{{with .Pack}}
<p class="crumb"><a href="{{$.Root}}">Accueil</a> › Packs › {{.Name}}</p>
<h1>Pack {{.Name}} : {{len .Items}} logiciels à installer d'un coup</h1>
<p class="lead">{{.Desc}} Installez tous ces logiciels Windows en une seule fois, chacun dans sa dernière version stable.</p>
<div class="row"><a class="btn" href="{{$.Root}}?l={{.KeyQ}}">Installer le pack {{.Name}}</a></div>
<h2>Ce que contient le pack</h2>
<div class="grid">{{range .Items}}<a href="{{$.Root}}logiciel/{{.Slug}}/">{{template "av" (dict "A" . "S" true)}}<span>{{.N}}<small>{{.D}}</small></span></a>{{end}}</div>
<p style="color:var(--soft);margin-top:18px">Vous pourrez ajouter ou retirer des logiciels avant de créer votre installateur.</p>
{{end}}{{if .Packs}}<h2>Autres packs</h2><div class="grid">{{range .Packs}}<a href="{{$.Root}}pack/{{.Slug}}/"><span>{{.Name}}<small>{{len .Items}} logiciels</small></span></a>{{end}}</div>{{end}}{{template "foot" .}}`

const seoListTpl = `{{template "head" .}}
<p class="crumb"><a href="{{.Root}}">Accueil</a> › Logiciels</p>
<h1>Les {{.Count}} logiciels Windows à installer en une fois</h1>
<p class="lead">Tout le catalogue {{.SiteName}}, par catégorie. Chaque logiciel s'installe dans sa dernière version stable, depuis la source officielle.</p>
{{if .Packs}}<h2>Packs prêts à l'emploi</h2><div class="grid">{{range .Packs}}<a href="{{$.Root}}pack/{{.Slug}}/"><span>{{.Name}}<small>{{len .Items}} logiciels</small></span></a>{{end}}</div>{{end}}
<div class="cats">{{range .Cats}}<h2>{{.Name}}</h2><div class="grid">{{range .Apps}}<a href="{{$.Root}}logiciel/{{.Slug}}/">{{template "av" (dict "A" . "S" true)}}<span>{{.N}}<small>{{.D}}</small></span></a>{{end}}</div>{{end}}</div>
{{template "foot" .}}`

var reHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func hueOf(s string) int {
	h := 0
	for _, r := range s {
		h = (h*31 + int(r)) % 360
	}
	return h
}

// writeSEO écrit les pages fixes. base : adresse publique du site terminée par « / » (vide si inconnue).
func writeSEO(s *Server, dir, base string) (int, error) {
	site := s.store.Site()
	funcs := template.FuncMap{
		"safeCSS": func(v string) template.CSS { return template.CSS(v) },
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i].(string)] = kv[i+1]
			}
			return m
		},
	}
	tpl := template.Must(template.New("x").Funcs(funcs).Parse(seoHead))
	template.Must(tpl.New("app").Parse(seoAppTpl))
	template.Must(tpl.New("pack").Parse(seoPackTpl))
	template.Must(tpl.New("list").Parse(seoListTpl))

	catName := map[string]string{}
	for _, c := range site.Categories {
		catName[c.ID] = c.Name
	}
	accent, dark := "#b8f5d0", "#0b0b0b"
	if reHexColor.MatchString(site.Theme.Accent) {
		accent = site.Theme.Accent
	}
	if reHexColor.MatchString(site.Theme.Dark) {
		dark = site.Theme.Dark
	}
	name := "Instalyo"
	if site.Theme.SiteName != "" {
		name = strings.ToUpper(site.Theme.SiteName[:1]) + site.Theme.SiteName[1:]
	}
	updated := ""
	if len(site.Updated) == 10 {
		updated = site.Updated[8:10] + "/" + site.Updated[5:7] + "/" + site.Updated[0:4]
	}

	var apps []*seoApp
	byKey := map[string]*seoApp{}
	used := map[string]bool{}
	for _, a := range site.Apps {
		if a.Hidden || a.N == "" || (a.W == "" && a.Ch == "") {
			continue
		}
		sa := &seoApp{App: a, CatName: catName[a.Cat], KeyQ: appKey(a)}
		sl := slugify(a.N)
		for i := 2; used[sl]; i++ {
			sl = slugify(a.N) + "-" + itoa(i)
		}
		used[sl] = true
		sa.Slug = sl
		if a.Icon != "" && reIconPath.MatchString(a.Icon) {
			sa.IconPath = "../../" + strings.TrimPrefix(a.Icon, "/")
		}
		ini := []rune{}
		for _, r := range a.N {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				ini = append(ini, r)
			}
			if len(ini) == 2 {
				break
			}
		}
		sa.Initials = string(ini)
		if reHexColor.MatchString(a.Color) {
			sa.Bg = a.Color
		} else if sa.IconPath != "" {
			sa.Bg = "transparent"
		} else {
			sa.Bg = "hsl(" + itoa(hueOf(appKey(a))) + " 55% 42%)"
		}
		if a.W != "" {
			sa.Winget = "winget install --id " + a.W + " -e"
			if a.MS != 0 {
				sa.Winget += " --source msstore"
			}
		}
		if a.Ch != "" {
			sa.Choco = "choco install " + a.Ch + " -y"
		}
		apps = append(apps, sa)
		byKey[appKey(a)] = sa
	}
	for _, a := range apps {
		for _, b := range apps {
			if b != a && b.Cat == a.Cat && len(a.Related) < 8 {
				a.Related = append(a.Related, b)
			}
		}
	}
	var packs []*seoPack
	for _, p := range site.Packs {
		sp := &seoPack{Pack: p, Slug: slugify(p.Name)}
		var keys []string
		for _, k := range p.Apps {
			if a := byKey[k]; a != nil {
				sp.Items = append(sp.Items, a)
				keys = append(keys, k)
			}
		}
		if len(sp.Items) == 0 {
			continue
		}
		sp.KeyQ = strings.Join(keys, ",")
		packs = append(packs, sp)
	}

	page := func(title, desc, rel string) seoPage {
		p := seoPage{Title: title, Desc: desc, Root: "../../", Accent: accent, Dark: dark, SiteName: name, Updated: updated}
		if base != "" {
			p.Canonical = base + rel
		}
		return p
	}
	var urls []string
	render := func(tname, rel string, data seoPage) error {
		var buf bytes.Buffer
		if err := tpl.ExecuteTemplate(&buf, tname, data); err != nil {
			return err
		}
		d := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		urls = append(urls, rel)
		return os.WriteFile(filepath.Join(d, "index.html"), buf.Bytes(), 0o644)
	}
	for _, a := range apps {
		p := page("Installer "+a.N+" sur Windows (dernière version) – "+name,
			"Installez "+a.N+" sur Windows 10 et 11 en dernière version stable, depuis la source officielle. "+a.D+".", "logiciel/"+a.Slug+"/")
		p.App = a
		if err := render("app", "logiciel/"+a.Slug+"/", p); err != nil {
			return 0, err
		}
	}
	for _, sp := range packs {
		p := page("Pack "+sp.Name+" : "+itoa(len(sp.Items))+" logiciels Windows à installer d'un coup – "+name,
			sp.Desc+" Installez "+itoa(len(sp.Items))+" logiciels Windows en une fois, en dernière version stable.", "pack/"+sp.Slug+"/")
		p.Pack = sp
		for _, o := range packs {
			if o != sp {
				p.Packs = append(p.Packs, o)
			}
		}
		if err := render("pack", "pack/"+sp.Slug+"/", p); err != nil {
			return 0, err
		}
	}
	lp := page("Les "+itoa(len(apps))+" logiciels Windows à installer en une fois – "+name,
		"Tout le catalogue : navigateurs, messagerie, musique, bureautique, développement, jeux… Chaque logiciel s'installe en dernière version stable.", "logiciels/")
	lp.Root, lp.Count, lp.Packs = "../", len(apps), packs
	for _, c := range site.Categories {
		sc := seoCat{Name: c.Name}
		for _, a := range apps {
			if a.Cat == c.ID {
				sc.Apps = append(sc.Apps, a)
			}
		}
		if len(sc.Apps) > 0 {
			sort.SliceStable(sc.Apps, func(i, j int) bool { return strings.ToLower(sc.Apps[i].N) < strings.ToLower(sc.Apps[j].N) })
			lp.Cats = append(lp.Cats, sc)
		}
	}
	if err := renderList(tpl, dir, lp, apps); err != nil {
		return 0, err
	}
	urls = append(urls, "logiciels/")

	if base != "" {
		var sm strings.Builder
		sm.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
		sm.WriteString("<url><loc>" + base + "</loc><priority>1.0</priority></url>\n")
		for _, u := range urls {
			sm.WriteString("<url><loc>" + base + u + "</loc></url>\n")
		}
		sm.WriteString("</urlset>\n")
		if err := os.WriteFile(filepath.Join(dir, "sitemap.xml"), []byte(sm.String()), 0o644); err != nil {
			return 0, err
		}
	}
	return len(urls), nil
}

// La liste est un niveau moins profond : les icônes y sont en « ../icons/… ».
func renderList(tpl *template.Template, dir string, p seoPage, apps []*seoApp) error {
	saved := map[*seoApp]string{}
	for _, a := range apps {
		saved[a] = a.IconPath
		if a.IconPath != "" {
			a.IconPath = strings.TrimPrefix(a.IconPath, "../")
		}
	}
	defer func() {
		for a, v := range saved {
			a.IconPath = v
		}
	}()
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "list", p); err != nil {
		return err
	}
	d := filepath.Join(dir, "logiciels")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d, "index.html"), buf.Bytes(), 0o644)
}

var reIconPath = regexp.MustCompile(`^/icons/[a-f0-9]{32}\.(png|jpg|webp)$`)

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
