package main

// Logos automatiques : si un logiciel n'a pas d'icône, le serveur va chercher celle
// de son site officiel (apple-touch-icon, icône PNG déclarée, puis service d'icônes
// de Google en dernier recours), la vérifie, la redimensionne et l'enregistre en PNG.

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Client « sûr » : refuse toute adresse interne (127.0.0.1, 10.x, 192.168.x, métadonnées cloud…)
// pour qu'un lien malveillant ne puisse pas faire explorer le réseau privé du serveur (SSRF).
func safeClient() *http.Client {
	allowPrivate := os.Getenv("INSTALYO_TEST_ALLOW_PRIVATE") == "1" // tests uniquement
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: func(network, address string, c syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		if ip == nil {
			return errors.New("adresse invalide")
		}
		if !allowPrivate && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
			ip.IsUnspecified() || ip.IsMulticast() || ip.Equal(net.ParseIP("169.254.169.254"))) {
			return fmt.Errorf("adresse interne refusée : %s", ip)
		}
		return nil
	}}
	tr := &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: 10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second, MaxResponseHeaderBytes: 64 << 10}
	return &http.Client{Transport: tr, Timeout: 30 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("trop de redirections")
		}
		if r.URL.Scheme != "https" && r.URL.Scheme != "http" {
			return errors.New("schéma refusé")
		}
		return nil
	}}
}

var sharedHosts = map[string]bool{
	"github.com": true, "gitlab.com": true, "sourceforge.net": true, "codeberg.org": true, "bitbucket.org": true,
	"apps.microsoft.com": true, "learn.microsoft.com": true, "docs.microsoft.com": true, "microsoftstore.com": true,
}

func simplify(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// « neovim » et « Neovim », « PowerShell » et « PowerShell 7 » : même logiciel. « clsid2 » et « MPC-HC » : non.
func namesMatch(owner, name string) bool {
	o, n := simplify(owner), simplify(name)
	if len(o) < 3 || len(n) < 3 {
		return false
	}
	return strings.Contains(n, o) || strings.Contains(o, n)
}

type LogoFetcher struct {
	store  *Store
	client *http.Client
	mu     sync.Mutex
	failed map[string]time.Time // évite de réessayer en boucle un site sans logo
	busy   bool
}

func NewLogoFetcher(s *Store) *LogoFetcher {
	return &LogoFetcher{store: s, client: safeClient(), failed: map[string]time.Time{}}
}

func (l *LogoFetcher) get(ctx context.Context, u string, max int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Instalyo-LogoBot/1.0)")
	req.Header.Set("Accept", "text/html,image/png,image/*;q=0.9,*/*;q=0.5")
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max))
	return b, resp.Request.URL.String(), err
}

