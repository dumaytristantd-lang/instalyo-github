//go:build windows

package main

// Bureau Windows en code natif (sans PowerShell) :
//   - dossiers du bureau et du menu Démarrer (SHGetKnownFolderPath) ;
//   - placement des icônes en pilotant l'Explorateur par ses interfaces COM
//     (IShellWindows → IShellBrowser → IFolderView), dans le processus de l'utilisateur.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	ole32   = syscall.NewLazyDLL("ole32.dll")
	shlwapi = syscall.NewLazyDLL("shlwapi.dll")

	pCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	pCoUninitialize       = ole32.NewProc("CoUninitialize")
	pCoCreateInstance     = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree        = ole32.NewProc("CoTaskMemFree")
	pSHGetKnownFolderPath = shell32.NewProc("SHGetKnownFolderPath")
	pSHChangeNotify       = shell32.NewProc("SHChangeNotify")
	pStrRetToBufW         = shlwapi.NewProc("StrRetToBufW")
)

type guid struct {
	d1     uint32
	d2, d3 uint16
	d4     [8]byte
}

func mustGUID(s string) guid {
	s = strings.Trim(s, "{}")
	h := func(t string) uint64 { v, _ := strconv.ParseUint(t, 16, 64); return v }
	p := strings.Split(s, "-")
	g := guid{d1: uint32(h(p[0])), d2: uint16(h(p[1])), d3: uint16(h(p[2]))}
	rest := p[3] + p[4]
	for i := 0; i < 8; i++ {
		g.d4[i] = byte(h(rest[i*2 : i*2+2]))
	}
	return g
}

var (
	folderDesktop         = mustGUID("B4BFCC3A-DB2C-424C-B029-7FE99A87C641")
	folderPublicDesktop   = mustGUID("C4AA340D-F20F-4863-AFEF-F87EF2E6BA25")
	folderStartMenu       = mustGUID("625B53C3-AB48-4EC1-BA1F-A1EF4146FC19")
	folderCommonStartMenu = mustGUID("A4115719-D62E-491D-AA7C-E74B8BE3B067")

	clsidShellWindows  = mustGUID("9BA05972-F6A8-11CF-A442-00A0C90A8F39")
	iidShellWindows    = mustGUID("85CB6900-4D95-11CF-960C-0080C7F4EE85")
	iidServiceProvider = mustGUID("6D5140C1-7436-11CE-8034-00AA006009FA")
	sidTopLevelBrowser = mustGUID("4C96BE40-915C-11CF-99D3-00AA004AE837")
	iidShellBrowser    = mustGUID("000214E2-0000-0000-C000-000000000046")
	iidFolderView      = mustGUID("CDE725B0-CCC9-4519-917E-325D72FAB4CE")
	iidFolderView2     = mustGUID("1AF3A467-214F-4298-908E-06B03E0B39F9")
	iidShellFolder     = mustGUID("000214E6-0000-0000-C000-000000000046")
	clsidShellLink     = mustGUID("00021401-0000-0000-C000-000000000046")
	iidShellLinkW      = mustGUID("000214F9-0000-0000-C000-000000000046")
	iidPersistFile     = mustGUID("0000010B-0000-0000-C000-000000000046")
)

func knownFolder(id guid) string {
	var p *uint16
	r, _, _ := pSHGetKnownFolderPath.Call(uintptr(unsafe.Pointer(&id)), 0, 0, uintptr(unsafe.Pointer(&p)))
	if r != 0 || p == nil {
		return ""
	}
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return syscall.UTF16ToString((*[32768]uint16)(unsafe.Pointer(p))[:])
}

func getShellDirs() (shellDirs, bool) {
	sd := shellDirs{
		desktop:         knownFolder(folderDesktop),
		commonDesktop:   knownFolder(folderPublicDesktop),
		startMenu:       knownFolder(folderStartMenu),
		commonStartMenu: knownFolder(folderCommonStartMenu),
	}
	return sd, sd.desktop != ""
}

// notifyShell signale à l'Explorateur qu'un raccourci a été ajouté ou retiré (le bureau se met à jour tout de suite).
func notifyShell(path string, created bool) {
	ev := uintptr(0x4) // SHCNE_DELETE
	if created {
		ev = 0x2 // SHCNE_CREATE
	}
	pSHChangeNotify.Call(ev, 0x5 /* SHCNF_PATHW */, uintptr(unsafe.Pointer(w16(path))), 0)
}

