package main

// Pages fixes pour les moteurs de recherche (site statique), en français et en anglais :
//   logiciel/<nom>/  et en/app/<nom>/     une page par logiciel   (« Installer VLC sur Windows »)
//   pack/<nom>/      et en/pack/<nom>/    une page par pack
//   logiciels/       et en/apps/          la liste complète
//   mentions-legales/, confidentialite/, en/legal/, en/privacy/
//   sitemap.xml      si l'adresse publique du site est connue
// Ces pages n'ont aucun script : chaque bouton renvoie vers l'accueil avec ?l=…, qui coche les logiciels.

import (
	"bytes"
	"html/template"
	"net/url"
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

// Réglages facultatifs des pages fixes.
type seoOpts struct {
	Stats   string // compte GoatCounter (statistiques sans cookies)
	GA      string // Google Analytics 4 (cookies, après accord)
	Editor  string // éditeur du site (mentions légales)
	Contact string // adresse de contact
	Form    bool   // formulaire de demandes actif (Formspree)
	Ads     bool   // publicité active
	EN      enData
}

type enData struct {
	Apps       map[string]string `json:"apps"`
	Categories map[string]string `json:"categories"`
	Packs      map[string]struct {
		Name string `json:"name"`
		Desc string `json:"desc"`
	} `json:"packs"`
}

var reStatsCode = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,39}$`)

var reGA = regexp.MustCompile(`^G-[A-Z0-9]{6,12}$`)

type seoApp struct {
	App
	Slug, Key, CatName, IconRel, Initials, Bg string
	InstallURL                                string
	Winget, Choco                             string
	Related                                   []*seoApp
}

type seoPack struct {
	Pack
	Slug, Keys, InstallURL string
	Items                  []*seoApp
}

type seoCat struct {
	Name string
	Apps []*seoApp
}

type seoPage struct {
	Lang, Title, Desc, Canonical, Alt, AltLang, Root, Home, OG string
	Accent, Dark, SiteName, Updated, Stats, GA                 string
	T                                                          map[string]string
	App                                                        *seoApp
	Pack                                                       *seoPack
	Cats                                                       []seoCat
	Packs                                                      []*seoPack
	Count                                                      int
	Opt                                                        seoOpts
}

// Textes des pages, par langue.
var seoText = map[string]map[string]string{
	"fr": {
		"allApps": "Tous les logiciels", "cookies": "Gérer les cookies", "choose": "Choisir mes logiciels", "home": "Accueil", "apps": "Logiciels",
		"install": "Installer", "onWin": "sur Windows", "with": "avec", "official": "Site officiel ↗", "category": "Catégorie",
		"lastVer": "Dernière version repérée", "checked": "vérifiée le", "system": "Système", "price": "Prix", "free": "Instalyo est gratuit",
		"how": "Comment installer", "step1": "est déjà coché.", "step2": "Ajoutez d'autres logiciels si vous le souhaitez, puis cliquez sur « Créer mon installateur ».",
		"step3": "Lancez le fichier téléchargé : il installe ou met à jour", "step3b": "vers la dernière version stable. Gardez-le : relancé plus tard, il remet tout à jour.",
		"cli": "Ou en ligne de commande", "wg": "Avec winget (inclus dans Windows) :", "ch": "Avec Chocolatey :", "related": "Souvent installés avec",
		"lead2": "Téléchargez %s dans sa dernière version stable, depuis la source officielle, seul ou avec vos autres logiciels en un seul installateur.",
		"packs": "Packs", "pack": "Pack", "packH": "logiciels à installer d'un coup", "packLead": "Installez tous ces logiciels Windows en une seule fois, chacun dans sa dernière version stable.",
		"packBtn": "Installer le pack", "packIn": "Ce que contient le pack", "packMore": "Vous pourrez ajouter ou retirer des logiciels avant de créer votre installateur.",
		"otherPacks": "Autres packs", "nApps": "logiciels", "readyPacks": "Packs prêts à l'emploi",
		"listH": "Les %d logiciels Windows à installer en une fois", "listLead": "Tout le catalogue %s, par catégorie. Chaque logiciel s'installe dans sa dernière version stable, depuis la source officielle.",
		"foot":  "installez vos logiciels Windows en une fois, en dernière version stable, depuis les sources officielles. Les marques citées appartiennent à leurs propriétaires respectifs.",
		"legal": "Mentions légales", "privacy": "Confidentialité", "terms": "Conditions d'utilisation", "other": "English",
	},
	"en": {
		"allApps": "All apps", "cookies": "Cookie settings", "choose": "Choose my apps", "home": "Home", "apps": "Apps",
		"install": "Install", "onWin": "on Windows", "with": "with", "official": "Official site ↗", "category": "Category",
		"lastVer": "Latest version seen", "checked": "checked on", "system": "System", "price": "Price", "free": "Instalyo is free",
		"how": "How to install", "step1": "is already checked.", "step2": "Add other apps if you like, then click “Create my installer”.",
		"step3": "Run the downloaded file: it installs or updates", "step3b": "to the latest stable version. Keep it: run it again later to update everything.",
		"cli": "Or from the command line", "wg": "With winget (built into Windows):", "ch": "With Chocolatey:", "related": "Often installed with",
		"lead2": "Download %s in its latest stable version, from the official source, on its own or together with your other apps in a single installer.",
		"packs": "Packs", "pack": "Pack", "packH": "apps to install in one go", "packLead": "Install all these Windows apps at once, each in its latest stable version.",
		"packBtn": "Install the pack", "packIn": "What's in the pack", "packMore": "You can add or remove apps before creating your installer.",
		"otherPacks": "Other packs", "nApps": "apps", "readyPacks": "Ready-made packs",
		"listH": "%d Windows apps to install in one go", "listLead": "The whole %s catalog, by category. Every app installs in its latest stable version, from the official source.",
		"foot":  "install your Windows apps in one go, in their latest stable version, from official sources. Trademarks belong to their respective owners.",
		"legal": "Legal notice", "privacy": "Privacy", "terms": "Terms of use", "other": "Français",
	},
}

// chemins par langue
var seoPath = map[string]map[string]string{
	"fr": {"app": "logiciel/", "pack": "pack/", "list": "logiciels/", "legal": "mentions-legales/", "privacy": "confidentialite/", "terms": "conditions/"},
	"en": {"app": "en/app/", "pack": "en/pack/", "list": "en/apps/", "legal": "en/legal/", "privacy": "en/privacy/", "terms": "en/terms/"},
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
footer{border-top:1px solid var(--line);padding:24px 0;color:var(--soft);font-size:14px}
footer a{color:var(--soft)}
.legal h2{font-size:21px;margin:30px 0 8px}.legal p,.legal li{color:var(--ink);max-width:46em}
.legal .tw{overflow-x:auto}.legal table{border-collapse:collapse;font-size:14px;margin:6px 0;min-width:640px}.legal th,.legal td{border:1px solid var(--line);padding:8px 10px;text-align:left;vertical-align:top}.legal th{background:var(--card)}`

