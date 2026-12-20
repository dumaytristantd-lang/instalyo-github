// Serveur Instalyo : un seul exécutable qui sert le site, le catalogue, les demandes
// d'ajout, les e-mails et l'API d'administration utilisée par Instalyo Admin.
//
//	./instalyo-server                  démarre (données dans ./data)
//	./instalyo-server -data /var/lib/instalyo -addr :8080
//	./instalyo-server -new-token       génère un nouveau jeton administrateur
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web
var webFS embed.FS

//go:embed stub.exe
var stubExe []byte

//go:embed adminui
var adminFS embed.FS

const version = "1.0.0"

type Server struct {
	store   *Store
	mailer  *Mailer
	checker *Checker
	logos   *LogoFetcher
	stubJS  []byte
	started time.Time
	limits  *Limiter
	// localAdmin : test sur un PC uniquement. L'administration s'ouvre sans jeton,
	// mais seulement pour une requête venant de ce PC, vers localhost, depuis la page d'admin elle-même.
	localAdmin bool
	// githubCfg : site publié sur GitHub Pages ; chemin de reglages.json (formulaire, domaine).
	githubCfg string
}

func localHost(h string) bool {
	host, _, err := net.SplitHostPort(h)
	if err != nil {
		host = h
	}
	return host == "localhost" || host == "127.0.0.1" || host == "[::1]" || host == "::1"
}

// Requête « locale de confiance » : depuis ce PC, Host local (bloque le DNS rebinding),
// et pas envoyée par un autre site (en-tête Origin absent ou identique).
func (s *Server) trustedLocal(r *http.Request) bool {
	if !s.localAdmin || !isLoopback(r) || !localHost(r.Host) {
		return false
	}
	if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
		return false
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	return true
}

func (s *Server) serveAdminUI(w http.ResponseWriter, r *http.Request) {
	if !s.localAdmin || !isLoopback(r) || !localHost(r.Host) {
		http.NotFound(w, r)
		return
	}
	switch r.URL.Path {
	case "/admin", "/admin/":
		if r.URL.Path == "/admin" {
			http.Redirect(w, r, "/admin/", http.StatusFound)
			return
		}
		b, _ := adminFS.ReadFile("adminui/index.html")
		b = bytes.Replace(b, []byte("__LOCAL_KEY__"), []byte("direct"), 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	case "/admin/admin.js":
		b, _ := adminFS.ReadFile("adminui/admin.js")
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	default:
		http.NotFound(w, r)
	}
}

// ---------- limiteur de débit (anti-spam, anti-force brute) ----------

type Limiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func (l *Limiter) Allow(key string, max int, per time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	h := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < per {
			h = append(h, t)
		}
	}
	if len(h) >= max {
		l.hits[key] = h
		return false
	}
	l.hits[key] = append(h, now)
	return true
}

func (l *Limiter) Count(key string, per time.Duration) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, t := range l.hits[key] {
		if time.Since(t) < per {
			n++
		}
	}
	return n
}

func (l *Limiter) Add(key string) {
	l.mu.Lock()
	l.hits[key] = append(l.hits[key], time.Now())
	l.mu.Unlock()
}

func (l *Limiter) gc() {
	for range time.Tick(10 * time.Minute) {
		l.mu.Lock()
		for k, v := range l.hits {
			if len(v) == 0 || time.Since(v[len(v)-1]) > time.Hour {
				delete(l.hits, k)
			}
		}
		l.mu.Unlock()
	}
}

// ---------- utilitaires HTTP ----------

// Adresse IP du visiteur. X-Forwarded-For n'est lu que si le serveur est derrière
// un proxy de confiance (sinon n'importe qui pourrait se faire passer pour une autre IP).
func (s *Server) clientIP(r *http.Request) string {
	if s.store.Config().TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func isLoopback(r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) isHTTPS(r *http.Request) bool {
	return r.TLS != nil || (s.store.Config().TrustProxy && r.Header.Get("X-Forwarded-Proto") == "https")
}

func writeJSONResp(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSONResp(w, code, map[string]string{"error": msg})
}

func decodeBody(w http.ResponseWriter, r *http.Request, max int64, v any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return errors.New("Content-Type application/json attendu")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, max))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("requête invalide")
	}
	return nil
}

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	"font-src 'self' https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; " +
	"base-uri 'none'; form-action 'self'; object-src 'none'"

