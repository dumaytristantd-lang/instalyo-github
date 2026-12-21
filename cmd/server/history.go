package main

// Historique des versions (data/history.json) : chaque nuit, -refresh note les logiciels
// dont la version a changé. La page « Nouveautés » est générée à partir de ce fichier.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

type histEntry struct {
	Date string `json:"date"` // AAAA-MM-JJ
	Key  string `json:"key"`
	From string `json:"from,omitempty"`
	To   string `json:"to"`
}

const (
	histMaxDays    = 90
	histMaxEntries = 600
)

func histPath(dir string) string { return filepath.Join(dir, "history.json") }

func loadHistory(dir string) []histEntry {
	var h []histEntry
	if b, err := os.ReadFile(histPath(dir)); err == nil {
		json.Unmarshal(b, &h)
	}
	return h
}

// versionsOf : version connue de chaque logiciel visible.
func versionsOf(site Site) map[string]string {
	m := map[string]string{}
	for _, a := range site.Apps {
		if !a.Hidden && a.V != "" {
			m[appKey(a)] = a.V
		}
	}
	return m
}

// recordHistory ajoute les changements entre before et after, puis taille l'historique.
func recordHistory(dir string, before, after map[string]string, now time.Time) (int, error) {
	h := loadHistory(dir)
	day := now.UTC().Format("2006-01-02")
	added := 0
	seen := map[string]bool{}
	for _, e := range h {
		seen[e.Key+"\x00"+e.To] = true
	}
	for k, v := range after {
		old, ok := before[k]
		if !ok || old == v || !versionLess(old, v) || seen[k+"\x00"+v] { // seulement les vraies mises à jour, une fois
			continue
		}
		h = append(h, histEntry{Date: day, Key: k, From: old, To: v})
		added++
	}
	if added == 0 {
		return 0, nil
	}
	cut := now.UTC().AddDate(0, 0, -histMaxDays).Format("2006-01-02")
	kept := h[:0]
	for _, e := range h {
		if e.Date >= cut && e.Key != "" && e.To != "" {
			kept = append(kept, e)
		}
	}
	h = kept
	sort.SliceStable(h, func(i, j int) bool { return h[i].Date > h[j].Date })
	if len(h) > histMaxEntries {
		h = h[:histMaxEntries]
	}
	b, err := json.MarshalIndent(h, "", " ")
	if err != nil {
		return 0, err
	}
	return added, os.WriteFile(histPath(dir), append(b, '\n'), 0o644)
}

var rePlatMac = regexp.MustCompile(`^[cf]:[a-z0-9][a-z0-9@+._-]{0,60}$`)
var rePlatLin = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+){2,6}$`)

// loadPlatforms lit data/platforms.json et ne garde que des identifiants sûrs (ils finissent dans des commandes).
func loadPlatforms(dir string) map[string]platform {
	raw := map[string]platform{}
	if b, err := os.ReadFile(filepath.Join(dir, "platforms.json")); err == nil {
		json.Unmarshal(b, &raw)
	}
	out := map[string]platform{}
	for k, p := range raw {
		if !rePlatMac.MatchString(p.Mac) {
			p.Mac = ""
		}
		if !rePlatLin.MatchString(p.Linux) {
			p.Linux = ""
		}
		if p.Mac != "" || p.Linux != "" {
			out[k] = p
		}
	}
	return out
}
