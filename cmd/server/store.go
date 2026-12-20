package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

//go:embed seed/site.json
var seedSite []byte

// ---------- modèle ----------

type Theme struct {
	SiteName  string `json:"siteName"`
	HeroTitle string `json:"heroTitle"`
	HeroText  string `json:"heroText"`
	Accent    string `json:"accent"`    // couleur principale (menthe)
	Dark      string `json:"dark"`      // fond des bandeaux sombres, boutons
	Highlight string `json:"highlight"` // barres de progression, focus
	Radius    int    `json:"radius"`    // arrondi des cadres, en px
	Border    int    `json:"border"`    // épaisseur des cadres, en px
	Font      string `json:"font"`      // police des titres
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Pack struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Desc string   `json:"desc"`
	Apps []string `json:"apps"`
}

type App struct {
	Key    string `json:"key"`
	Cat    string `json:"cat"`
	N      string `json:"n"`
	D      string `json:"d"`
	W      string `json:"w,omitempty"`
	MS     int    `json:"ms,omitempty"`
	Ch     string `json:"ch,omitempty"`
	U      string `json:"u,omitempty"`
	V      string `json:"v,omitempty"`
	Icon   string `json:"icon,omitempty"`
	Color  string `json:"color,omitempty"`
	Hidden bool   `json:"hidden,omitempty"`
}

type Site struct {
	Updated    string     `json:"updated"`
	Theme      Theme      `json:"theme"`
	Categories []Category `json:"categories"`
	Packs      []Pack     `json:"packs"`
	Apps       []App      `json:"apps"`
}

type Request struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Cat    string `json:"cat"`
	Why    string `json:"why"`
	Email  string `json:"email"`
	Status string `json:"status"` // nouvelle, ajoutée, refusée
	At     int64  `json:"at"`
}

type SMTPConf struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Security    string `json:"security"` // starttls, tls, none
	User        string `json:"user"`
	Pass        string `json:"pass,omitempty"`
	From        string `json:"from"`
	AdminTo     string `json:"adminTo"`
	NotifyAdmin bool   `json:"notifyAdmin"`
	ConfirmUser bool   `json:"confirmUser"`
	NotifyDone  bool   `json:"notifyDone"`
}

type Config struct {
	Addr           string   `json:"addr"`
	PublicURL      string   `json:"publicUrl"`
	TLSCert        string   `json:"tlsCert"`
	TLSKey         string   `json:"tlsKey"`
	TrustProxy     bool     `json:"trustProxy"`
	AdminAllowHTTP bool     `json:"adminAllowHttp"`
	AdminTokenHash string   `json:"adminTokenSha256"`
	GitHubToken    string   `json:"githubToken,omitempty"`
	AutoUpdate     bool     `json:"autoUpdate"`
	SMTP           SMTPConf `json:"smtp"`
}

type Stats struct {
	Views      map[string]int `json:"views"`
	Installers map[string]int `json:"installers"`
}

// ---------- stockage ----------

type Store struct {
	dir      string
	mu       sync.RWMutex
	site     Site
	requests []Request
	cfg      Config
	stats    Stats
	dataJS   []byte // window.INSTALYO_DATA=… pré-calculé
}

func (s *Store) path(name string) string { return filepath.Join(s.dir, name) }

func readJSON(path string, v any) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(b, v)
}