func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if s.isHTTPS(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		defer func() {
			if e := recover(); e != nil {
				log.Printf("panique %s %s : %v", r.Method, r.URL.Path, e)
				fail(w, 500, "erreur interne")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ---------- authentification administrateur ----------

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.trustedLocal(r) {
			next(w, r)
			return
		}
		cfg := s.store.Config()
		ip := s.clientIP(r)
		if !s.isHTTPS(r) && !isLoopback(r) && !cfg.AdminAllowHTTP {
			fail(w, 403, "l'administration exige HTTPS (voir LISEZMOI : HTTPS avec Caddy)")
			return
		}
		if s.limits.Count("authfail:"+ip, 15*time.Minute) >= 10 {
			fail(w, 429, "trop d'essais : réessayez dans 15 minutes")
			return
		}
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		want := cfg.AdminTokenHash
		if tok == "" || want == "" || subtle.ConstantTimeCompare([]byte(hashToken(tok)), []byte(want)) != 1 {
			s.limits.Add("authfail:" + ip)
			log.Printf("échec d'authentification administrateur depuis %s", ip)
			time.Sleep(400 * time.Millisecond)
			fail(w, 401, "jeton administrateur invalide")
			return
		}
		next(w, r)
	}
}

// ---------- routes publiques ----------

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	b, _ := webFS.ReadFile("web/index.html")
	s.store.Count("view")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

func (s *Server) serveDataJS(w http.ResponseWriter, r *http.Request) {
	b := s.store.PublicData()
	etag := fmt.Sprintf(`"%x"`, md5.Sum(b))
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(304)
		return
	}
	w.Write(b)
}

func (s *Server) serveStubJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(s.stubJS)
}

