// Instalyo Admin : programme Windows pour gérer le serveur Instalyo.
//
// Il ouvre une interface dans le navigateur, servie uniquement sur cet ordinateur
// (127.0.0.1), et relaie les actions vers l'API d'administration du serveur avec le
// jeton administrateur. Le jeton est chiffré avec le compte Windows (DPAPI).
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var uiFS embed.FS

type Settings struct {
	Server   string `json:"server"`
	TokenEnc string `json:"token"` // chiffré (DPAPI sous Windows)
}

var (
	mu       sync.Mutex
	settings Settings
	cfgPath  string
	localKey string
	origin   string
	client   = &http.Client{Timeout: 60 * time.Second}
)

func loadSettings() {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	dir = filepath.Join(dir, "Instalyo")
	os.MkdirAll(dir, 0o700)
	cfgPath = filepath.Join(dir, "admin.json")
	if b, err := os.ReadFile(cfgPath); err == nil {
		json.Unmarshal(b, &settings)
	}
}

func saveSettings() error {
	b, _ := json.MarshalIndent(settings, "", " ")
	return os.WriteFile(cfgPath, b, 0o600)
}

func token() string {
	if settings.TokenEnc == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(settings.TokenEnc)
	if err != nil {
		return ""
	}
	t, err := unprotect(raw)
	if err != nil {
		return ""
	}
	return string(t)
}

// L'adresse du serveur doit être en HTTPS (sauf serveur sur cette même machine, pour les tests).
func checkServerURL(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || (u.Path != "" && u.Path != "/") {
		return "", errors.New("adresse invalide, exemple : https://instalyo.com")
	}
	host := u.Hostname()
	if u.Scheme == "http" && host != "localhost" && host != "127.0.0.1" && host != "::1" {
		return "", errors.New("le serveur doit être en https:// (le jeton ne doit jamais circuler en clair)")
	}
	return u.Scheme + "://" + u.Host, nil
}

func jsonResp(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// Protection de l'interface locale : seul l'onglet ouvert par ce programme peut l'utiliser.
// - Host doit être exactement 127.0.0.1:port (bloque le « DNS rebinding »)
// - chaque appel porte la clé aléatoire générée au lancement (une autre page web ne peut pas la lire)
func guard(next http.HandlerFunc, needKey bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != origin {
			http.Error(w, "hôte refusé", 403)
			return
		}
		if needKey && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Local-Key")), []byte(localKey)) != 1 {
			http.Error(w, "clé locale invalide", 403)
			return
		}
		next(w, r)
	}
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/", "/index.html":
		b, _ := uiFS.ReadFile("ui/index.html")
		b = bytes.Replace(b, []byte("__LOCAL_KEY__"), []byte(localKey), 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	case "/admin.js":
		b, _ := uiFS.ReadFile("ui/admin.js")
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(b)
	default:
		http.NotFound(w, r)
	}
}