// Écriture atomique : fichier temporaire puis renommage, pour ne jamais laisser un fichier à moitié écrit.
func writeJSON(path string, v any, perm os.FileMode) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "icons"), 0o750); err != nil {
		return nil, err
	}
	s := &Store{dir: dir}
	ok, err := readJSON(s.path("site.json"), &s.site)
	if err != nil {
		return nil, fmt.Errorf("site.json : %w", err)
	}
	if !ok {
		if err := json.Unmarshal(seedSite, &s.site); err != nil {
			return nil, err
		}
		if err := writeJSON(s.path("site.json"), s.site, 0o640); err != nil {
			return nil, err
		}
	}
	if _, err := readJSON(s.path("requests.json"), &s.requests); err != nil {
		return nil, fmt.Errorf("requests.json : %w", err)
	}
	if _, err := readJSON(s.path("config.json"), &s.cfg); err != nil {
		return nil, fmt.Errorf("config.json : %w", err)
	}
	if _, err := readJSON(s.path("stats.json"), &s.stats); err != nil {
		return nil, fmt.Errorf("stats.json : %w", err)
	}
	if s.stats.Views == nil {
		s.stats.Views = map[string]int{}
	}
	if s.stats.Installers == nil {
		s.stats.Installers = map[string]int{}
	}
	if s.cfg.Addr == "" {
		s.cfg.Addr = ":8080"
	}
	if s.cfg.SMTP.Port == 0 {
		s.cfg.SMTP.Port = 587
		s.cfg.SMTP.Security = "starttls"
		s.cfg.SMTP.NotifyAdmin, s.cfg.SMTP.ConfirmUser, s.cfg.SMTP.NotifyDone = true, true, true
	}
	if err := validateSite(&s.site); err != nil {
		return nil, fmt.Errorf("site.json invalide : %w", err)
	}
	s.rebuildDataJS()
	return s, nil
}

func (s *Store) saveConfig() error { return writeJSON(s.path("config.json"), s.cfg, 0o600) }

// ---------- données publiques ----------

// Seules les données publiques partent vers le navigateur (jamais les demandes ni la config).
func (s *Store) rebuildDataJS() {
	pub := s.site
	pub.Apps = make([]App, 0, len(s.site.Apps))
	for _, a := range s.site.Apps {
		if !a.Hidden {
			pub.Apps = append(pub.Apps, a)
		}
	}
	b, _ := json.Marshal(pub)
	// Neutralise toute séquence qui pourrait sortir du contexte JavaScript.
	r := strings.NewReplacer("<", `\u003c`, ">", `\u003e`, "&", `\u0026`, "\u2028", `\u2028`, "\u2029", `\u2029`)
	js := "window.INSTALYO_DATA=" + r.Replace(string(b)) + ";"
	// traductions facultatives (i18n-en.json, i18n-es.json, i18n-de.json) : uniquement des textes, longueur bornée
	all := map[string]enData{}
	for _, l := range []string{"en", "es", "de"} {
		raw, err := os.ReadFile(s.path("i18n-" + l + ".json"))
		if err != nil || len(raw) >= 512<<10 {
			continue
		}
		var t enData
		if json.Unmarshal(raw, &t) != nil {
			continue
		}
		clip := func(v string, n int) string {
			if r := []rune(v); len(r) > n {
				return string(r[:n])
			}
			return v
		}
		for k, v := range t.Apps {
			t.Apps[k] = clip(v, 200)
		}
		for k, v := range t.Categories {
			t.Categories[k] = clip(v, 60)
		}
		for k, v := range t.Packs {
			v.Name, v.Desc = clip(v.Name, 60), clip(v.Desc, 200)
			t.Packs[k] = v
		}
		all[l] = t
	}
	if en, ok := all["en"]; ok {
		eb, _ := json.Marshal(en)
		js += "\nwindow.INSTALYO_EN=" + r.Replace(string(eb)) + ";"
	}
	if len(all) > 0 {
		ib, _ := json.Marshal(all)
		js += "\nwindow.INSTALYO_I18N=" + r.Replace(string(ib)) + ";"
	}
	s.dataJS = []byte(js)
}

// ---------- validation ----------

var (
	reHex    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	reID     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	reKey    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$`)
	reWinget = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$`)
	reChoco  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	reIcon   = regexp.MustCompile(`^/icons/[a-f0-9]{32}\.(png|jpg|webp)$`)
	fonts    = map[string]bool{"Space Grotesk": true, "Inter": true, "Poppins": true, "Montserrat": true, "Roboto": true, "Outfit": true, "Manrope": true}
)

// Supprime les caractères de contrôle (sauf saut de ligne si autorisé) et coupe à n caractères.
func clean(s string, n int, multiline bool) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	count := 0
	for _, r := range s {
		if count >= n {
			break
		}
		if r == '\n' && multiline {
			b.WriteRune(r)
		} else if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || r == '\uFEFF' {
			continue
		} else {
			b.WriteRune(r)
		}
		count++
	}
	return b.String()
}

func httpsURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && strings.Contains(u.Host, ".") && u.User == nil && len(raw) <= 300
}

func webURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && strings.Contains(u.Host, ".") && u.User == nil && len(raw) <= 300
}

func validEmail(s string) (string, bool) {
	if len(s) > 120 || strings.ContainsAny(s, "\r\n<>\"") {
		return "", false
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || !strings.Contains(s[strings.LastIndex(s, "@")+1:], ".") {
		return "", false
	}
	return a.Address, true
}

func validateSite(st *Site) error {
	t := &st.Theme
	t.SiteName = clean(t.SiteName, 40, false)
	t.HeroTitle = clean(t.HeroTitle, 120, true)
	t.HeroText = clean(t.HeroText, 400, false)
	if t.SiteName == "" {
		t.SiteName = "instalyo"
	}
	for name, c := range map[string]*string{"accent": &t.Accent, "dark": &t.Dark, "highlight": &t.Highlight} {
		if !reHex.MatchString(*c) {
			return fmt.Errorf("couleur %s invalide (format #rrggbb attendu)", name)
		}
	}
	if t.Radius < 0 || t.Radius > 28 {
		return errors.New("arrondi entre 0 et 28 px")
	}
	if t.Border < 0 || t.Border > 4 {
		return errors.New("épaisseur de cadre entre 0 et 4 px")
	}
	if !fonts[t.Font] {
		return errors.New("police non autorisée")
	}

	cats := map[string]bool{}
	if len(st.Categories) == 0 || len(st.Categories) > 50 {
		return errors.New("entre 1 et 50 catégories")
	}
	for i := range st.Categories {
		c := &st.Categories[i]
		c.Name = clean(c.Name, 40, false)
		if !reID.MatchString(c.ID) || c.Name == "" || cats[c.ID] {
			return fmt.Errorf("catégorie invalide ou en double : %q", c.ID)
		}
		cats[c.ID] = true
	}

	if len(st.Apps) > 2000 {
		return errors.New("2000 logiciels maximum")
	}
	keys := map[string]bool{}
	for i := range st.Apps {
		a := &st.Apps[i]
		a.N, a.D, a.V = clean(a.N, 60, false), clean(a.D, 90, false), clean(a.V, 40, false)
		if a.N == "" {
			return fmt.Errorf("logiciel n°%d sans nom", i+1)
		}
		if !cats[a.Cat] {
			return fmt.Errorf("%s : catégorie inconnue %q", a.N, a.Cat)
		}
		if a.W != "" && !reWinget.MatchString(a.W) {
			return fmt.Errorf("%s : identifiant winget invalide", a.N)
		}
		if a.Ch != "" && !reChoco.MatchString(a.Ch) {
			return fmt.Errorf("%s : identifiant Chocolatey invalide", a.N)
		}
		if a.W == "" && a.Ch == "" {
			return fmt.Errorf("%s : il faut un identifiant winget ou Chocolatey", a.N)
		}
		if a.MS != 0 && a.MS != 1 {
			a.MS = 1
		}
		if a.U != "" && !httpsURL(a.U) {
			return fmt.Errorf("%s : le site officiel doit commencer par https://", a.N)
		}
		if a.Icon != "" && !reIcon.MatchString(a.Icon) {
			return fmt.Errorf("%s : icône invalide", a.N)
		}
		if a.Color != "" && !reHex.MatchString(a.Color) {
			return fmt.Errorf("%s : couleur invalide", a.N)
		}
		if a.Key == "" {
			a.Key = a.W
			if a.Key == "" {
				a.Key = a.Ch
			}
		}
		if !reKey.MatchString(a.Key) || keys[a.Key] {
			return fmt.Errorf("%s : clé en double ou invalide (%q)", a.N, a.Key)
		}
		keys[a.Key] = true
	}

	pids := map[string]bool{}
	if len(st.Packs) > 30 {
		return errors.New("30 packs maximum")
	}
	for i := range st.Packs {
		p := &st.Packs[i]
		p.Name, p.Desc = clean(p.Name, 40, false), clean(p.Desc, 120, false)
		if !reID.MatchString(p.ID) || p.Name == "" || pids[p.ID] {
			return fmt.Errorf("pack invalide ou en double : %q", p.ID)
		}
		pids[p.ID] = true
		kept := p.Apps[:0]
		seen := map[string]bool{}
		for _, k := range p.Apps {
			if keys[k] && !seen[k] {
				kept = append(kept, k)
				seen[k] = true
			}
		}
		p.Apps = kept
	}
	return nil
}

// ---------- opérations ----------

func (s *Store) PublicData() []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dataJS
}