func (s *Server) serveIcon(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !reIcon.MatchString("/icons/" + name) {
		http.NotFound(w, r)
		return
	}
	ct := map[string]string{"png": "image/png", "jpg": "image/jpeg", "webp": "image/webp"}[name[strings.LastIndex(name, ".")+1:]]
	f, err := os.Open(filepath.Join(s.store.dir, "icons", name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=604800, immutable")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	io.Copy(w, f)
}

type reqIn struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Cat     string `json:"cat"`
	Why     string `json:"why"`
	Email   string `json:"email"`
	Website string `json:"website"` // pot de miel : rempli seulement par les robots
	T       int64  `json:"t"`       // durée de remplissage du formulaire, en ms
}

func (s *Server) postRequest(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	// 30 essais / 10 min (les fautes de frappe ne bloquent pas un visiteur honnête),
	// puis 5 demandes réellement enregistrées / 10 min et 200 / jour au total.
	if !s.limits.Allow("try:"+ip, 30, 10*time.Minute) {
		fail(w, 429, "trop d'essais, réessayez dans quelques minutes")
		return
	}
	var in reqIn
	if err := decodeBody(w, r, 8<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if in.Website != "" || (in.T > 0 && in.T < 2500) {
		writeJSONResp(w, 201, map[string]bool{"ok": true}) // robot : on fait semblant
		return
	}
	req := Request{ID: newID(), Name: clean(in.Name, 80, false), URL: clean(in.URL, 300, false),
		Cat: clean(in.Cat, 32, false), Why: clean(in.Why, 500, true), Status: "nouvelle", At: time.Now().UnixMilli()}
	email, ok := validEmail(strings.TrimSpace(in.Email))
	switch {
	case len([]rune(req.Name)) < 2:
		fail(w, 400, "indiquez le nom du logiciel")
		return
	case !webURL(req.URL):
		fail(w, 400, "indiquez l'adresse du site officiel (https://…)")
		return
	case !ok:
		fail(w, 400, "indiquez une adresse e-mail valide")
		return
	}
	req.Email = email
	site := s.store.Site()
	known := req.Cat == "autre"
	for _, c := range site.Categories {
		known = known || c.ID == req.Cat
	}
	if !known {
		req.Cat = "autre"
	}
	for _, a := range site.Apps {
		if strings.EqualFold(a.N, req.Name) && !a.Hidden {
			fail(w, 409, a.N+" est déjà dans le catalogue")
			return
		}
	}
	if !s.limits.Allow("req:"+ip, 5, 10*time.Minute) || !s.limits.Allow("req:all", 200, 24*time.Hour) {
		fail(w, 429, "trop de demandes, réessayez plus tard")
		return
	}
	if err := s.store.AddRequest(req); err != nil {
		code := 500
		if errors.Is(err, errDuplicate) {
			code = 409
		}
		fail(w, code, err.Error())
		return
	}
	s.mailer.NewRequest(req)
	writeJSONResp(w, 201, map[string]bool{"ok": true})
}

func (s *Server) postInstallerStat(w http.ResponseWriter, r *http.Request) {
	if s.limits.Allow("inst:"+s.clientIP(r), 30, time.Hour) {
		s.store.Count("installer")
	}
	w.WriteHeader(204)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSONResp(w, 200, map[string]any{"ok": true, "version": version})
}

// ---------- routes d'administration ----------

type smtpOut struct {
	SMTPConf
	HasPass bool `json:"hasPass"`
}

func (s *Server) adminState(w http.ResponseWriter, r *http.Request) {
	cfg := s.store.Config()
	sm := smtpOut{SMTPConf: cfg.SMTP, HasPass: cfg.SMTP.Pass != ""}
	sm.Pass = "" // le mot de passe ne ressort jamais du serveur
	s.mailer.mu.Lock()
	last := s.mailer.Last
	s.mailer.mu.Unlock()
	writeJSONResp(w, 200, map[string]any{
		"version": version, "started": s.started, "logosBusy": s.logos.Busy(), "site": s.store.Site(), "requests": s.store.Requests(),
		"smtp": sm, "mailLast": last, "stats": s.store.StatsCopy(), "check": s.checker.Report(),
		"settings": map[string]any{"publicUrl": cfg.PublicURL, "autoUpdate": cfg.AutoUpdate, "hasGithubToken": cfg.GitHubToken != "", "trustProxy": cfg.TrustProxy},
		"github":   s.readGithubCfg(),
	})
}

// Réglages du site publié sur GitHub Pages (fichier reglages.json du dépôt).
type githubSettings struct {
	Formulaire string `json:"formulaire"`
	Domaine    string `json:"domaine"`
	Pub        string `json:"pub,omitempty"`     // AdSense : ca-pub-XXXXXXXXXXXXXXXX
	Slot       string `json:"slot,omitempty"`    // AdSense : identifiant du bloc d'annonces
	Stats      string `json:"stats,omitempty"`   // GoatCounter : nom du compte (xxx.goatcounter.com)
	GA         string `json:"ga,omitempty"`      // Google Analytics 4 : G-XXXXXXXXXX (cookies, après accord)
	Don        string `json:"don,omitempty"`     // lien de don (Ko-fi, PayPal…)
	Editeur    string `json:"editeur,omitempty"` // mentions légales
	Contact    string `json:"contact,omitempty"` // mentions légales
}

// validDonURL : un lien https simple vers une page de dons (Ko-fi, PayPal.me, Liberapay, Buy Me a Coffee…).
func validDonURL(u string) bool {
	if len(u) > 200 || !httpsURL(u) || strings.ContainsAny(u, " \"'<>\\") {
		return false
	}
	p, err := url.Parse(u)
	return err == nil && p.Host != "" && p.User == nil
}

var (
	reAdPub  = regexp.MustCompile(`^ca-pub-[0-9]{10,20}$`)
	reAdSlot = regexp.MustCompile(`^[0-9]{6,15}$`)
)

func (s *Server) readGithubCfg() *githubSettings {
	if s.githubCfg == "" {
		return nil
	}
	g := &githubSettings{}
	if b, err := os.ReadFile(s.githubCfg); err == nil {
		json.Unmarshal(b, g)
	}
	return g
}

func (s *Server) adminPutGithub(w http.ResponseWriter, r *http.Request) {
	if s.githubCfg == "" {
		fail(w, 404, "réglage réservé au site publié sur GitHub")
		return
	}
	var in githubSettings
	if err := decodeBody(w, r, 2<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	in.Formulaire = strings.TrimSpace(in.Formulaire)
	in.Domaine = strings.ToLower(strings.TrimSpace(in.Domaine))
	in.Domaine = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(in.Domaine, "https://"), "http://"), "/")
	if in.Formulaire != "" && (!httpsURL(in.Formulaire) || len(in.Formulaire) > 200) {
		fail(w, 400, "l'adresse du formulaire doit commencer par https:// (ex. https://formspree.io/f/xxxxxxx)")
		return
	}
	in.Pub, in.Slot = strings.TrimSpace(in.Pub), strings.TrimSpace(in.Slot)
	if strings.HasPrefix(in.Pub, "pub-") {
		in.Pub = "ca-" + in.Pub
	}
	if in.Pub != "" && !reAdPub.MatchString(in.Pub) {
		fail(w, 400, "identifiant AdSense invalide (ex. ca-pub-1234567890123456)")
		return
	}
	in.Stats = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(in.Stats)), "https://"), "http://"), "/")
	in.Stats = strings.TrimSuffix(in.Stats, ".goatcounter.com")
	if in.Stats != "" && !reStatsCode.MatchString(in.Stats) {
		fail(w, 400, "compte GoatCounter invalide (ex. instalyo)")
		return
	}
	in.Don = strings.TrimSpace(in.Don)
	if in.Don != "" && !validDonURL(in.Don) {
		fail(w, 400, "lien de don invalide : une adresse https:// (ex. https://ko-fi.com/votrenom)")
		return
	}
	in.GA = strings.ToUpper(strings.TrimSpace(in.GA))
	if in.GA != "" && !reGA.MatchString(in.GA) {
		fail(w, 400, "identifiant Google Analytics invalide (ex. G-ABC123DEF4)")
		return
	}
	in.Editeur, in.Contact = strings.TrimSpace(in.Editeur), strings.TrimSpace(in.Contact)
	if len([]rune(in.Editeur)) > 80 || strings.ContainsAny(in.Editeur, "<>\r\n") {
		fail(w, 400, "nom de l'éditeur trop long ou invalide")
		return
	}
	if _, ok := validEmail(in.Contact); in.Contact != "" && !ok {
		fail(w, 400, "adresse de contact invalide")
		return
	}
	if in.Slot != "" && !reAdSlot.MatchString(in.Slot) {
		fail(w, 400, "identifiant de bloc d'annonces invalide (des chiffres, ex. 1234567890)")
		return
	}
	if in.Domaine != "" && !reDomain.MatchString(in.Domaine) {
		fail(w, 400, "nom de domaine invalide (ex. instalyo.com)")
		return
	}
	b, _ := json.MarshalIndent(in, "", "  ")
	tmp := s.githubCfg + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := os.Rename(tmp, s.githubCfg); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSONResp(w, 200, in)
}

