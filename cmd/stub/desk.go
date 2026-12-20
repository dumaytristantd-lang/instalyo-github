package main

// Mode Pro : icônes du bureau.
//
// Avant les installations, on note les raccourcis déjà présents sur le bureau. Après :
//   - les raccourcis ajoutés pour un logiciel sans icône demandée sont retirés ;
//   - un logiciel qui doit avoir son icône la reçoit (copie de son raccourci du menu Démarrer) ;
//   - avec « clean », les autres raccourcis ajoutés pendant l'installation sont retirés aussi.
// Les raccourcis déjà présents avant l'installation ne sont jamais touchés.
// Les positions sont appliquées par le processus sans droits administrateur (celui de l'utilisateur,
// qui seul peut piloter l'Explorateur), à partir d'un petit fichier « plan ».

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

type DeskIcon struct {
	N string `json:"n"`           // nom du logiciel (comme dans la liste)
	C int    `json:"c,omitempty"` // colonne (0 = la plus à gauche)
	R int    `json:"r,omitempty"` // ligne (0 = en haut)
	P bool   `json:"p,omitempty"` // une place a été choisie
}

type Desk struct {
	Icons []DeskIcon `json:"icons"`           // logiciels qui doivent avoir leur icône
	Clean bool       `json:"clean,omitempty"` // retirer les autres raccourcis ajoutés pendant l'installation
}

func (d *Desk) sanitize(apps []App) {
	known := map[string]bool{}
	for _, a := range apps {
		known[a.Name] = true
	}
	clean := d.Icons[:0]
	for _, ic := range d.Icons {
		if !known[ic.N] || ic.C < 0 || ic.C > 40 || ic.R < 0 || ic.R > 30 {
			continue
		}
		clean = append(clean, ic)
		if len(clean) == 300 {
			break
		}
	}
	d.Icons = clean
}

func (d *Desk) hasPositions() bool {
	for _, ic := range d.Icons {
		if ic.P {
			return true
		}
	}
	return false
}

type shellDirs struct{ desktop, commonDesktop, startMenu, commonStartMenu string }

func getShellDirs() (shellDirs, bool) {
	out, err := run("powershell", "-NoProfile", "-NonInteractive", "-Command",
		"[Environment]::GetFolderPath('Desktop');[Environment]::GetFolderPath('CommonDesktopDirectory');"+
			"[Environment]::GetFolderPath('StartMenu');[Environment]::GetFolderPath('CommonStartMenu')")
	if err != nil {
		return shellDirs{}, false
	}
	var f []string
	for _, l := range cleanLines(out) {
		if l = strings.TrimSpace(l); l != "" {
			f = append(f, l)
		}
	}
	if len(f) != 4 || f[0] == "" {
		return shellDirs{}, false
	}
	return shellDirs{f[0], f[1], f[2], f[3]}, true
}

func isShortcut(name string) bool {
	e := strings.ToLower(filepath.Ext(name))
	return e == ".lnk" || e == ".url"
}

// deskFiles : raccourcis du bureau de l'utilisateur et du bureau commun.
func deskFiles(sd shellDirs) map[string]bool {
	m := map[string]bool{}
	for _, dir := range []string{sd.desktop, sd.commonDesktop} {
		if dir == "" {
			continue
		}
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !e.IsDir() && isShortcut(e.Name()) {
				m[filepath.Join(dir, e.Name())] = true
			}
		}
	}
	return m
}