const seoHead = `{{define "head"}}<!DOCTYPE html>
<html lang="{{.Lang}}"><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; font-src 'self'; img-src 'self' data:{{if .Stats}} https://{{.Stats}}.goatcounter.com{{end}}{{if .GA}} https://*.google-analytics.com https://*.googletagmanager.com{{end}}; {{if or .Stats .GA}}script-src{{if .Stats}} https://gc.zgo.at{{end}}{{if .GA}} 'self' https://www.googletagmanager.com{{end}}; connect-src{{if .Stats}} https://{{.Stats}}.goatcounter.com{{end}}{{if .GA}} https://*.google-analytics.com https://*.analytics.google.com https://*.googletagmanager.com{{end}}; {{end}}base-uri 'none'; form-action 'none'">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title><meta name="description" content="{{.Desc}}">
{{if .Canonical}}<link rel="canonical" href="{{.Canonical}}"><meta property="og:url" content="{{.Canonical}}">{{end}}
{{if .Alt}}<link rel="alternate" hreflang="{{.AltLang}}" href="{{.Alt}}"><link rel="alternate" hreflang="{{.Lang}}" href="{{.Canonical}}">{{end}}
<meta property="og:type" content="website"><meta property="og:site_name" content="{{.SiteName}}"><meta property="og:title" content="{{.Title}}"><meta property="og:description" content="{{.Desc}}">
{{if .OG}}<meta property="og:image" content="{{.OG}}"><meta property="og:image:width" content="1200"><meta property="og:image:height" content="630"><meta name="twitter:card" content="summary_large_image"><meta name="twitter:image" content="{{.OG}}">{{end}}
<meta name="robots" content="index, follow"><link rel="icon" href="{{.Root}}favicon.svg" type="image/svg+xml">
<style>@font-face{font-family:"Inter";font-weight:400;font-display:swap;src:url({{.Root}}fonts/inter-latin-400-normal.woff2) format("woff2")}@font-face{font-family:"Inter";font-weight:600;font-display:swap;src:url({{.Root}}fonts/inter-latin-600-normal.woff2) format("woff2")}@font-face{font-family:"Space Grotesk";font-weight:700;font-display:swap;src:url({{.Root}}fonts/space-grotesk-latin-700-normal.woff2) format("woff2")}
` + seoCSS + `</style>
{{if .Stats}}<script data-goatcounter="https://{{.Stats}}.goatcounter.com/count" async src="https://gc.zgo.at/count.js"></script>{{end}}
{{if .GA}}<script src="{{.Root}}consent.js" data-ga="{{.GA}}" data-privacy="{{.Root}}{{index .T "privacyPath"}}" defer></script>{{end}}</head><body>
<header><div class="w"><a class="brand" href="{{.Home}}"><i></i>{{.SiteName}}</a><nav><a href="{{.Root}}{{index .T "listPath"}}">{{index .T "allApps"}}</a>{{if .Alt}}<a href="{{.Alt}}" hreflang="{{.AltLang}}">{{index .T "other"}}</a>{{end}}<a class="cta" href="{{.Home}}">{{index .T "choose"}}</a></nav></div></header>
<main><div class="w">{{end}}
{{define "foot"}}</div></main>
<footer><div class="w">{{.SiteName}} · {{index .T "foot"}}<br><a href="{{.Root}}{{index .T "legalPath"}}">{{index .T "legal"}}</a> · <a href="{{.Root}}{{index .T "privacyPath"}}">{{index .T "privacy"}}</a> · <a href="{{.Root}}{{index .T "termsPath"}}">{{index .T "terms"}}</a>{{if .GA}} · <a href="#" data-cookies>{{index .T "cookies"}}</a>{{end}}</div></footer>
</body></html>{{end}}
{{define "av"}}<span class="av{{if .S}} s{{end}}" style="background:{{.A.Bg | safeCSS}}">{{if .A.IconRel}}<img src="{{.R}}{{.A.IconRel}}" alt="" loading="lazy">{{else}}{{.A.Initials}}{{end}}</span>{{end}}
{{define "card"}}<a href="{{.R}}{{.P}}{{.A.Slug}}/">{{template "av" (dict "A" .A "S" true "R" .R)}}<span>{{.A.N}}<small>{{.A.D}}</small></span></a>{{end}}`