var (
	reLinkTag = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	reAttr    = regexp.MustCompile(`(?is)\b(rel|href|sizes|type)\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
)

type iconCandidate struct {
	url   string
	score int
}

// Lit la page d'accueil et liste les icônes déclarées, les plus grandes d'abord.
func iconCandidates(page []byte, base *url.URL) []iconCandidate {
	var out []iconCandidate
	for _, tag := range reLinkTag.FindAll(page, 200) {
		attrs := map[string]string{}
		for _, m := range reAttr.FindAllSubmatch(tag, -1) {
			v := string(m[3]) + string(m[4]) + string(m[5])
			attrs[strings.ToLower(string(m[1]))] = strings.TrimSpace(v)
		}
		rel := strings.ToLower(attrs["rel"])
		href := attrs["href"]
		if href == "" || !strings.Contains(rel, "icon") || strings.Contains(rel, "mask-icon") {
			continue
		}
		low := strings.ToLower(href)
		if strings.HasPrefix(low, "data:") || strings.Contains(low, ".svg") || strings.Contains(attrs["type"], "svg") {
			continue // SVG refusé : il peut contenir du script
		}
		ref, err := url.Parse(href)
		if err != nil {
			continue
		}
		abs := base.ResolveReference(ref)
		if abs.Scheme != "https" && abs.Scheme != "http" {
			continue
		}
		score := 16
		if strings.Contains(rel, "apple-touch-icon") {
			score = 180
		}
		if s := attrs["sizes"]; s != "" {
			if n, err := strconv.Atoi(strings.SplitN(strings.ToLower(s), "x", 2)[0]); err == nil {
				score = n
			}
		}
		if strings.HasSuffix(strings.SplitN(low, "?", 2)[0], ".ico") {
			score = score / 2 // les .ico ne sont lus que s'ils contiennent un PNG
		}
		out = append(out, iconCandidate{abs.String(), score})
	}
	// tri décroissant par taille (préférence 64 à 256 px)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && rank(out[j].score) > rank(out[j-1].score); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func rank(s int) int {
	if s > 256 {
		return 256 - (s-256)/8
	}
	return s
}

// Décode l'image (PNG, JPEG, GIF, ou ICO contenant un PNG), vérifie sa taille et la
// réencode en PNG 128×128 : tout contenu caché dans le fichier d'origine disparaît.
func normalizeIcon(b []byte) ([]byte, error) {
	if len(b) > 6 && b[0] == 0 && b[1] == 0 && b[2] == 1 && b[3] == 0 { // ICO
		b = pngFromICO(b)
		if b == nil {
			return nil, errors.New("icône .ico sans PNG")
		}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if cfg.Width < 32 || cfg.Height < 32 || cfg.Width > 2048 || cfg.Height > 2048 {
		return nil, fmt.Errorf("taille %dx%d inadaptée", cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	const size = 128
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	bd := img.Bounds()
	// on garde les proportions, centré
	side := bd.Dx()
	if bd.Dy() > side {
		side = bd.Dy()
	}
	offX, offY := (side-bd.Dx())/2, (side-bd.Dy())/2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			x0, x1 := x*side/size, (x+1)*side/size
			y0, y1 := y*side/size, (y+1)*side/size
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if y1 <= y0 {
				y1 = y0 + 1
			}
			var r, g, bl, a, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					sx, sy := bd.Min.X+xx-offX, bd.Min.Y+yy-offY
					n++
					if sx < bd.Min.X || sy < bd.Min.Y || sx >= bd.Max.X || sy >= bd.Max.Y {
						continue
					}
					c := color.NRGBAModel.Convert(img.At(sx, sy)).(color.NRGBA)
					r += uint64(c.R) * uint64(c.A)
					g += uint64(c.G) * uint64(c.A)
					bl += uint64(c.B) * uint64(c.A)
					a += uint64(c.A)
				}
			}
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(bl / a), uint8(a / n)})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Extrait la plus grande image PNG d'un fichier .ico.
func pngFromICO(b []byte) []byte {
	n := int(b[4]) | int(b[5])<<8
	var best []byte
	bestW := 0
	for i := 0; i < n && 6+16*(i+1) <= len(b); i++ {
		e := b[6+16*i:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		size := int(e[8]) | int(e[9])<<8 | int(e[10])<<16 | int(e[11])<<24
		off := int(e[12]) | int(e[13])<<8 | int(e[14])<<16 | int(e[15])<<24
		if off < 0 || size < 8 || off+size > len(b) || off+size < off {
			continue
		}
		data := b[off : off+size]
		if bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) && w > bestW {
			best, bestW = data, w
		}
	}
	return best
}

func (l *LogoFetcher) saveIcon(png []byte) (string, error) {
	sum := md5.Sum(png)
	name := hex.EncodeToString(sum[:]) + ".png"
	if err := os.WriteFile(filepath.Join(l.store.dir, "icons", name), png, 0o640); err != nil {
		return "", err
	}
	return "/icons/" + name, nil
}

// Fetch cherche le logo d'un logiciel à partir de son site officiel.
func (l *LogoFetcher) Fetch(ctx context.Context, a App) (string, error) {
	if a.U == "" {
		return "", errors.New("pas de site officiel renseigné")
	}
	base, err := url.Parse(a.U)
	if err != nil {
		return "", err
	}
	// Sites d'hébergement partagés : leur icône est celle de la plateforme, pas du logiciel.
	host := strings.TrimPrefix(strings.ToLower(base.Hostname()), "www.")
	if sharedHosts[host] {
		parts := strings.Split(strings.Trim(base.Path, "/"), "/")
		// GitHub : l'avatar du propriétaire n'est retenu que s'il porte le nom du logiciel (ex. neovim/neovim)
		if host == "github.com" && len(parts) >= 1 && parts[0] != "" && namesMatch(parts[0], a.N) {
			if b, _, err := l.get(ctx, "https://github.com/"+url.PathEscape(parts[0])+".png?size=256", 1<<20); err == nil {
				if norm, err := normalizeIcon(b); err == nil {
					return l.saveIcon(norm)
				}
			}
		}
		if p, err := l.chocoIcon(ctx, a.Ch); err == nil {
			return p, nil
		}
		return "", errors.New("page officielle sur " + host + " : ajoutez le logo à la main")
	}
	var tries []string
	if page, final, err := l.get(ctx, a.U, 1<<20); err == nil {
		fb, _ := url.Parse(final)
		if fb == nil {
			fb = base
		}
		for _, c := range iconCandidates(page, fb) {
			tries = append(tries, c.url)
		}
	}
	root := base.Scheme + "://" + base.Host
	tries = append(tries, root+"/apple-touch-icon.png", root+"/favicon.ico")
	seen := map[string]bool{}
	for i, u := range tries {
		if seen[u] || i > 12 {
			continue
		}
		seen[u] = true
		b, _, err := l.get(ctx, u, 1<<20)
		if err != nil {
			continue
		}
		norm, err := normalizeIcon(b)
		if err != nil {
			continue
		}
		return l.saveIcon(norm)
	}
	// sinon : le logo du paquet Chocolatey, puis le service public d'icônes de Google
	if p, err := l.chocoIcon(ctx, a.Ch); err == nil {
		return p, nil
	}
	if b, _, err := l.get(ctx, "https://www.google.com/s2/favicons?sz=128&domain="+url.QueryEscape(host), 1<<20); err == nil {
		if norm, err := normalizeIcon(b); err == nil {
			return l.saveIcon(norm)
		}
	}
	return "", errors.New("aucun logo trouvé")
}

var reChocoIcon = regexp.MustCompile(`<d:IconUrl>([^<]+)</d:IconUrl>`)

// chocoIcon récupère le logo déclaré par le paquet Chocolatey du logiciel.
func (l *LogoFetcher) chocoIcon(ctx context.Context, id string) (string, error) {
	if id == "" || !reChoco.MatchString(id) {
		return "", errors.New("pas de paquet Chocolatey")
	}
	u := "https://community.chocolatey.org/api/v2/Packages()?$filter=" +
		url.QueryEscape("Id eq '"+id+"' and IsLatestVersion") + "&$select=IconUrl"
	b, _, err := l.get(ctx, u, 1<<20)
	if err != nil {
		return "", err
	}
	m := reChocoIcon.FindSubmatch(b)
	if m == nil {
		return "", errors.New("paquet sans logo")
	}
	icon := html.UnescapeString(strings.TrimSpace(string(m[1])))
	if !strings.HasPrefix(icon, "https://") || strings.Contains(strings.ToLower(icon), ".svg") {
		return "", errors.New("logo du paquet inutilisable")
	}
	ib, _, err := l.get(ctx, icon, 1<<20)
	if err != nil {
		return "", err
	}
	norm, err := normalizeIcon(ib)
	if err != nil {
		return "", err
	}
	return l.saveIcon(norm)
}

// FillMissing cherche les logos de tous les logiciels qui n'en ont pas (en arrière-plan).
// only : limiter à ces clés (vide = tous). force : réessayer même après un échec récent.
func (l *LogoFetcher) FillMissing(only map[string]bool, force bool) (bool, int) {
	l.mu.Lock()
	if l.busy {
		l.mu.Unlock()
		return false, 0
	}
	var todo []App
	for _, a := range l.store.Site().Apps {
		if a.Icon != "" || a.U == "" || (only != nil && !only[a.Key]) {
			continue
		}
		if t, ok := l.failed[a.Key]; ok && !force && time.Since(t) < 24*time.Hour {
			continue
		}
		todo = append(todo, a)
	}
	if len(todo) == 0 {
		l.mu.Unlock()
		return true, 0
	}
	l.busy = true
	l.mu.Unlock()

	go func() {
		defer func() { l.mu.Lock(); l.busy = false; l.mu.Unlock() }()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()
		found := map[string]string{}
		var fmu sync.Mutex
		sem := make(chan struct{}, 4)
		var wg sync.WaitGroup
		for _, a := range todo {
			wg.Add(1)
			sem <- struct{}{}
			go func(a App) {
				defer func() { <-sem; wg.Done() }()
				icon, err := l.Fetch(ctx, a)
				fmu.Lock()
				defer fmu.Unlock()
				if err != nil {
					l.mu.Lock()
					l.failed[a.Key] = time.Now()
					l.mu.Unlock()
					return
				}
				found[a.Key] = icon
			}(a)
		}
		wg.Wait()
		if len(found) == 0 {
			log.Printf("logos : aucun trouvé sur %d logiciel(s)", len(todo))
			return
		}
		// on applique les logos sur la version actuelle du catalogue (sans écraser un logo choisi entre-temps)
		err := l.store.Mutate(func(st *Site) {
			for i := range st.Apps {
				if icon, ok := found[st.Apps[i].Key]; ok && st.Apps[i].Icon == "" {
					st.Apps[i].Icon = icon
				}
			}
		})
		if err != nil {
			log.Printf("logos : %v", err)
			return
		}
		log.Printf("logos : %d trouvé(s) sur %d logiciel(s)", len(found), len(todo))
	}()
	return true, len(todo)
}

func (l *LogoFetcher) Busy() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.busy
}
