package main

import (
	"strings"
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

func TestPositionScriptQuoting(t *testing.T) {
	if strings.Count(positionScript, "'@") != 1 || !strings.Contains(positionScript, "@'") {
		t.Fatal("bloc C# mal délimité")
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
