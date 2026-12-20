package main

// Logiciels « portables » (Rufus, CPU-Z…) : winget ou Chocolatey les copient dans un dossier sans créer
// d'icône. Après leur installation, on leur ajoute un raccourci dans le menu Démarrer pour qu'on les trouve.

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// portableDirs : dossiers où winget et Chocolatey rangent les logiciels portables de cette application.
func portableDirs(a App) []string {
	var dirs []string
	if a.Winget != "" && a.Store == 0 {
		prefix := strings.ToLower(a.Winget) + "_"
		for _, root := range []string{
			filepath.Join(os.Getenv("ProgramFiles"), "WinGet", "Packages"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Packages"),
		} {
			ents, _ := os.ReadDir(root)
			for _, e := range ents {
				if e.IsDir() && strings.HasPrefix(strings.ToLower(e.Name()), prefix) {
					dirs = append(dirs, filepath.Join(root, e.Name()))
				}
			}
		}
	}
	if a.Choco != "" {
		root := os.Getenv("ChocolateyInstall")
		if root == "" {
			root = filepath.Join(os.Getenv("ProgramData"), "chocolatey")
		}
		if d := filepath.Join(root, "lib", a.Choco, "tools"); dirExists(d) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

func dirExists(d string) bool {
	st, err := os.Stat(d)
	return err == nil && st.IsDir()
}

var skipExe = []string{"uninst", "unins0", "setup", "install", "update", "crash", "helper", "elevate", "7z", "shim"}

// portableExe : le programme principal d'un logiciel portable (le .exe dont le nom ressemble le plus au logiciel).
func portableExe(a App) string {
	best, bestScore, bestLen, count, only := "", -1, 1<<30, 0, ""
	for _, d := range portableDirs(a) {
		filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() {
				if strings.Count(strings.TrimPrefix(p, d), string(filepath.Separator)) > 3 {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.ToLower(filepath.Ext(p)) != ".exe" {
				return nil
			}
			low := strings.ToLower(e.Name())
			for _, w := range skipExe {
				if strings.Contains(low, w) && !strings.Contains(strings.ToLower(normName(a.Name)), w) {
					return nil
				}
			}
			count++
			only = p
			s := matchScore(e.Name(), a.Name)
			if s > bestScore || (s == bestScore && len(p) < bestLen) {
				best, bestScore, bestLen = p, s, len(p)
			}
			return nil
		})
	}
	if bestScore > 0 {
		return best
	}
	if count == 1 {
		return only
	}
	return ""
}

// ensureStartMenu ajoute un raccourci dans le menu Démarrer à un logiciel portable qui n'en a pas.
func ensureStartMenu(a App, admin bool) {
	sd, ok := getShellDirs()
	if !ok || startMenuShortcut(sd, a.Name) != "" {
		return // déjà présent dans le menu Démarrer
	}
	exe := portableExe(a)
	if exe == "" {
		return
	}
	root := sd.startMenu
	if admin && sd.commonStartMenu != "" {
		root = sd.commonStartMenu
	}
	if root == "" {
		return
	}
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) || r < 32 {
			return -1
		}
		return r
	}, a.Name)
	if name == "" {
		return
	}
	lnk := filepath.Join(root, "Programs", name+".lnk")
	if createShortcut(exe, lnk) == nil {
		notifyShell(lnk, true)
	}
}