func (s *Server) adminPutSite(w http.ResponseWriter, r *http.Request) {
	var st Site
	if err := decodeBody(w, r, 4<<20, &st); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if st.Updated == "" {
		st.Updated = today()
	}
	if err := s.store.SetSite(st); err != nil {
		fail(w, 400, err.Error())
		return
	}
	log.Printf("catalogue / apparence modifiés par l'administrateur (%s)", s.clientIP(r))
	s.logos.FillMissing(nil, false) // logos des nouveaux logiciels, en arrière-plan
	writeJSONResp(w, 200, s.store.Site())
}

func (s *Server) adminPutSMTP(w http.ResponseWriter, r *http.Request) {
	var in SMTPConf
	if err := decodeBody(w, r, 8<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	in.Host = clean(in.Host, 120, false)
	in.User = clean(in.User, 120, false)
	if in.Host != "" {
		if strings.ContainsAny(in.Host, " /:@") {
			fail(w, 400, "serveur SMTP invalide (nom d'hôte seul, sans port)")
			return
		}
		if in.Port < 1 || in.Port > 65535 {
			fail(w, 400, "port invalide")
			return
		}
		if in.Security != "starttls" && in.Security != "tls" && in.Security != "none" {
			fail(w, 400, "sécurité : starttls, tls ou none")
			return
		}
		if _, ok := validEmail(in.From); !ok {
			fail(w, 400, "adresse d'expédition invalide")
			return
		}
		if in.AdminTo != "" {
			if _, ok := validEmail(in.AdminTo); !ok {
				fail(w, 400, "adresse administrateur invalide")
				return
			}
		}
	}
	err := s.store.UpdateConfig(func(c *Config) error {
		if in.Pass == "" { // champ vide = garder l'ancien mot de passe
			in.Pass = c.SMTP.Pass
		}
		if in.Pass == "\x00clear" {
			in.Pass = ""
		}
		c.SMTP = in
		return nil
	})
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSONResp(w, 200, map[string]bool{"ok": true})
}

func (s *Server) adminTestSMTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		To string `json:"to"`
	}
	if err := decodeBody(w, r, 1<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	err := sendMail(s.store.Config().SMTP, in.To, "Test Instalyo", "Ceci est un e-mail de test envoyé depuis Instalyo Admin.\nSi vous le lisez, le service e-mail fonctionne.")
	s.mailer.record(err)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	writeJSONResp(w, 200, map[string]bool{"ok": true})
}

