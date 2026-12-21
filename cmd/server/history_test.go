package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRecordHistory(t *testing.T) {
	dir := t.TempDir()
	before := map[string]string{"a": "1.0", "b": "2.0", "c": "26.6.0"}
	after := map[string]string{"a": "1.1", "b": "1.9", "c": "26.06", "d": "5"}
	n, err := recordHistory(dir, before, after, time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC))
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v (seule a doit compter)", n, err)
	}
	h := loadHistory(dir)
	if len(h) != 1 || h[0].Key != "a" || h[0].From != "1.0" || h[0].To != "1.1" || h[0].Date != "2026-12-21" {
		t.Fatalf("historique : %+v", h)
	}
}

func TestLoadPlatforms(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "platforms.json"), []byte(`{"ok":{"mac":"c:firefox","linux":"org.mozilla.firefox"},
	 "bad":{"mac":"c:x; rm -rf /","linux":"org.x;evil"},"half":{"mac":"f:python@3.13","linux":"$(x)"}}`), 0o644)
	p := loadPlatforms(dir)
	if p["ok"].Mac != "c:firefox" || p["ok"].Linux != "org.mozilla.firefox" {
		t.Fatalf("ok : %+v", p["ok"])
	}
	if _, found := p["bad"]; found {
		t.Fatal("bad devait être rejeté")
	}
	if p["half"].Mac != "f:python@3.13" || p["half"].Linux != "" {
		t.Fatalf("half : %+v", p["half"])
	}
	if brewCmd("c:firefox") != "brew install --cask firefox" || brewCmd("f:git") != "brew install git" {
		t.Fatal("brewCmd")
	}
}

func TestRecordHistoryOnce(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)
	recordHistory(dir, map[string]string{"a": "1.0"}, map[string]string{"a": "1.1"}, now)
	n, _ := recordHistory(dir, map[string]string{"a": "1.0"}, map[string]string{"a": "1.1"}, now.AddDate(0, 0, 1))
	if n != 0 || len(loadHistory(dir)) != 1 {
		t.Fatalf("la même mise à jour ne doit être notée qu'une fois (n=%d)", n)
	}
}