func (s *Store) SetSite(st Site) error {
	if err := validateSite(&st); err != nil {
		return err
	}
	sort.SliceStable(st.Apps, func(i, j int) bool { return strings.ToLower(st.Apps[i].N) < strings.ToLower(st.Apps[j].N) })
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := writeJSON(s.path("site.json"), st, 0o640); err != nil {
		return err
	}
	s.site = st
	s.rebuildDataJS()
	return nil
}

// Mutate modifie le catalogue de façon atomique (pas de perte si l'admin enregistre en même temps).
func (s *Store) Mutate(fn func(*Site)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(s.site)
	var c Site
	json.Unmarshal(b, &c)
	fn(&c)
	if err := validateSite(&c); err != nil {
		return err
	}
	if err := writeJSON(s.path("site.json"), c, 0o640); err != nil {
		return err
	}
	s.site = c
	s.rebuildDataJS()
	return nil
}

func (s *Store) Site() Site {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, _ := json.Marshal(s.site) // copie profonde
	var c Site
	json.Unmarshal(b, &c)
	return c
}

func newID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}

var errDuplicate = errors.New("une demande pour ce logiciel a déjà été envoyée avec cet e-mail")

func (s *Store) AddRequest(r Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) >= 5000 {
		return errors.New("trop de demandes en attente, réessayez plus tard")
	}
	for _, o := range s.requests {
		if strings.EqualFold(o.Name, r.Name) && strings.EqualFold(o.Email, r.Email) {
			return errDuplicate
		}
	}
	s.requests = append([]Request{r}, s.requests...)
	return writeJSON(s.path("requests.json"), s.requests, 0o600)
}

func (s *Store) Requests() []Request {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Request{}, s.requests...) // jamais « null » en JSON, même sans demande
}

func (s *Store) UpdateRequest(id, status string) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.requests {
		if s.requests[i].ID == id {
			s.requests[i].Status = status
			return s.requests[i], writeJSON(s.path("requests.json"), s.requests, 0o600)
		}
	}
	return Request{}, errors.New("demande introuvable")
}

func (s *Store) DeleteRequest(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.requests {
		if s.requests[i].ID == id {
			s.requests = append(s.requests[:i], s.requests[i+1:]...)
			return writeJSON(s.path("requests.json"), s.requests, 0o600)
		}
	}
	return errors.New("demande introuvable")
}

func (s *Store) Config() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *Store) UpdateConfig(fn func(*Config) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.cfg
	if err := fn(&c); err != nil {
		return err
	}
	s.cfg = c
	return s.saveConfig()
}

func today() string { return time.Now().Format("2006-01-02") }

func (s *Store) Count(kind string) {
	s.mu.Lock()
	m := s.stats.Views
	if kind == "installer" {
		m = s.stats.Installers
	}
	m[today()]++
	// garde 60 jours
	if len(m) > 60 {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks[:len(ks)-60] {
			delete(m, k)
		}
	}
	s.mu.Unlock()
}

func (s *Store) SaveStats() {
	s.mu.RLock()
	b, _ := json.Marshal(s.stats)
	s.mu.RUnlock()
	os.WriteFile(s.path("stats.json.tmp"), b, 0o640)
	os.Rename(s.path("stats.json.tmp"), s.path("stats.json"))
}

func (s *Store) StatsCopy() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c := Stats{Views: map[string]int{}, Installers: map[string]int{}}
	for k, v := range s.stats.Views {
		c.Views[k] = v
	}
	for k, v := range s.stats.Installers {
		c.Installers[k] = v
	}
	return c
}