func (s *Server) adminPutSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		PublicURL   string  `json:"publicUrl"`
		AutoUpdate  bool    `json:"autoUpdate"`
		GitHubToken *string `json:"githubToken"`
	}
	if err := decodeBody(w, r, 4<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	in.PublicURL = strings.TrimRight(strings.TrimSpace(in.PublicURL), "/")
	if in.PublicURL != "" && !webURL(in.PublicURL) {
		fail(w, 400, "adresse publique invalide")
		return
	}
	err := s.store.UpdateConfig(func(c *Config) error {
		c.PublicURL, c.AutoUpdate = in.PublicURL, in.AutoUpdate
		if in.GitHubToken != nil {
			c.GitHubToken = clean(*in.GitHubToken, 200, false)
		}
		return nil
	})
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSONResp(w, 200, map[string]bool{"ok": true})
}

func (s *Server) adminRequestStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
		Notify bool   `json:"notify"`
	}
	if err := decodeBody(w, r, 1<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if in.Status != "nouvelle" && in.Status != "ajoutée" && in.Status != "refusée" {
		fail(w, 400, "statut invalide")
		return
	}
	req, err := s.store.UpdateRequest(r.PathValue("id"), in.Status)
	if err != nil {
		fail(w, 404, err.Error())
		return
	}
	if in.Notify {
		s.mailer.StatusChanged(req)
	}
	writeJSONResp(w, 200, req)
}

func (s *Server) adminDeleteRequest(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteRequest(r.PathValue("id")); err != nil {
		fail(w, 404, err.Error())
		return
	}
	w.WriteHeader(204)
}

// Icône : PNG, JPEG ou WebP uniquement (pas de SVG, qui peut contenir du script), 512 Ko max.
func (s *Server) adminUploadIcon(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 512<<10))
	if err != nil {
		fail(w, 413, "image trop lourde (512 Ko max)")
		return
	}
	ct := http.DetectContentType(b)
	ext := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}[ct]
	if ext == "" {
		fail(w, 415, "format refusé : PNG, JPEG ou WebP uniquement")
		return
	}
	sum := md5.Sum(b)
	name := hex.EncodeToString(sum[:]) + "." + ext
	if err := os.WriteFile(filepath.Join(s.store.dir, "icons", name), b, 0o640); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSONResp(w, 201, map[string]string{"icon": "/icons/" + name})
}

func (s *Server) adminCheck(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Update bool `json:"update"`
	}
	if err := decodeBody(w, r, 1<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if !s.checker.Run(in.Update) {
		fail(w, 409, "une vérification est déjà en cours")
		return
	}
	writeJSONResp(w, 202, s.checker.Report())
}