const seoAppTpl = `{{template "head" .}}{{$t := .T}}{{$r := .Root}}{{$ap := index .T "appPath"}}{{with .App}}
<p class="crumb"><a href="{{$.Home}}">{{index $t "home"}}</a> › <a href="{{$r}}{{index $t "listPath"}}">{{index $t "apps"}}</a> › {{.CatName}}</p>
<div class="top">{{template "av" (dict "A" . "S" false "R" $r)}}<div><h1>{{index $t "install"}} {{.N}} {{index $t "onWin"}}</h1></div></div>
<p class="lead">{{.D}}. {{printf (index $t "lead2") .N}}</p>
<div class="row"><a class="btn" href="{{.InstallURL}}">{{index $t "install"}} {{.N}} {{index $t "with"}} {{$.SiteName}}</a>{{if .U}}<a class="btn g" href="{{.U}}" rel="noopener nofollow">{{index $t "official"}}</a>{{end}}</div>
<div class="facts">
<div><small>{{index $t "category"}}</small>{{.CatName}}</div>
{{if .V}}<div><small>{{index $t "lastVer"}}</small>{{.V}}{{if $.Updated}} <small>{{index $t "checked"}} {{$.Updated}}</small>{{end}}</div>{{end}}
<div><small>{{index $t "system"}}</small>Windows 10 &amp; 11</div>
<div><small>{{index $t "price"}}</small>{{index $t "free"}}</div>
</div>
<h2>{{index $t "how"}} {{.N}}</h2>
<ol class="st"><li>{{.N}} {{index $t "step1"}}</li><li>{{index $t "step2"}}</li><li>{{index $t "step3"}} {{.N}} {{index $t "step3b"}}</li></ol>
{{if or .Winget .Choco}}<h2>{{index $t "cli"}}</h2>
{{if .Winget}}<p style="margin:0">{{index $t "wg"}}</p><pre>{{.Winget}}</pre>{{end}}
{{if .Choco}}<p style="margin:16px 0 0">{{index $t "ch"}}</p><pre>{{.Choco}}</pre>{{end}}{{end}}
{{if .Related}}<h2>{{index $t "related"}} {{.N}}</h2>
<div class="grid">{{range .Related}}{{template "card" (dict "A" . "R" $r "P" $ap)}}{{end}}</div>{{end}}
{{end}}{{template "foot" .}}`

const seoPackTpl = `{{template "head" .}}{{$t := .T}}{{$r := .Root}}{{$ap := index .T "appPath"}}{{with .Pack}}
<p class="crumb"><a href="{{$.Home}}">{{index $t "home"}}</a> › {{index $t "packs"}} › {{.Name}}</p>
<h1>{{index $t "pack"}} {{.Name}} : {{len .Items}} {{index $t "packH"}}</h1>
<p class="lead">{{.Desc}} {{index $t "packLead"}}</p>
<div class="row"><a class="btn" href="{{.InstallURL}}">{{index $t "packBtn"}} {{.Name}}</a></div>
<h2>{{index $t "packIn"}}</h2>
<div class="grid">{{range .Items}}{{template "card" (dict "A" . "R" $r "P" $ap)}}{{end}}</div>
<p style="color:var(--soft);margin-top:18px">{{index $t "packMore"}}</p>
{{end}}{{if .Packs}}<h2>{{index $t "otherPacks"}}</h2><div class="grid">{{range .Packs}}<a href="{{$r}}{{index $t "packPath"}}{{.Slug}}/"><span>{{.Name}}<small>{{len .Items}} {{index $t "nApps"}}</small></span></a>{{end}}</div>{{end}}{{template "foot" .}}`