// normName : minuscules, lettres et chiffres seulement (« VLC media player » → « vlcmediaplayer »).
func normName(s string) string {
	s = strings.TrimSuffix(s, filepath.Ext(s))
	for _, cut := range []string{" - Raccourci", " - Shortcut", " - Verknüpfung", " - Acceso directo"} {
		s = strings.TrimSuffix(s, cut)
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var vendorWords = []string{"microsoft", "google", "mozilla", "adobe", "the"}

// matchScore : à quel point un nom de raccourci correspond à un logiciel (0 = pas du tout).
func matchScore(shortcut, app string) int {
	n := normName(shortcut)
	best := 0
	cands := []string{normName(app)}
	low := strings.ToLower(app)
	for _, v := range vendorWords {
		if strings.HasPrefix(low, v+" ") {
			cands = append(cands, normName(app[len(v)+1:]))
		}
	}
	for _, a := range cands {
		switch {
		case a == "" || n == "":
		case n == a:
			best = max(best, 3)
		case len(a) >= 3 && len(n) >= 3 && (strings.HasPrefix(n, a) || strings.HasPrefix(a, n)):
			best = max(best, 2)
		case len(a) >= 4 && len(n) >= 4 && (strings.Contains(n, a) || strings.Contains(a, n)):
			best = max(best, 1)
		}
	}
	return best
}

// bestApp : le logiciel de la liste qui correspond le mieux à ce raccourci (-1 si aucun).
func bestApp(shortcut string, apps []App) int {
	bi, bs := -1, 0
	for i, a := range apps {
		s := matchScore(shortcut, a.Name)
		if s > bs || (s == bs && s > 0 && len(a.Name) > len(apps[bi].Name)) {
			bi, bs = i, s
		}
	}
	return bi
}

var skipWords = []string{"uninstall", "désinstall", "desinstal", "deinstall", "readme", "lisez", "help", "aide", "manual", "manuel",
	"website", "site web", "documentation", "release notes", "license", "licence", "changelog", "safe mode", "mode sans"}

// startMenuShortcut : le raccourci du menu Démarrer d'un logiciel (le plus proche de son nom).
func startMenuShortcut(sd shellDirs, app string) string {
	best, bestScore := "", 0
	for _, root := range []string{sd.commonStartMenu, sd.startMenu} {
		if root == "" {
			continue
		}
		filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || strings.ToLower(filepath.Ext(p)) != ".lnk" {
				return nil
			}
			low := strings.ToLower(e.Name())
			for _, w := range skipWords {
				if strings.Contains(low, w) {
					return nil
				}
			}
			s := matchScore(e.Name(), app)
			if s > bestScore || (s == bestScore && s > 0 && len(e.Name()) < len(filepath.Base(best))) {
				best, bestScore = p, s
			}
			return nil
		})
	}
	if bestScore < 2 { // une simple ressemblance ne suffit pas pour ajouter une icône
		return ""
	}
	return best
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

// deskApply arrange le bureau après les installations et renvoie le plan des positions
// (une ligne « nom du raccourci <tab> colonne <tab> ligne » par icône placée).
func deskApply(p *Payload, sd shellDirs, before map[string]bool) (plan []string, summary string) {
	want := map[int]DeskIcon{} // index dans p.Apps → icône voulue
	for _, ic := range p.Desk.Icons {
		for i, a := range p.Apps {
			if a.Name == ic.N {
				want[i] = ic
			}
		}
	}
	have := map[int]string{} // logiciel → raccourci sur le bureau
	removed, added := 0, 0
	after := deskFiles(sd)
	// raccourcis ajoutés pendant l'installation
	for f := range after {
		if before[f] {
			continue
		}
		i := bestApp(filepath.Base(f), p.Apps)
		_, wanted := want[i]
		switch {
		case i >= 0 && wanted && have[i] == "":
			have[i] = f
		case i >= 0 || p.Desk.Clean:
			if os.Remove(f) == nil {
				removed++
			}
		}
	}
	// raccourcis déjà présents avant (on ne les touche pas, mais ils comptent comme « icône présente »)
	for f := range after {
		if !before[f] {
			continue
		}
		if i := bestApp(filepath.Base(f), p.Apps); i >= 0 {
			if _, ok := want[i]; ok && have[i] == "" && matchScore(filepath.Base(f), p.Apps[i].Name) >= 2 {
				have[i] = f
			}
		}
	}
	// icônes voulues mais absentes : copie du raccourci du menu Démarrer
	for i := range want {
		if have[i] != "" {
			continue
		}
		if src := startMenuShortcut(sd, p.Apps[i].Name); src != "" {
			dst := filepath.Join(sd.desktop, filepath.Base(src))
			if _, err := os.Stat(dst); err == nil || copyFile(src, dst) == nil {
				have[i] = dst
				added++
			}
		}
	}
	for i, ic := range want {
		if ic.P && have[i] != "" {
			plan = append(plan, fmt.Sprintf("%s\t%d\t%d", filepath.Base(have[i]), ic.C, ic.R))
		}
	}
	missing := 0
	for i := range want {
		if have[i] == "" {
			missing++
		}
	}
	summary = fmt.Sprintf(tr("Bureau : %d icône(s) ajoutée(s), %d retirée(s).", "Desktop: %d icon(s) added, %d removed."), added, removed)
	if missing > 0 {
		summary += " " + fmt.Sprintf(tr("%d icône(s) introuvable(s).", "%d icon(s) not found."), missing)
	}
	return plan, summary
}

func writePlan(path string, plan []string) {
	tmp := path + ".tmp"
	if os.WriteFile(tmp, []byte("\ufeff"+strings.Join(plan, "\r\n")+"\r\n"), 0o644) == nil {
		os.Rename(tmp, path)
	}
}

// applyPositions place les icônes du plan sur le bureau, en pilotant l'Explorateur (sans droits élevés).
func applyPositions(planPath string) string {
	b, err := os.ReadFile(planPath)
	if err != nil || len(strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))) == 0 {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") { // contrôle : nom de fichier simple, nombres
		f := strings.Split(strings.TrimSpace(strings.TrimPrefix(l, "\ufeff")), "\t")
		if len(f) == 1 && f[0] == "" {
			continue
		}
		if len(f) != 3 || strings.ContainsAny(f[0], `\/:*?"<>|`) {
			return "plan invalide"
		}
		for _, n := range f[1:] {
			if _, err := strconv.Atoi(n); err != nil {
				return "plan invalide"
			}
		}
	}
	script := filepath.Join(os.TempDir(), fmt.Sprintf("instalyo-bureau-%d.ps1", os.Getpid()))
	if err := os.WriteFile(script, []byte(positionScript), 0o644); err != nil {
		return err.Error()
	}
	defer os.Remove(script)
	out, _ := run("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-STA", "-File", script, "-List", planPath)
	return strings.TrimSpace(string(out))
}