// Logos manquants : tous en arrière-plan, ou un seul logiciel tout de suite (key).
func (s *Server) adminLogos(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key string `json:"key"`
		URL string `json:"url"`
	}
	if err := decodeBody(w, r, 2<<10, &in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if in.URL != "" { // logo d'un logiciel en cours de création (pas encore enregistré)
		if !httpsURL(in.URL) {
			fail(w, 400, "le site officiel doit commencer par https://")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		app := App{U: in.URL}
		for _, a := range s.store.Site().Apps { // logiciel existant : son paquet Chocolatey sert de secours
			if in.Key != "" && a.Key == in.Key {
				app.N, app.Ch = a.N, a.Ch
			}
		}
		icon, err := s.logos.Fetch(ctx, app)
		if err != nil {
			fail(w, 404, "logo introuvable : "+err.Error())
			return
		}
		writeJSONResp(w, 200, map[string]string{"icon": icon})
		return
	}
	started, n := s.logos.FillMissing(nil, true)
	if !started {
		fail(w, 409, "une recherche de logos est déjà en cours")
		return
	}
	writeJSONResp(w, 202, map[string]int{"count": n})
}

func (s *Server) adminCheckStatus(w http.ResponseWriter, r *http.Request) {
	writeJSONResp(w, 200, s.checker.Report())
}

type selfItem struct {
	Name   string `json:"name"`
	Level  string `json:"level"` // ok, warn, bad
	Detail string `json:"detail"`
}

func (s *Server) adminSelftest(w http.ResponseWriter, r *http.Request) {
	cfg := s.store.Config()
	site := s.store.Site()
	var out []selfItem
	add := func(name string, ok bool, warnOnly bool, okText, badText string) {
		lvl, d := "ok", okText
		if !ok {
			lvl, d = "bad", badText
			if warnOnly {
				lvl = "warn"
			}
		}
		out = append(out, selfItem{name, lvl, d})
	}
	add("Connexion chiffrée (HTTPS)", s.isHTTPS(r), isLoopback(r), "l'administration passe par HTTPS", "connexion en clair : mettez le serveur derrière HTTPS avant la mise en ligne")
	add("Adresse publique", strings.HasPrefix(cfg.PublicURL, "https://"), true, cfg.PublicURL, "renseignez l'adresse https du site (onglet Réglages)")
	add("Accès admin sans HTTPS", !cfg.AdminAllowHTTP, false, "désactivé", "adminAllowHttp est activé : à désactiver en production")
	add("Jeton administrateur", cfg.AdminTokenHash != "", false, "configuré (stocké sous forme de hachage)", "aucun jeton")
	sm := cfg.SMTP
	add("Service e-mail", sm.Host != "", true, fmt.Sprintf("%s:%d (%s)", sm.Host, sm.Port, sm.Security), "non configuré : aucune confirmation ne sera envoyée")
	if sm.Host != "" {
		add("Chiffrement e-mail", sm.Security != "none", false, sm.Security, "SMTP sans chiffrement : réservé à un relais local")
		s.mailer.mu.Lock()
		last := s.mailer.Last
		s.mailer.mu.Unlock()
		if !last.At.IsZero() {
			add("Dernier envoi d'e-mail", last.Err == "", false, "réussi le "+last.At.Format("02/01 15:04"), last.Err)
		}
	}
	tmp := filepath.Join(s.store.dir, ".write-test")
	werr := os.WriteFile(tmp, []byte("ok"), 0o600)
	os.Remove(tmp)
	add("Dossier de données", werr == nil, false, s.store.dir+" (écriture OK)", fmt.Sprint(werr))
	add("Installateur .exe", len(stubExe) > 100000, false, fmt.Sprintf("lanceur intégré (%d Ko)", len(stubExe)/1024), "lanceur manquant")
	noMethod := 0
	for _, a := range site.Apps {
		if a.W == "" && a.Ch == "" {
			noMethod++
		}
	}
	add("Catalogue", len(site.Apps) > 0 && noMethod == 0, false, fmt.Sprintf("%d logiciels, %d catégories, %d packs", len(site.Apps), len(site.Categories), len(site.Packs)), "logiciels sans méthode d'installation")
	noIcon := 0
	for _, a := range site.Apps {
		if a.Icon == "" {
			noIcon++
		}
	}
	add("Logos", noIcon == 0, true, "tous les logiciels ont un logo",
		fmt.Sprintf("%d logiciel(s) sans logo : recherche automatique en cours ou site sans logo exploitable", noIcon))
	rep := s.checker.Report()
	add("Vérification du catalogue", !rep.Finished.IsZero() && rep.Problems == 0, true,
		"dernière : "+rep.Finished.Format("02/01 15:04")+", aucun problème",
		map[bool]string{true: "jamais lancée", false: fmt.Sprintf("%d problème(s) au dernier contrôle", rep.Problems)}[rep.Finished.IsZero()])
	add("Mise à jour automatique des versions", cfg.AutoUpdate, true, "chaque jour", "désactivée")
	add("Proxy de confiance", cfg.TrustProxy || r.Header.Get("X-Forwarded-For") == "", true,
		map[bool]string{true: "activé (IP lues dans X-Forwarded-For)", false: "pas de proxy détecté"}[cfg.TrustProxy],
		"un proxy est détecté mais trustProxy est désactivé : les limites anti-spam verront l'IP du proxy")
	writeJSONResp(w, 200, out)
}

// ---------- démarrage ----------

func buildStubJS() []byte {
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	zw.Write(stubExe)
	zw.Close()
	return []byte(`window.INSTALYO_STUB="` + base64.StdEncoding.EncodeToString(gz.Bytes()) + `";`)
}

func newToken() string {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		log.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func main() {
	dataDir := flag.String("data", "data", "dossier des données (catalogue, demandes, config)")
	addr := flag.String("addr", "", "adresse d'écoute, ex. :8080 (prioritaire sur config.json)")
	resetToken := flag.Bool("new-token", false, "génère un nouveau jeton administrateur puis quitte")
	refresh := flag.Bool("refresh", false, "met à jour versions et logos du catalogue, puis quitte")
	exportDir := flag.String("export", "", "écrit le site en fichiers statiques dans ce dossier (GitHub Pages), puis quitte")
	formURL := flag.String("form", "", "avec -export : adresse https du service de formulaire (ex. Formspree)")
	cname := flag.String("cname", "", "avec -export : domaine personnalisé (ex. instalyo.com)")
	githubCfg := flag.String("github", "", "avec -local-admin : site publié sur GitHub Pages, chemin de reglages.json")
	localAdmin := flag.Bool("local-admin", false, "TEST SUR UN PC : administration sur http://localhost:PORT/admin/ sans jeton (refusé si le serveur écoute sur le réseau)")
	flag.Parse()

	// Sur GitHub (publication automatique), la mise à jour des versions et des logos se fait sur une copie
	// du catalogue, qui sert ensuite à fabriquer le site : le dépôt n'est jamais modifié, donc plus aucun
	// conflit avec les modifications faites depuis le back-office sur le PC.
	if os.Getenv("GITHUB_ACTIONS") == "true" && (*refresh || *exportDir != "") {
		work := filepath.Join(os.TempDir(), "instalyo-travail")
		if *refresh {
			os.RemoveAll(work)
			if err := os.CopyFS(filepath.Join(work, "data"), os.DirFS(*dataDir)); err != nil {
				log.Fatalf("copie de travail : %v", err)
			}
			if b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Clean(*dataDir)), "reglages.json")); err == nil {
				os.WriteFile(filepath.Join(work, "reglages.json"), b, 0o644)
			}
		}
		if st, err := os.Stat(filepath.Join(work, "data", "site.json")); err == nil && st.Mode().IsRegular() {
			*dataDir = filepath.Join(work, "data")
			log.Printf("GitHub : catalogue de travail %s (le dépôt n'est pas modifié)", *dataDir)
		}
	}

	store, err := OpenStore(*dataDir)
	if err != nil {
		log.Fatalf("données : %v", err)
	}
	cfgNow := store.Config()
	listenAddr := cfgNow.Addr
	if *addr != "" {
		listenAddr = *addr
	}
	if *localAdmin {
		if h, _, err := net.SplitHostPort(listenAddr); err != nil || !localHost(h) {
			log.Fatalf("-local-admin n'est permis que si le serveur écoute sur 127.0.0.1 (ex. -addr 127.0.0.1:8080), jamais sur le réseau")
		}
	}
	batch := *refresh || *exportDir != ""
	if (store.Config().AdminTokenHash == "" || *resetToken) && !(*localAdmin && !*resetToken) && !batch {
		tok := newToken()
		store.UpdateConfig(func(c *Config) error { c.AdminTokenHash = hashToken(tok); return nil })
		fmt.Println("==============================================================")
		fmt.Println(" Jeton administrateur (à coller dans Instalyo Admin) :")
		fmt.Println("   " + tok)
		fmt.Println(" Il n'est affiché qu'une fois et n'est pas enregistré en clair.")
		fmt.Println(" Pour en créer un nouveau : instalyo-server -new-token")
		fmt.Println("==============================================================")
		if *resetToken {
			return
		}
	}

	s := &Server{store: store, started: time.Now(), limits: &Limiter{hits: map[string][]time.Time{}}, localAdmin: *localAdmin}
	if *githubCfg != "" && *localAdmin {
		s.githubCfg = *githubCfg
	}
	s.mailer = &Mailer{store: store}
	s.checker = NewChecker(store)
	s.logos = NewLogoFetcher(store)
	s.stubJS = buildStubJS()
	go s.limits.gc()
	if batch {
		if *refresh {
			refreshAll(s)
		}
		if *exportDir != "" {
			if err := exportStatic(s, *exportDir, *formURL, *cname); err != nil {
				log.Fatalf("export : %v", err)
			}
		}
		return
	}

	static, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.serveIndex)
	mux.HandleFunc("GET /index.html", s.serveIndex)
	mux.Handle("GET /app.js", http.FileServerFS(static))
	mux.Handle("GET /favicon.svg", http.FileServerFS(static))
	mux.Handle("GET /fonts/{name}", http.FileServerFS(static))
	mux.HandleFunc("GET /data.js", s.serveDataJS)
	mux.HandleFunc("GET /stub.js", s.serveStubJS)
	mux.HandleFunc("GET /icons/{name}", s.serveIcon)
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /admin", s.serveAdminUI)
	mux.HandleFunc("GET /admin/", s.serveAdminUI)
	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("User-agent: *\nAllow: /\nDisallow: /api/\n"))
	})
	mux.HandleFunc("POST /api/requests", s.postRequest)
	mux.HandleFunc("POST /api/stats/installer", s.postInstallerStat)

	mux.HandleFunc("GET /api/admin/state", s.admin(s.adminState))
	mux.HandleFunc("PUT /api/admin/site", s.admin(s.adminPutSite))
	mux.HandleFunc("PUT /api/admin/smtp", s.admin(s.adminPutSMTP))
	mux.HandleFunc("POST /api/admin/smtp/test", s.admin(s.adminTestSMTP))
	mux.HandleFunc("PUT /api/admin/settings", s.admin(s.adminPutSettings))
	mux.HandleFunc("PUT /api/admin/github", s.admin(s.adminPutGithub))
	mux.HandleFunc("PUT /api/admin/requests/{id}", s.admin(s.adminRequestStatus))
	mux.HandleFunc("DELETE /api/admin/requests/{id}", s.admin(s.adminDeleteRequest))
	mux.HandleFunc("POST /api/admin/icons", s.admin(s.adminUploadIcon))
	mux.HandleFunc("POST /api/admin/check", s.admin(s.adminCheck))
	mux.HandleFunc("GET /api/admin/check", s.admin(s.adminCheckStatus))
	mux.HandleFunc("POST /api/admin/logos", s.admin(s.adminLogos))
	mux.HandleFunc("GET /api/admin/selftest", s.admin(s.adminSelftest))

	cfg := store.Config()
	listen := cfg.Addr
	if *addr != "" {
		listen = *addr
	}
	srv := &http.Server{
		Addr: listen, Handler: s.secure(mux),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 32 << 10,
	}

	// tâches de fond : statistiques et mise à jour quotidienne des versions
	go func() {
		for range time.Tick(time.Minute) {
			store.SaveStats()
		}
	}()
	go func() { // logos manquants : peu après le démarrage, puis chaque jour
		time.Sleep(20 * time.Second)
		for {
			s.logos.FillMissing(nil, false)
			time.Sleep(24 * time.Hour)
		}
	}()
	go func() {
		time.Sleep(2 * time.Minute)
		for {
			if store.Config().AutoUpdate {
				s.checker.Run(true)
			}
			time.Sleep(24 * time.Hour)
		}
	}()

	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
		<-ch
		store.SaveStats()
		log.Println("arrêt du serveur")
		srv.Close()
	}()

	log.Printf("Instalyo %s — site sur %s (données : %s)", version, listen, store.dir)
	if *localAdmin {
		log.Printf("MODE TEST LOCAL : administration sans jeton sur http://%s/admin/ (uniquement depuis ce PC)", strings.Replace(listen, "127.0.0.1", "localhost", 1))
	}
	if cfg.TLSCert != "" {
		err = srv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
	} else {
		err = srv.ListenAndServe()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