const seoListTpl = `{{template "head" .}}{{$t := .T}}{{$r := .Root}}{{$ap := index .T "appPath"}}
<p class="crumb"><a href="{{.Home}}">{{index $t "home"}}</a> › {{index $t "apps"}}</p>
<h1>{{printf (index $t "listH") .Count}}</h1>
<p class="lead">{{printf (index $t "listLead") .SiteName}}</p>
{{if .Packs}}<h2>{{index $t "readyPacks"}}</h2><div class="grid">{{range .Packs}}<a href="{{$r}}{{index $t "packPath"}}{{.Slug}}/"><span>{{.Name}}<small>{{len .Items}} {{index $t "nApps"}}</small></span></a>{{end}}</div>{{end}}
<div class="cats">{{range .Cats}}<h2>{{.Name}}</h2><div class="grid">{{range .Apps}}{{template "card" (dict "A" . "R" $r "P" $ap)}}{{end}}</div>{{end}}</div>
{{template "foot" .}}`

const seoLegalTpl = `{{template "head" .}}<div class="legal">{{if eq .Lang "fr"}}
<h1>Mentions légales</h1>
<h2>Éditeur du site</h2>
<p>{{if .Opt.Editor}}Site personnel édité à titre non professionnel par {{.Opt.Editor}}.{{else}}Site personnel édité à titre non professionnel.{{end}}{{if .Opt.Contact}} Contact : <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>.{{end}}</p>
{{if .Opt.Editor}}<p>Directeur de la publication : {{.Opt.Editor}}.</p>{{end}}
<h2>Hébergement</h2>
<p>GitHub Pages, service de GitHub, Inc., 88 Colin P. Kelly Jr. Street, San Francisco, CA 94107, États-Unis. Téléphone : +1 877 448 4820. Site : <a href="https://pages.github.com" rel="noopener">pages.github.com</a>.</p>
<h2>Signaler un contenu</h2>
<p>Pour signaler un contenu illicite, une erreur ou une marque utilisée à tort{{if .Opt.Contact}}, écrivez à <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>{{else}}, utilisez le formulaire du site{{end}}. Chaque signalement est examiné et le contenu en cause est retiré si nécessaire.</p>
<h2>Propriété intellectuelle</h2>
<p>Les textes, la présentation et le code de {{.SiteName}} appartiennent à leur auteur. Le code source est consultable publiquement, mais sa reproduction ou sa réutilisation demande l'accord de l'auteur.</p>
<p>{{.SiteName}} n'héberge aucun logiciel : chaque installation est téléchargée depuis la source officielle de son éditeur, via winget (Microsoft), Chocolatey ou le site de l'éditeur. Les noms, logos et marques cités appartiennent à leurs propriétaires respectifs et ne servent qu'à désigner leurs logiciels.</p>
<h2>Responsabilité</h2>
<p>{{.SiteName}} est fourni gratuitement, tel quel. L'utilisation de chaque logiciel reste soumise à sa propre licence. Voir les <a href="{{.Root}}{{index .T "termsPath"}}">conditions d'utilisation</a>.</p>
{{else}}
<h1>Legal notice</h1>
<h2>Publisher</h2>
<p>{{if .Opt.Editor}}Personal website published on a non-professional basis by {{.Opt.Editor}}.{{else}}Personal website published on a non-professional basis.{{end}}{{if .Opt.Contact}} Contact: <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>.{{end}}</p>
{{if .Opt.Editor}}<p>Publication director: {{.Opt.Editor}}.</p>{{end}}
<h2>Hosting</h2>
<p>GitHub Pages, a service of GitHub, Inc., 88 Colin P. Kelly Jr. Street, San Francisco, CA 94107, USA. Phone: +1 877 448 4820. Website: <a href="https://pages.github.com" rel="noopener">pages.github.com</a>.</p>
<h2>Report content</h2>
<p>To report illegal content, a mistake or a misused trademark{{if .Opt.Contact}}, write to <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>{{else}}, use the site's form{{end}}. Every report is reviewed and the content is removed if needed.</p>
<h2>Intellectual property</h2>
<p>The texts, design and code of {{.SiteName}} belong to their author. The source code is publicly viewable, but copying or reusing it requires the author's permission.</p>
<p>{{.SiteName}} hosts no software: each installation is downloaded from its publisher's official source, through winget (Microsoft), Chocolatey or the publisher's website. Names, logos and trademarks belong to their respective owners and are only used to identify their software.</p>
<h2>Liability</h2>
<p>{{.SiteName}} is provided free of charge, as is. Each app remains subject to its own license. See the <a href="{{.Root}}{{index .T "termsPath"}}">terms of use</a>.</p>
{{end}}</div>{{template "foot" .}}`

