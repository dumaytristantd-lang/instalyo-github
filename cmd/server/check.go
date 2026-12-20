package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Vérifie chaque logiciel du catalogue : identifiant winget, identifiant Chocolatey,
// lien officiel, et récupère la dernière version stable.

type AppCheck struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Winget  string `json:"winget"` // ok, absent, non vérifié, -
	Choco   string `json:"choco"`
	Site    string `json:"site"`
	Version string `json:"version"`
	OldV    string `json:"oldVersion"`
}

type CheckReport struct {
	Running  bool       `json:"running"`
	Done     int        `json:"done"`
	Total    int        `json:"total"`
	Started  time.Time  `json:"started"`
	Finished time.Time  `json:"finished"`
	Updated  int        `json:"updated"`
	Problems int        `json:"problems"`
	Results  []AppCheck `json:"results"`
}

type Checker struct {
	store  *Store
	mu     sync.Mutex
	report CheckReport
	client *http.Client
}

func NewChecker(s *Store) *Checker {
	return &Checker{store: s, client: &http.Client{Timeout: 20 * time.Second,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			return nil
		}}}
}

func (c *Checker) Report() CheckReport {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.report
	r.Results = append([]AppCheck{}, c.report.Results...)
	return r
}

func versionLess(a, b string) bool {
	pa, pb := reVerSep.Split(a, -1), reVerSep.Split(b, -1)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		x, y := "0", "0"
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		nx, ex := strconv.Atoi(x)
		ny, ey := strconv.Atoi(y)
		if ex == nil && ey == nil {
			if nx != ny {
				return nx < ny
			}
			continue
		}
		if x != y {
			return x < y
		}
	}
	return false
}

var reVerSep = regexp.MustCompile(`[.\-+_]`)

var reUnstable = regexp.MustCompile(`(?i)alpha|beta|rc|preview|pre|dev|nightly|canary`)

func (c *Checker) get(ctx context.Context, u string, hdr map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Instalyo-Checker/1.0")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return c.client.Do(req)
}

var reChocoEntry = regexp.MustCompile(`<d:Version>([^<]+)</d:Version>\s*<d:IsPrerelease[^>]*>(true|false)<`)

func (c *Checker) choco(ctx context.Context, id string) (string, string) {
	u := "https://community.chocolatey.org/api/v2/FindPackagesById()?id='" + url.QueryEscape(id) + "'&$top=30&$select=Id,Version,IsPrerelease"
	resp, err := c.get(ctx, u, nil)
	if err != nil {
		return "non vérifié", ""
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode != 200 {
		return "non vérifié", ""
	}
	best := ""
	for _, m := range reChocoEntry.FindAllStringSubmatch(string(b), -1) {
		if m[2] == "false" && (best == "" || versionLess(best, m[1])) {
			best = m[1]
		}
	}
	if best == "" {
		return "absent", ""
	}
	return "ok", best
}

func (c *Checker) winget(ctx context.Context, id string, ms bool) (string, string) {
	if ms {
		return "Store", ""
	}
	dir := "manifests/" + strings.ToLower(id[:1]) + "/" + strings.ReplaceAll(id, ".", "/")
	hdr := map[string]string{"Accept": "application/vnd.github+json"}
	t := c.store.Config().GitHubToken
	if t == "" {
		t = os.Getenv("GITHUB_TOKEN") // fourni automatiquement par GitHub Actions
	}
	if t != "" {
		hdr["Authorization"] = "Bearer " + t
	}
	resp, err := c.get(ctx, "https://api.github.com/repos/microsoft/winget-pkgs/contents/"+dir, hdr)
	if err != nil {
		return "non vérifié", ""
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return "absent", ""
	}
	if resp.StatusCode != 200 {
		return "non vérifié (limite GitHub)", ""
	}
	var list []struct{ Name, Type string }
	json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&list)
	best := ""
	for _, e := range list {
		if e.Type == "dir" && e.Name != "" && e.Name[0] >= '0' && e.Name[0] <= '9' && !reUnstable.MatchString(e.Name) {
			if best == "" || versionLess(best, e.Name) {
				best = e.Name
			}
		}
	}
	return "ok", best
}

func (c *Checker) site(ctx context.Context, u string) string {
	if u == "" {
		return "-"
	}
	resp, err := c.get(ctx, u, map[string]string{"Range": "bytes=0-2048"})
	if err != nil {
		return "injoignable"
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	if resp.StatusCode >= 400 && resp.StatusCode != 403 && resp.StatusCode != 429 {
		return fmt.Sprintf("erreur %d", resp.StatusCode)
	}
	return "ok"
}

// Run lance une vérification complète en arrière-plan. updateVersions : met à jour les numéros affichés.
func (c *Checker) Run(updateVersions bool) bool {
	c.mu.Lock()
	if c.report.Running {
		c.mu.Unlock()
		return false
	}
	apps := c.store.Site().Apps
	c.report = CheckReport{Running: true, Total: len(apps), Started: time.Now()}
	c.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		results := make([]AppCheck, len(apps))
		sem := make(chan struct{}, 6)
		var wg sync.WaitGroup
		for i, a := range apps {
			wg.Add(1)
			sem <- struct{}{}
			go func(i int, a App) {
				defer func() { <-sem; wg.Done() }()
				r := AppCheck{Key: a.Key, Name: a.N, Winget: "-", Choco: "-", OldV: a.V}
				var vw, vc string
				if a.W != "" {
					r.Winget, vw = c.winget(ctx, a.W, a.MS == 1)
				}
				if a.Ch != "" {
					r.Choco, vc = c.choco(ctx, a.Ch)
				}
				r.Site = c.site(ctx, a.U)
				// la plus récente des deux sources (à égalité, l'écriture de winget, plus proche de l'éditeur)
				r.Version = vw
				if vc != "" && (vw == "" || versionLess(vw, vc)) {
					r.Version = vc
				}
				results[i] = r
				c.mu.Lock()
				c.report.Done++
				c.mu.Unlock()
			}(i, a)
		}
		wg.Wait()

		updated, problems := 0, 0
		for _, r := range results {
			if r.Winget == "absent" || r.Choco == "absent" || strings.HasPrefix(r.Site, "erreur") || r.Site == "injoignable" {
				problems++
			}
		}
		if updateVersions {
			byKey := map[string]AppCheck{}
			for _, r := range results {
				byKey[r.Key] = r
			}
			err := c.store.Mutate(func(st *Site) {
				for i := range st.Apps {
					if r, ok := byKey[st.Apps[i].Key]; ok && r.Version != "" && r.Version != st.Apps[i].V {
						st.Apps[i].V = r.Version
						updated++
					}
				}
				st.Updated = today()
			})
			if err != nil {
				log.Printf("mise à jour des versions : %v", err)
			}
		}
		sort.SliceStable(results, func(i, j int) bool { return strings.ToLower(results[i].Name) < strings.ToLower(results[j].Name) })
		c.mu.Lock()
		c.report.Results, c.report.Running, c.report.Finished = results, false, time.Now()
		c.report.Updated, c.report.Problems = updated, problems
		c.mu.Unlock()
		log.Printf("vérification terminée : %d logiciels, %d problème(s), %d version(s) mise(s) à jour", len(results), problems, updated)
	}()
	return true
}