// ---------- appels COM ----------

// com : un objet COM (pointeur vers sa table de méthodes).
type com struct{ p unsafe.Pointer }

func (o com) ok() bool { return o.p != nil }
func (o com) call(i int, args ...uintptr) uintptr {
	vtbl := (*[64]uintptr)(*(*unsafe.Pointer)(o.p))
	r, _, _ := syscall.SyscallN(vtbl[i], append([]uintptr{uintptr(o.p)}, args...)...)
	return r
}
func (o com) release() {
	if o.ok() {
		o.call(2)
	}
}
func (o com) query(iid guid) com {
	var p unsafe.Pointer
	if o.call(0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&p))) != 0 {
		return com{}
	}
	return com{p}
}

type variant struct {
	vt  uint16
	_   [3]uint16
	val int64
	_   int64
}

type point struct{ x, y int32 }

// desktopView : la vue des icônes du bureau (IFolderView), obtenue auprès de l'Explorateur.
func desktopView() (com, error) {
	var sw unsafe.Pointer
	if r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellWindows)), 0, 0x17, /* CLSCTX_ALL */
		uintptr(unsafe.Pointer(&iidShellWindows)), uintptr(unsafe.Pointer(&sw))); r != 0 {
		return com{}, fmt.Errorf("ShellWindows 0x%X", r)
	}
	defer com{sw}.release()
	loc := variant{vt: 3 /* VT_I4 */, val: 0 /* CSIDL_DESKTOP */}
	var root variant
	var hwnd int32
	var disp unsafe.Pointer
	// IShellWindows::FindWindowSW (n° 15) : SWC_DESKTOP, SWFO_NEEDDISPATCH
	if r := (com{sw}).call(15, uintptr(unsafe.Pointer(&loc)), uintptr(unsafe.Pointer(&root)), 8,
		uintptr(unsafe.Pointer(&hwnd)), 1, uintptr(unsafe.Pointer(&disp))); r != 0 || disp == nil {
		return com{}, fmt.Errorf("bureau introuvable 0x%X", r)
	}
	defer com{disp}.release()
	sp := com{disp}.query(iidServiceProvider)
	if !sp.ok() {
		return com{}, fmt.Errorf("IServiceProvider")
	}
	defer sp.release()
	var browser unsafe.Pointer
	if r := sp.call(3, uintptr(unsafe.Pointer(&sidTopLevelBrowser)), uintptr(unsafe.Pointer(&iidShellBrowser)), uintptr(unsafe.Pointer(&browser))); r != 0 {
		return com{}, fmt.Errorf("IShellBrowser 0x%X", r)
	}
	defer com{browser}.release()
	var view unsafe.Pointer
	if r := (com{browser}).call(15, uintptr(unsafe.Pointer(&view))); r != 0 || view == nil { // QueryActiveShellView
		return com{}, fmt.Errorf("vue du bureau 0x%X", r)
	}
	defer com{view}.release()
	fv := com{view}.query(iidFolderView)
	if !fv.ok() {
		return com{}, fmt.Errorf("IFolderView")
	}
	return fv, nil
}