const seoPrivacyTpl = `{{template "head" .}}<div class="legal">{{if eq .Lang "fr"}}
<h1>Politique de confidentialité</h1>
<p>{{.SiteName}} collecte le moins de données possible : pas de compte, pas de vente de données{{if not .Opt.Ads}}, pas de publicité{{end}}.</p>
<h2>Responsable du traitement</h2>
<p>{{if .Opt.Editor}}{{.Opt.Editor}}, éditeur du site{{else}}L'éditeur du site{{end}}{{if .Opt.Contact}}, joignable à <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>{{end}}.</p>
<h2>Données traitées</h2>
<div class="tw"><table>
<tr><th>Quoi</th><th>Pourquoi</th><th>Base légale</th><th>Durée</th><th>Qui y a accès</th></tr>
<tr><td>Votre sélection de logiciels et votre langue, gardées dans votre navigateur</td><td>Les retrouver à votre prochaine visite</td><td>Nécessaire au service demandé</td><td>Jusqu'à ce que vous effaciez les données du site</td><td>Personne : rien n'est envoyé</td></tr>
{{if .Opt.Form}}<tr><td>Demande d'ajout : nom et site du logiciel, message, adresse e-mail</td><td>Traiter la demande et vous répondre</td><td>Intérêt légitime : répondre à votre demande</td><td>12 mois après la dernière réponse</td><td>L'éditeur ; Formspree, Inc. (sous-traitant, États-Unis)</td></tr>{{end}}
{{if .Opt.GA}}<tr><td>Mesure d'audience : pages vues, installateurs créés, pays, type d'appareil, identifiant de cookie</td><td>Savoir quelles pages et quels logiciels intéressent les visiteurs</td><td>Votre consentement</td><td>Cookies : 13 mois au plus. Données : 2 mois dans Google Analytics</td><td>L'éditeur ; Google Ireland Limited et Google LLC</td></tr>
<tr><td>Votre choix sur les cookies, gardé dans votre navigateur</td><td>Ne pas vous redemander à chaque page</td><td>Obligation légale de respecter votre choix</td><td>13 mois</td><td>Personne : rien n'est envoyé</td></tr>{{end}}
{{if .Opt.Ads}}<tr><td>Publicité : cookies et identifiants Google AdSense</td><td>Afficher des annonces</td><td>Votre consentement, demandé par le message de Google</td><td>Selon les règles de Google</td><td>Google Ireland Limited et ses partenaires</td></tr>{{end}}
<tr><td>Adresse IP et journaux techniques</td><td>Sécurité et bon fonctionnement de l'hébergement</td><td>Intérêt légitime de l'hébergeur</td><td>Selon les règles de GitHub</td><td>GitHub, Inc. (États-Unis)</td></tr>
</table></div>
<p>L'installateur fonctionne entièrement sur votre ordinateur : il n'envoie rien à {{.SiteName}}.</p>
{{if .Opt.GA}}<h2>Cookies</h2>
<p>Aucun cookie de mesure n'est déposé sans votre accord. Si vous acceptez dans le bandeau, Google Analytics dépose les cookies _ga et _ga_… ; ils ne servent pas à la publicité et les signaux publicitaires de Google sont désactivés. Votre choix est redemandé au bout de 13 mois. Vous pouvez le changer à tout moment avec le lien « Gérer les cookies » en bas de chaque page.</p>{{end}}
<h2>Transferts hors de l'Union européenne</h2>
<p>GitHub{{if .Opt.GA}}, Google{{end}}{{if .Opt.Form}} et Formspree{{end}} peuvent traiter ces données aux États-Unis. Ces transferts reposent sur le Data Privacy Framework UE–États-Unis ou sur les clauses contractuelles types de la Commission européenne, selon le prestataire.</p>
<h2>Vos droits</h2>
<p>Vous pouvez demander l'accès à vos données, leur rectification, leur effacement, la limitation de leur traitement ou leur portabilité, et vous opposer à leur traitement. Vous pouvez retirer votre consentement à tout moment, et donner des directives sur le sort de vos données après votre décès.{{if .Opt.Contact}} Écrivez à <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a> : réponse sous un mois.{{end}}</p>
<p>Si vous estimez que vos droits ne sont pas respectés, vous pouvez adresser une réclamation à la CNIL (<a href="https://www.cnil.fr" rel="noopener">www.cnil.fr</a>).</p>
{{else}}
<h1>Privacy policy</h1>
<p>{{.SiteName}} collects as little data as possible: no account, no selling of data{{if not .Opt.Ads}}, no advertising{{end}}.</p>
<h2>Data controller</h2>
<p>{{if .Opt.Editor}}{{.Opt.Editor}}, the site's publisher{{else}}The site's publisher{{end}}{{if .Opt.Contact}}, reachable at <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>{{end}}.</p>
<h2>Data processed</h2>
<div class="tw"><table>
<tr><th>What</th><th>Why</th><th>Legal basis</th><th>How long</th><th>Who can access it</th></tr>
<tr><td>Your app selection and language, kept in your browser</td><td>Restore them on your next visit</td><td>Needed for the service you asked for</td><td>Until you clear the site's data</td><td>No one: nothing is sent</td></tr>
{{if .Opt.Form}}<tr><td>App suggestion: app name and website, message, e-mail address</td><td>Handle the request and reply to you</td><td>Legitimate interest: replying to your request</td><td>12 months after the last reply</td><td>The publisher; Formspree, Inc. (processor, USA)</td></tr>{{end}}
{{if .Opt.GA}}<tr><td>Audience measurement: page views, installers created, country, device type, cookie identifier</td><td>Learn which pages and apps interest visitors</td><td>Your consent</td><td>Cookies: 13 months at most. Data: 2 months in Google Analytics</td><td>The publisher; Google Ireland Limited and Google LLC</td></tr>
<tr><td>Your cookie choice, kept in your browser</td><td>Not asking again on every page</td><td>Legal obligation to respect your choice</td><td>13 months</td><td>No one: nothing is sent</td></tr>{{end}}
{{if .Opt.Ads}}<tr><td>Advertising: Google AdSense cookies and identifiers</td><td>Show ads</td><td>Your consent, asked by Google's message</td><td>According to Google's rules</td><td>Google Ireland Limited and its partners</td></tr>{{end}}
<tr><td>IP address and technical logs</td><td>Security and operation of the hosting</td><td>The host's legitimate interest</td><td>According to GitHub's rules</td><td>GitHub, Inc. (USA)</td></tr>
</table></div>
<p>The installer runs entirely on your computer: it sends nothing to {{.SiteName}}.</p>
{{if .Opt.GA}}<h2>Cookies</h2>
<p>No measurement cookie is set without your consent. If you accept in the banner, Google Analytics sets the _ga and _ga_… cookies; they are not used for advertising and Google's advertising signals are turned off. You are asked again after 13 months. You can change your choice at any time with the "Cookie settings" link at the bottom of every page.</p>{{end}}
<h2>Transfers outside the European Union</h2>
<p>GitHub{{if .Opt.GA}}, Google{{end}}{{if .Opt.Form}} and Formspree{{end}} may process this data in the United States. These transfers rely on the EU–US Data Privacy Framework or on the European Commission's standard contractual clauses, depending on the provider.</p>
<h2>Your rights</h2>
<p>You can ask to access, correct, erase or port your data, ask to restrict its processing, and object to it. You can withdraw your consent at any time.{{if .Opt.Contact}} Write to <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>: you will get an answer within one month.{{end}}</p>
<p>If you think your rights are not respected, you can lodge a complaint with the French data protection authority, the CNIL (<a href="https://www.cnil.fr" rel="noopener">www.cnil.fr</a>), or with the authority of your country.</p>
{{end}}</div>{{template "foot" .}}`