func localConfig(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if r.Method == "GET" {
		jsonResp(w, 200, map[string]any{"server": settings.Server, "hasToken": settings.TokenEnc != "", "cfgPath": cfgPath})
		return
	}
	var in struct {
		Server string `json:"server"`
		Token  string `json:"token"`
		Forget bool   `json:"forget"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		jsonResp(w, 400, map[string]string{"error": "requête invalide"})
		return
	}
	if in.Forget {
		settings = Settings{}
		saveSettings()
		jsonResp(w, 200, map[string]bool{"ok": true})
		return
	}
	srv, err := checkServerURL(in.Server)
	if err != nil {
		jsonResp(w, 400, map[string]string{"error": err.Error()})
		return
	}
	settings.Server = srv
	if t := strings.TrimSpace(in.Token); t != "" {
		enc, err := protect([]byte(t))
		if err != nil {
			jsonResp(w, 500, map[string]string{"error": "chiffrement du jeton impossible : " + err.Error()})
			return
		}
		settings.TokenEnc = base64.StdEncoding.EncodeToString(enc)
	}
	if err := saveSettings(); err != nil {
		jsonResp(w, 500, map[string]string{"error": err.Error()})
		return
	}
	jsonResp(w, 200, map[string]bool{"ok": true})
}

// Relais vers https://serveur/api/admin/… avec le jeton. Seuls les chemins admin et health passent.
func proxy(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	srv, tok := settings.Server, token()
	mu.Unlock()
	if srv == "" {
		jsonResp(w, 412, map[string]string{"error": "serveur non configuré"})
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/proxy")
	if !(strings.HasPrefix(p, "/api/admin/") || p == "/api/health") || strings.Contains(p, "..") {
		jsonResp(w, 400, map[string]string{"error": "chemin refusé"})
		return
	}
	req, err := http.NewRequest(r.Method, srv+p, io.LimitReader(r.Body, 5<<20))
	if err != nil {
		jsonResp(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if ct := r.Header.Get("Content-Type"); ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("User-Agent", "Instalyo-Admin/1.0")
	resp, err := client.Do(req)
	if err != nil {
		jsonResp(w, 502, map[string]string{"error": "serveur injoignable : " + err.Error()})
		return
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); strings.HasPrefix(ct, "application/json") {
		w.Header().Set("Content-Type", ct)
	} else {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, io.LimitReader(resp.Body, 20<<20))
}

// Les icônes sont affichées depuis le serveur public : on relaie aussi /icons/… (lecture seule).
func iconProxy(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	srv := settings.Server
	mu.Unlock()
	name := strings.TrimPrefix(r.URL.Path, "/icons/")
	if srv == "" || strings.ContainsAny(name, "/\\") || len(name) > 50 {
		http.NotFound(w, r)
		return
	}
	resp, err := client.Get(srv + "/icons/" + url.PathEscape(name))
	if err != nil {
		http.Error(w, "injoignable", 502)
		return
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/png") && !strings.HasPrefix(ct, "image/jpeg") && !strings.HasPrefix(ct, "image/webp") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	io.Copy(w, io.LimitReader(resp.Body, 1<<20))
}

func openBrowser(u string) bool {
	if runtime.GOOS == "windows" {
		if shellOpen(u) { // ShellExecute : navigateur par défaut
			return true
		}
		if exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start() == nil {
			return true
		}
		return exec.Command("cmd", "/c", "start", "", u).Start() == nil
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("open", u).Start() == nil
	}
	return exec.Command("xdg-open", u).Start() == nil
}

var logFile *os.File

// En cas d'erreur, la fenêtre reste ouverte avec l'explication (au lieu de disparaître).
func die(msg string) {
	log.Print(msg)
	fmt.Println("\nERREUR : " + msg)
	fmt.Println("Le détail est enregistré dans : " + logPath())
	fmt.Print("\nAppuyez sur Entrée pour fermer...")
	fmt.Scanln()
	os.Exit(1)
}

func logPath() string {
	if logFile != nil {
		return logFile.Name()
	}
	return "(journal indisponible)"
}

func main() {
	defer func() {
		if e := recover(); e != nil {
			die(fmt.Sprint("erreur inattendue : ", e))
		}
	}()
	loadSettings()
	if f, err := os.OpenFile(filepath.Join(filepath.Dir(cfgPath), "admin.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		logFile = f
		log.SetOutput(f)
		log.Printf("démarrage d'Instalyo Admin")
	}
	k := make([]byte, 24)
	rand.Read(k)
	localKey = base64.RawURLEncoding.EncodeToString(k)

	ln, err := net.Listen("tcp", "127.0.0.1:0") // uniquement cet ordinateur, port libre au hasard
	if err != nil {
		die("impossible d'ouvrir l'interface locale : " + err.Error())
	}
	origin = ln.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/", guard(serveUI, false))
	mux.HandleFunc("/local/config", guard(localConfig, true))
	mux.HandleFunc("/proxy/", guard(proxy, true))
	mux.HandleFunc("/icons/", guard(iconProxy, false))

	u := "http://" + origin + "/"
	fmt.Println("==============================================")
	fmt.Println("  Instalyo Admin")
	fmt.Println("==============================================")
	fmt.Println("L'interface s'ouvre dans votre navigateur.")
	fmt.Println("Si rien ne s'ouvre, copiez cette adresse dans Chrome, Edge ou Firefox :")
	fmt.Println("\n    " + u + "\n")
	fmt.Println("Laissez cette fenêtre ouverte pendant que vous travaillez.")
	fmt.Println("Fermez-la pour quitter Instalyo Admin.")
	log.Printf("interface sur %s", u)
	go func() {
		time.Sleep(400 * time.Millisecond)
		if !openBrowser(u) {
			log.Printf("ouverture automatique du navigateur impossible")
			fmt.Println("(Le navigateur n'a pas pu s'ouvrir tout seul : copiez l'adresse ci-dessus.)")
		}
	}()
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	die("l'interface s'est arrêtée : " + fmt.Sprint(srv.Serve(ln)))
}