func itemName(folder com, pidl unsafe.Pointer) string {
	var strret [272]byte
	if folder.call(11, uintptr(pidl), 0x8001 /* SHGDN_INFOLDER|SHGDN_FORPARSING */, uintptr(unsafe.Pointer(&strret[0]))) != 0 {
		return ""
	}
	buf := make([]uint16, 1024)
	pStrRetToBufW.Call(uintptr(unsafe.Pointer(&strret[0])), uintptr(pidl), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return filepath.Base(syscall.UTF16ToString(buf))
}

func baseNoExt(s string) string { return strings.ToLower(strings.TrimSuffix(s, filepath.Ext(s))) }

// applyPositions place les icônes du plan sur le bureau et renvoie un court compte rendu.
func applyPositions(planPath string) string {
	b, err := os.ReadFile(planPath)
	if err != nil {
		return ""
	}
	type cell struct{ c, r int32 }
	want := map[string]cell{} // nom de fichier en minuscules → case
	for _, l := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		f := strings.Split(strings.TrimSpace(l), "\t")
		if len(f) != 3 || f[0] == "" || strings.ContainsAny(f[0], `\/:*?"<>|`) {
			continue
		}
		c, e1 := strconv.Atoi(f[1])
		r, e2 := strconv.Atoi(f[2])
		if e1 != nil || e2 != nil || c < 0 || r < 0 || c > 40 || r > 30 {
			continue
		}
		want[strings.ToLower(f[0])] = cell{int32(c), int32(r)}
	}
	total := len(want)
	if total == 0 {
		return ""
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pCoInitializeEx.Call(0, 0x2 /* COINIT_APARTMENTTHREADED */)
	defer pCoUninitialize.Call()

	var fv com
	for try := 0; try < 10 && !fv.ok(); try++ {
		if fv, err = desktopView(); !fv.ok() {
			time.Sleep(time.Second)
		}
	}
	if !fv.ok() {
		return fmt.Sprintf("0/%d (%v)", total, err)
	}
	defer fv.release()
	// « Organisation automatique » empêche de choisir les places : on la désactive (IFolderView2).
	if fv.call(14) == 0 { // GetAutoArrange : S_OK = activée
		if fv2 := fv.query(iidFolderView2); fv2.ok() {
			fv2.call(24, 0x1 /* FWF_AUTOARRANGE */, 0) // SetCurrentFolderFlags
			fv2.release()
		}
	}
	var folderP unsafe.Pointer
	if fv.call(5, uintptr(unsafe.Pointer(&iidShellFolder)), uintptr(unsafe.Pointer(&folderP))) != 0 || folderP == nil {
		return fmt.Sprintf("0/%d (IShellFolder)", total)
	}
	folder := com{folderP}
	defer folder.release()
	var sp point
	fv.call(12, uintptr(unsafe.Pointer(&sp))) // GetSpacing
	if sp.x <= 0 || sp.y <= 0 {
		fv.call(13, uintptr(unsafe.Pointer(&sp))) // GetDefaultSpacing
	}
	if sp.x <= 0 || sp.y <= 0 {
		sp = point{76, 100}
	}
	placed := 0
	for try := 0; try < 12 && len(want) > 0; try++ {
		var n int32
		fv.call(7, 2 /* SVGIO_ALLVIEW */, uintptr(unsafe.Pointer(&n)))
		for i := int32(0); i < n && len(want) > 0; i++ {
			var pidl unsafe.Pointer
			if fv.call(6, uintptr(i), uintptr(unsafe.Pointer(&pidl))) != 0 || pidl == nil {
				continue
			}
			name := strings.ToLower(itemName(folder, pidl))
			key, ok := name, false
			if _, ok = want[key]; !ok { // le nom affiché peut ne pas avoir l'extension
				for k := range want {
					if baseNoExt(k) == baseNoExt(name) {
						key, ok = k, true
						break
					}
				}
			}
			if ok {
				c := want[key]
				pt := point{c.c * sp.x, c.r * sp.y}
				if fv.call(16, 1, uintptr(unsafe.Pointer(&pidl)), uintptr(unsafe.Pointer(&pt)), 0x80 /* SVSI_POSITIONITEM */) == 0 {
					placed++
					delete(want, key)
				}
			}
			pCoTaskMemFree.Call(uintptr(pidl))
		}
		if len(want) > 0 {
			time.Sleep(time.Second) // un raccourci tout juste créé peut mettre un instant à apparaître
		}
	}
	return fmt.Sprintf("%d/%d", placed, total)
}

// createShortcut crée un raccourci .lnk vers un programme (IShellLinkW + IPersistFile).
func createShortcut(target, lnk string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pCoInitializeEx.Call(0, 0x2)
	defer pCoUninitialize.Call()
	var p unsafe.Pointer
	if r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 0x1, /* CLSCTX_INPROC_SERVER */
		uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&p))); r != 0 || p == nil {
		return fmt.Errorf("ShellLink 0x%X", r)
	}
	sl := com{p}
	defer sl.release()
	sl.call(20, uintptr(unsafe.Pointer(w16(target))))              // SetPath
	sl.call(9, uintptr(unsafe.Pointer(w16(filepath.Dir(target))))) // SetWorkingDirectory
	sl.call(17, uintptr(unsafe.Pointer(w16(target))), 0)           // SetIconLocation
	pf := sl.query(iidPersistFile)
	if !pf.ok() {
		return fmt.Errorf("IPersistFile")
	}
	defer pf.release()
	os.MkdirAll(filepath.Dir(lnk), 0o755)
	if r := pf.call(6, uintptr(unsafe.Pointer(w16(lnk))), 1); r != 0 { // Save
		return fmt.Errorf("enregistrement 0x%X", r)
	}
	return nil
}