// positionScript : PowerShell + C# (interfaces COM de l'Explorateur : IShellWindows → IShellBrowser →
// IFolderView). Désactive « Organisation automatique », puis place chaque raccourci du plan sur sa case.
const positionScript = `param([string]$List)
$ErrorActionPreference = 'Stop'
$code = @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
public static class InstalyoDesk {
  [StructLayout(LayoutKind.Sequential)] public struct POINT { public int X; public int Y; }
  [ComImport, Guid("6D5140C1-7436-11CE-8034-00AA006009FA"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IServiceProvider { void QueryService(ref Guid sid, ref Guid iid, [MarshalAs(UnmanagedType.IUnknown)] out object o); }
  [ComImport, Guid("000214E2-0000-0000-C000-000000000046"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IShellBrowser {
    void GetWindow(out IntPtr h); void ContextSensitiveHelp(bool f);
    void InsertMenusSB(IntPtr a, IntPtr b); void SetMenuSB(IntPtr a, IntPtr b, IntPtr c); void RemoveMenusSB(IntPtr a);
    void SetStatusTextSB(IntPtr a); void EnableModelessSB(bool a); void TranslateAcceleratorSB(IntPtr a, ushort b);
    void BrowseObject(IntPtr a, uint b); void GetViewStateStream(uint a, out IntPtr b); void GetControlWindow(uint a, out IntPtr b);
    void SendControlMsg(uint a, uint b, IntPtr c, IntPtr d, out IntPtr e);
    void QueryActiveShellView([MarshalAs(UnmanagedType.IUnknown)] out object v);
  }
  [ComImport, Guid("cde725b0-ccc9-4519-917e-325d72fab4ce"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IFolderView {
    void GetCurrentViewMode(out uint m); void SetCurrentViewMode(uint m);
    void GetFolder(ref Guid iid, [MarshalAs(UnmanagedType.IUnknown)] out object o);
    void Item(int i, out IntPtr pidl); void ItemCount(uint f, out int n);
    void Items(uint f, ref Guid iid, [MarshalAs(UnmanagedType.IUnknown)] out object o);
    void GetSelectionMarkedItem(out int i); void GetFocusedItem(out int i);
    void GetItemPosition(IntPtr pidl, out POINT pt); void GetSpacing(ref POINT pt); void GetDefaultSpacing(out POINT pt);
    [PreserveSig] int GetAutoArrange(); void SelectItem(int i, uint f);
    void SelectAndPositionItems(uint n, [MarshalAs(UnmanagedType.LPArray)] IntPtr[] pidls, [MarshalAs(UnmanagedType.LPArray)] POINT[] pts, uint f);
  }
  [ComImport, Guid("1af3a467-214f-4298-908e-06b03e0b39f9"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IFolderView2 {
    void GetCurrentViewMode(out uint m); void SetCurrentViewMode(uint m);
    void GetFolder(ref Guid iid, [MarshalAs(UnmanagedType.IUnknown)] out object o);
    void Item(int i, out IntPtr pidl); void ItemCount(uint f, out int n);
    void Items(uint f, ref Guid iid, [MarshalAs(UnmanagedType.IUnknown)] out object o);
    void GetSelectionMarkedItem(out int i); void GetFocusedItem(out int i);
    void GetItemPosition(IntPtr pidl, out POINT pt); void GetSpacing(ref POINT pt); void GetDefaultSpacing(out POINT pt);
    [PreserveSig] int GetAutoArrange(); void SelectItem(int i, uint f);
    void SelectAndPositionItems(uint n, IntPtr pidls, IntPtr pts, uint f);
    void SetGroupBy(IntPtr key, bool asc); void GetGroupBy(IntPtr key, out bool asc);
    void SetViewProperty(IntPtr pidl, IntPtr key, IntPtr pv); void GetViewProperty(IntPtr pidl, IntPtr key, IntPtr pv);
    void SetTileViewProperties(IntPtr pidl, IntPtr s); void SetExtendedTileViewProperties(IntPtr pidl, IntPtr s);
    void SetText(int t, IntPtr s);
    void SetCurrentFolderFlags(uint mask, uint flags); void GetCurrentFolderFlags(out uint flags);
  }
  [ComImport, Guid("000214E6-0000-0000-C000-000000000046"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IShellFolder {
    void ParseDisplayName(IntPtr h, IntPtr b, IntPtr name, IntPtr eaten, out IntPtr pidl, IntPtr attr);
    void EnumObjects(IntPtr h, uint f, out IntPtr e);
    void BindToObject(IntPtr p, IntPtr b, ref Guid r, out IntPtr o);
    void BindToStorage(IntPtr p, IntPtr b, ref Guid r, out IntPtr o);
    [PreserveSig] int CompareIDs(IntPtr l, IntPtr a, IntPtr b);
    void CreateViewObject(IntPtr h, ref Guid r, out IntPtr o);
    void GetAttributesOf(uint c, IntPtr a, ref uint f);
    void GetUIObjectOf(IntPtr h, uint c, IntPtr a, ref Guid r, IntPtr res, out IntPtr o);
    void GetDisplayNameOf(IntPtr pidl, uint flags, IntPtr strret);
    void SetNameOf(IntPtr h, IntPtr p, IntPtr n, uint f, out IntPtr o);
  }
  [DllImport("shlwapi.dll", CharSet = CharSet.Unicode)] static extern int StrRetToBuf(IntPtr pstr, IntPtr pidl, StringBuilder buf, int cch);

  static IFolderView DesktopView() {
    Type t = Type.GetTypeFromCLSID(new Guid("9BA05972-F6A8-11CF-A442-00A0C90A8F39"));
    dynamic windows = Activator.CreateInstance(t);
    object loc = 0; object root = null; int hwnd;
    object disp = windows.FindWindowSW(ref loc, ref root, 8, out hwnd, 1);
    Guid sid = new Guid("4C96BE40-915C-11CF-99D3-00AA004AE837"), iid = typeof(IShellBrowser).GUID;
    object browser; ((IServiceProvider)disp).QueryService(ref sid, ref iid, out browser);
    object view; ((IShellBrowser)browser).QueryActiveShellView(out view);
    return (IFolderView)view;
  }
  static string NameOf(IShellFolder folder, IntPtr pidl) {
    IntPtr sr = Marshal.AllocCoTaskMem(1024);
    try {
      for (int i = 0; i < 1024; i++) Marshal.WriteByte(sr, i, 0);
      folder.GetDisplayNameOf(pidl, 0x8001, sr);
      var sb = new StringBuilder(1024);
      StrRetToBuf(sr, pidl, sb, sb.Capacity);
      return sb.ToString();
    } finally { Marshal.FreeCoTaskMem(sr); }
  }
  public static string Run(string[] lines) {
    var want = new Dictionary<string, int[]>(StringComparer.OrdinalIgnoreCase);
    foreach (var l in lines) {
      var f = l.Trim(new char[] { '\uFEFF', ' ', '\r' }).Split('\t');
      if (f.Length == 3) want[f[0]] = new int[] { int.Parse(f[1]), int.Parse(f[2]) };
    }
    IFolderView fv = DesktopView();
    var fv2 = fv as IFolderView2;
    if (fv2 != null) { try { fv2.SetCurrentFolderFlags(1, 0); } catch { } }
    Guid iidSF = typeof(IShellFolder).GUID; object fo; fv.GetFolder(ref iidSF, out fo);
    var folder = (IShellFolder)fo;
    POINT sp = new POINT(); fv.GetSpacing(ref sp);
    if (sp.X <= 0 || sp.Y <= 0) fv.GetDefaultSpacing(out sp);
    int placed = 0;
    for (int attempt = 0; attempt < 8 && want.Count > 0; attempt++) {
      int n; fv.ItemCount(2, out n);
      for (int i = 0; i < n && want.Count > 0; i++) {
        IntPtr pidl; fv.Item(i, out pidl);
        try {
          string name = System.IO.Path.GetFileName(NameOf(folder, pidl));
          int[] cr;
          if (!want.TryGetValue(name, out cr)) continue;
          var pt = new POINT { X = cr[0] * sp.X, Y = cr[1] * sp.Y };
          fv.SelectAndPositionItems(1, new IntPtr[] { pidl }, new POINT[] { pt }, 0x80);
          want.Remove(name); placed++;
        } finally { Marshal.FreeCoTaskMem(pidl); }
      }
      if (want.Count > 0) Thread.Sleep(1000);
    }
    return "places=" + placed + " manquantes=" + want.Count;
  }
}
'@
Add-Type -TypeDefinition $code -ReferencedAssemblies Microsoft.CSharp
$lines = [System.IO.File]::ReadAllLines($List, [System.Text.Encoding]::UTF8)
[InstalyoDesk]::Run($lines)
`
