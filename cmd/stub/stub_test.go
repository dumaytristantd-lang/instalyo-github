package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseWingetUpgrade(t *testing.T) {
	out := "   - \r   \\ \rNom                         ID                          Version      Disponible   Source\n" +
		"---------------------------------------------------------------------------------------------\n" +
		"Mozilla Firefox (x64 fr)    Mozilla.Firefox             130.0        131.0        winget\n" +
		"Microsoft Visual Studio Co… Microsoft.VisualStudioCode  1.90.0       1.91.0       winget\n" +
		"Codex                       9PLM9XGG6VKS                1.0          1.1          msstore\n" +
		"Some Very Long Application… Vendor.VeryLongApplicationI… 1.0         2.0          winget\n" +
		"4 mises à niveau disponibles.\n"
	list, trunc := parseWingetUpgrade([]byte(out))
	if !trunc {
		t.Error("identifiant coupé non signalé")
	}
	if len(list) != 3 || list[0].ID != "Mozilla.Firefox" || list[1].ID != "Microsoft.VisualStudioCode" || list[2].Source != "msstore" {
		t.Fatalf("lecture incorrecte : %+v", list)
	}
	if list[1].Name != "Microsoft Visual Studio Co" {
		t.Errorf("nom : %q", list[1].Name)
	}
	if l, _ := parseWingetUpgrade([]byte("Aucune mise à jour disponible.\n")); len(l) != 0 {
		t.Error("sortie vide mal lue")
	}
}

func TestParseChocoOutdated(t *testing.T) {
	l := parseChocoOutdated([]byte("chocolatey|2.2.0|2.3.0|false\nvlc|3.0.20|3.0.21|false\ngit|2.40|2.41|true\nbad line\n"))
	if len(l) != 1 || l[0].ID != "vlc" || !l[0].Choco {
		t.Fatalf("%+v", l)
	}
}

func TestMatchScore(t *testing.T) {
	apps := []App{{Name: "VLC"}, {Name: "Google Chrome"}, {Name: "7-Zip"}, {Name: "Microsoft PowerToys"}, {Name: "Steam"}}
	cases := map[string]int{"VLC media player.lnk": 0, "Google Chrome.lnk": 1, "7-Zip File Manager.lnk": 2, "PowerToys (Preview).lnk": 3, "Steam - Raccourci.lnk": 4, "Notepad++.lnk": -1}
	for f, want := range cases {
		if got := bestApp(f, apps); got != want {
			t.Errorf("%s → %d, attendu %d", f, got, want)
		}
	}
}

func TestTr(t *testing.T) {
	setLang("de")
	if tr("Annuler", "Cancel") != "Abbrechen" {
		t.Error("allemand")
	}
	setLang("es")
	if tr("Fermer", "Close") != "Cerrar" {
		t.Error("espagnol")
	}
	setLang("fr")
	for _, m := range []map[string]string{trES, trDE} {
		if len(m) < 50 {
			t.Errorf("traductions incomplètes : %d", len(m))
		}
	}
}

func TestPortableExe(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ProgramFiles", root)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("ChocolateyInstall", t.TempDir())
	d := filepath.Join(root, "WinGet", "Packages", "Rufus.Rufus_Microsoft.Winget.Source_8wekyb3d8bbwe")
	os.MkdirAll(d, 0o755)
	for _, f := range []string{"rufus-4.16.exe", "uninstall.exe"} {
		os.WriteFile(filepath.Join(d, f), []byte("x"), 0o644)
	}
	if got := portableExe(App{Name: "Rufus", Winget: "Rufus.Rufus"}); filepath.Base(got) != "rufus-4.16.exe" {
		t.Fatalf("exe : %q", got)
	}
	if got := portableExe(App{Name: "VLC", Winget: "VideoLAN.VLC"}); got != "" {
		t.Fatalf("pas de dossier portable attendu : %q", got)
	}
}