const seoTermsTpl = `{{template "head" .}}<div class="legal">{{if eq .Lang "fr"}}
<h1>Conditions d'utilisation</h1>
<p>En utilisant {{.SiteName}} ou un installateur créé sur le site, vous acceptez ces conditions.</p>
<h2>Le service</h2>
<p>{{.SiteName}} est un service gratuit qui vous permet de choisir des logiciels Windows et de créer un installateur. Cet installateur les télécharge depuis leurs sources officielles : winget (Microsoft), Chocolatey ou le site de l'éditeur. {{.SiteName}} n'héberge, ne vend et ne modifie aucun logiciel.</p>
<h2>Licences des logiciels installés</h2>
<p>Chaque logiciel reste soumis à la licence de son éditeur. Certains sont payants, ou demandent un compte ou un abonnement.</p>
<p>Pour installer sans interruption, l'installateur accepte en votre nom les contrats de licence des logiciels que vous avez choisis, ainsi que les conditions des sources winget et Microsoft Store. En lançant l'installateur, vous déclarez avoir pris connaissance de ces licences et les accepter. Vous pouvez les consulter sur le site de chaque éditeur, avec le lien « Site officiel » de chaque page logiciel.</p>
<h2>Votre utilisation</h2>
<p>Vous n'installez des logiciels que sur un ordinateur que vous avez le droit d'utiliser ainsi, et vous les utilisez selon leurs licences. Pensez à sauvegarder vos données avant d'installer ou de mettre à jour des logiciels.</p>
<h2>Garantie et responsabilité</h2>
<p>{{.SiteName}} est fourni tel quel, sans garantie. Le contenu et le fonctionnement de chaque logiciel relèvent de son éditeur. Dans les limites permises par la loi, {{.SiteName}} ne peut être tenu responsable des dommages liés à l'installation ou à l'utilisation des logiciels.</p>
<h2>Disponibilité et modifications</h2>
<p>Le site, son catalogue et ces conditions peuvent évoluer ou être interrompus à tout moment. La version en ligne est celle qui s'applique.</p>
<h2>Droit applicable</h2>
<p>Ces conditions sont soumises au droit français.{{if .Opt.Contact}} Pour toute réclamation, écrivez d'abord à <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>.{{end}} À défaut d'accord, les tribunaux français sont compétents, sous réserve des règles qui protègent les consommateurs.</p>
{{else}}
<h1>Terms of use</h1>
<p>By using {{.SiteName}} or an installer created on the site, you accept these terms.</p>
<h2>The service</h2>
<p>{{.SiteName}} is a free service that lets you choose Windows apps and create an installer. The installer downloads them from their official sources: winget (Microsoft), Chocolatey or the publisher's website. {{.SiteName}} hosts, sells and modifies no software.</p>
<h2>Licenses of the installed apps</h2>
<p>Each app remains subject to its publisher's license. Some are paid, or require an account or a subscription.</p>
<p>To install without interruption, the installer accepts on your behalf the license agreements of the apps you chose, as well as the terms of the winget and Microsoft Store sources. By running the installer, you confirm that you have read and accept these licenses. You can read them on each publisher's website, through the "Official website" link on each app page.</p>
<h2>Your use</h2>
<p>You only install apps on a computer you are allowed to use this way, and you use them according to their licenses. Back up your data before installing or updating apps.</p>
<h2>Warranty and liability</h2>
<p>{{.SiteName}} is provided as is, without warranty. The content and behavior of each app are its publisher's responsibility. To the extent permitted by law, {{.SiteName}} cannot be held liable for damage related to installing or using the apps.</p>
<h2>Availability and changes</h2>
<p>The site, its catalog and these terms may change or stop at any time. The online version is the one that applies.</p>
<h2>Governing law</h2>
<p>These terms are governed by French law.{{if .Opt.Contact}} For any complaint, please write first to <a href="mailto:{{.Opt.Contact}}">{{.Opt.Contact}}</a>.{{end}} Failing an agreement, French courts have jurisdiction, subject to the rules that protect consumers.</p>
{{end}}</div>{{template "foot" .}}`

var reHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func hueOf(s string) int {
	h := 0
	for _, r := range s {
		h = (h*31 + int(r)) % 360
	}
	return h
}

// writeSEO écrit les pages fixes. base : adresse publique du site terminée par « / » (vide si inconnue).
func writeSEO(s *Server, dir, base string, opt seoOpts) (int, error) {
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
	for name, src := range map[string]string{"app": seoAppTpl, "pack": seoPackTpl, "list": seoListTpl, "legal": seoLegalTpl, "privacy": seoPrivacyTpl, "terms": seoTermsTpl} {
		template.Must(tpl.New(name).Parse(src))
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
	stats, ga := "", ""
	if reStatsCode.MatchString(opt.Stats) {
		stats = opt.Stats
	}
	if reGA.MatchString(opt.GA) {
		ga = opt.GA
	}
	opt.GA = ga
	var urls []string
	count := 0

	for _, lang := range []string{"fr", "en"} {
		P := seoPath[lang]
		other := map[string]string{"fr": "en", "en": "fr"}[lang]
		T := map[string]string{}
		for k, v := range seoText[lang] {
			T[k] = v
		}
		T["listPath"], T["appPath"], T["packPath"], T["legalPath"], T["privacyPath"], T["termsPath"] = P["list"], P["app"], P["pack"], P["legal"], P["privacy"], P["terms"]
		catName := map[string]string{}
		for _, c := range site.Categories {
			catName[c.ID] = c.Name
			if lang == "en" && opt.EN.Categories[c.ID] != "" {
				catName[c.ID] = opt.EN.Categories[c.ID]
			}
		}
		updated := ""
		if len(site.Updated) == 10 {
			if lang == "fr" {
				updated = site.Updated[8:10] + "/" + site.Updated[5:7] + "/" + site.Updated[0:4]
			} else {
				updated = site.Updated
			}
		}
		var apps []*seoApp
		byKey := map[string]*seoApp{}
		used := map[string]bool{}
		for _, a := range site.Apps {
			if a.Hidden || a.N == "" || (a.W == "" && a.Ch == "") {
				continue
			}
			if lang == "en" && opt.EN.Apps[appKey(a)] != "" {
				a.D = opt.EN.Apps[appKey(a)]
			}
			sa := &seoApp{App: a, CatName: catName[a.Cat], Key: appKey(a)}
			sl := slugify(a.N)
			for i := 2; used[sl]; i++ {
				sl = slugify(a.N) + "-" + itoa(i)
			}
			used[sl] = true
			sa.Slug = sl
			if a.Icon != "" && reIconPath.MatchString(a.Icon) {
				sa.IconRel = strings.TrimPrefix(a.Icon, "/")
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
			switch {
			case reHexColor.MatchString(a.Color):
				sa.Bg = a.Color
			case sa.IconRel != "":
				sa.Bg = "transparent"
			default:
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
			if lang == "en" {
				if t, ok := opt.EN.Packs[p.ID]; ok {
					if t.Name != "" {
						p.Name = t.Name
					}
					if t.Desc != "" {
						p.Desc = t.Desc
					}
				}
			}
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
			sp.Keys = strings.Join(keys, ",")
			packs = append(packs, sp)
		}

		// page : rel = chemin de la page, otherRel = la même page dans l'autre langue
		page := func(title, desc, rel, otherRel string) seoPage {
			depth := strings.Count(rel, "/")
			root := strings.Repeat("../", depth)
			home := root
			if lang == "en" {
				home = root + "?lang=en"
			}
			p := seoPage{Lang: lang, Title: title, Desc: desc, Root: root, Home: home, Accent: accent, Dark: dark, SiteName: name,
				Updated: updated, Stats: stats, GA: ga, T: T, Opt: opt, AltLang: other}
			if otherRel != "" {
				p.Alt = root + otherRel
			}
			if base != "" {
				p.Canonical = base + rel
				p.OG = base + "og.png"
				if otherRel != "" {
					p.Alt = base + otherRel
				}
			}
			return p
		}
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
			count++
			return os.WriteFile(filepath.Join(d, "index.html"), buf.Bytes(), 0o644)
		}
		OP := seoPath[other]
		for _, a := range apps {
			var title, desc string
			if lang == "fr" {
				title = "Installer " + a.N + " sur Windows (dernière version) – " + name
				desc = "Installez " + a.N + " sur Windows 10 et 11 en dernière version stable, depuis la source officielle. " + a.D + "."
			} else {
				title = "Install " + a.N + " on Windows (latest version) – " + name
				desc = "Install " + a.N + " on Windows 10 and 11 in its latest stable version, from the official source. " + a.D + "."
			}
			p := page(title, desc, P["app"]+a.Slug+"/", OP["app"]+a.Slug+"/")
			a.InstallURL = installURL(p.Home, []string{a.Key})
			p.App = a
			if err := render("app", P["app"]+a.Slug+"/", p); err != nil {
				return 0, err
			}
		}
		for i, sp := range packs {
			var title string
			if lang == "fr" {
				title = "Pack " + sp.Name + " : " + itoa(len(sp.Items)) + " logiciels Windows à installer d'un coup – " + name
			} else {
				title = sp.Name + " pack: " + itoa(len(sp.Items)) + " Windows apps to install in one go – " + name
			}
			otherSlug := ""
			if i < len(site.Packs) {
				otherSlug = slugOtherPack(site.Packs, sp.ID, other, opt)
			}
			p := page(title, sp.Desc+" "+T["packLead"], P["pack"]+sp.Slug+"/", OP["pack"]+otherSlug+"/")
			p.Pack = sp
			sp.InstallURL = installURL(p.Home, strings.Split(sp.Keys, ","))
			for _, o := range packs {
				if o != sp {
					p.Packs = append(p.Packs, o)
				}
			}
			if err := render("pack", P["pack"]+sp.Slug+"/", p); err != nil {
				return 0, err
			}
		}
		var lt, ld string
		if lang == "fr" {
			lt = "Les " + itoa(len(apps)) + " logiciels Windows à installer en une fois – " + name
			ld = "Tout le catalogue : navigateurs, messagerie, musique, bureautique, développement, jeux… Chaque logiciel s'installe en dernière version stable."
		} else {
			lt = itoa(len(apps)) + " Windows apps to install in one go – " + name
			ld = "The whole catalog: browsers, messaging, music, office, development, games… Every app installs in its latest stable version."
		}
		lp := page(lt, ld, P["list"], OP["list"])
		lp.Count, lp.Packs = len(apps), packs
		for _, c := range site.Categories {
			sc := seoCat{Name: catName[c.ID]}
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
		if err := render("list", P["list"], lp); err != nil {
			return 0, err
		}
		legalT := map[string]string{"fr": "Mentions légales – " + name, "en": "Legal notice – " + name}[lang]
		privT := map[string]string{"fr": "Confidentialité – " + name, "en": "Privacy – " + name}[lang]
		if err := render("legal", P["legal"], page(legalT, legalT, P["legal"], OP["legal"])); err != nil {
			return 0, err
		}
		if err := render("privacy", P["privacy"], page(privT, privT, P["privacy"], OP["privacy"])); err != nil {
			return 0, err
		}
		termsT := map[string]string{"fr": "Conditions d'utilisation – " + name, "en": "Terms of use – " + name}[lang]
		if err := render("terms", P["terms"], page(termsT, termsT, P["terms"], OP["terms"])); err != nil {
			return 0, err
		}
	}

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
	return count, nil
}

// installURL : l'accueil avec ?l=… qui coche ces logiciels.
func installURL(home string, keys []string) string {
	q := make([]string, len(keys))
	for i, k := range keys {
		q[i] = url.QueryEscape(k)
	}
	sep := "?"
	if strings.Contains(home, "?") {
		sep = "&"
	}
	return home + sep + "l=" + strings.Join(q, ",")
}

// slugOtherPack : l'adresse du même pack dans l'autre langue.
func slugOtherPack(packs []Pack, id, lang string, opt seoOpts) string {
	for _, p := range packs {
		if p.ID != id {
			continue
		}
		if lang == "en" {
			if t, ok := opt.EN.Packs[p.ID]; ok && t.Name != "" {
				return slugify(t.Name)
			}
		}
		return slugify(p.Name)
	}
	return ""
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
