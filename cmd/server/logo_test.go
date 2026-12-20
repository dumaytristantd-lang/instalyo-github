package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func testPNG(w, h int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{200, 30, 30, 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func testICO(p []byte) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, []uint16{0, 1, 1})
	b.Write([]byte{64, 64, 0, 0})
	binary.Write(&b, binary.LittleEndian, []uint16{1, 32})
	binary.Write(&b, binary.LittleEndian, []uint32{uint32(len(p)), 22})
	b.Write(p)
	return b.Bytes()
}

func TestIconCandidates(t *testing.T) {
	page := []byte(`<link rel="icon" href="/a.svg"><link rel="icon" type="image/png" sizes="32x32" href="/f32.png">
	<LINK REL='apple-touch-icon' HREF='/touch.png'><link rel="mask-icon" href="/m.png"><link rel="icon" href="javascript:alert(1)">`)
	base, _ := url.Parse("https://exemple.fr/page")
	c := iconCandidates(page, base)
	if len(c) != 2 || c[0].url != "https://exemple.fr/touch.png" || c[1].url != "https://exemple.fr/f32.png" {
		t.Fatalf("candidats inattendus : %+v", c)
	}
}

func TestNormalize(t *testing.T) {
	out, err := normalizeIcon(testPNG(300, 200))
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := png.DecodeConfig(bytes.NewReader(out))
	if cfg.Width != 128 || cfg.Height != 128 {
		t.Fatalf("taille %dx%d", cfg.Width, cfg.Height)
	}
	if _, err := normalizeIcon(testICO(testPNG(64, 64))); err != nil {
		t.Fatalf("ico : %v", err)
	}
	if _, err := normalizeIcon([]byte(`<svg onload="alert(1)"></svg>`)); err == nil {
		t.Fatal("SVG accepté")
	}
	if _, err := normalizeIcon(testPNG(8, 8)); err == nil {
		t.Fatal("image minuscule acceptée")
	}
}

func TestFetchAndSSRF(t *testing.T) {
	touch := testPNG(180, 180)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Write([]byte(`<html><head><link rel="apple-touch-icon" href="/touch.png"></head></html>`))
		case "/touch.png":
			w.Write(touch)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	dir := t.TempDir()
	st, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Sans autorisation, une adresse interne est refusée (protection SSRF).
	os.Unsetenv("INSTALYO_TEST_ALLOW_PRIVATE")
	if _, err := NewLogoFetcher(st).Fetch(context.Background(), App{U: ts.URL}); err == nil {
		t.Fatal("adresse interne non bloquée")
	}

	os.Setenv("INSTALYO_TEST_ALLOW_PRIVATE", "1")
	defer os.Unsetenv("INSTALYO_TEST_ALLOW_PRIVATE")
	icon, err := NewLogoFetcher(st).Fetch(context.Background(), App{U: ts.URL})
	if err != nil {
		t.Fatal(err)
	}
	if !reIcon.MatchString(icon) || !strings.HasSuffix(icon, ".png") {
		t.Fatalf("icône %q", icon)
	}
}

func TestSharedHosts(t *testing.T) {
	for _, c := range []struct {
		owner, name string
		ok          bool
	}{{"neovim", "Neovim", true}, {"PowerShell", "PowerShell 7", true}, {"clsid2", "MPC-HC", false}, {"microsoft", "PowerToys", false}, {"QL-Win", "QuickLook", false}} {
		if namesMatch(c.owner, c.name) != c.ok {
			t.Errorf("%s / %s", c.owner, c.name)
		}
	}
	dir := t.TempDir()
	st, _ := OpenStore(dir)
	if _, err := NewLogoFetcher(st).Fetch(context.Background(), App{N: "PowerToys", U: "https://github.com/microsoft/PowerToys/releases/latest"}); err == nil || !strings.Contains(err.Error(), "à la main") {
		t.Fatalf("logo GitHub accepté : %v", err)
	}
}

func TestVersionLess(t *testing.T) {
	cases := []struct {
		a, b string
		less bool
	}{
		{"3.7.9", "4.0.2", true}, {"5.3.1", "5.3.0", false}, {"26.06", "26.6.0", false}, {"26.6.0", "26.06", false},
		{"1.0.9274", "1.0.9275", true}, {"159.1.101.67", "1.101.67", false},
	}
	for _, c := range cases {
		if got := versionLess(c.a, c.b); got != c.less {
			t.Errorf("versionLess(%q,%q)=%v, attendu %v", c.a, c.b, got, c.less)
		}
	}
}
