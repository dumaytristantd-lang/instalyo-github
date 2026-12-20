//go:build windows

package main

// Fenêtre d'avancement en Win32 pur (aucune dépendance) :
// bandeau Instalyo, étape en cours, barre de progression, liste des logiciels avec
// leur logo et leur état, résumé final et bouton Annuler / Fermer.

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW     = user32.NewProc("RegisterClassExW")
	pCreateWindowExW      = user32.NewProc("CreateWindowExW")
	pDefWindowProcW       = user32.NewProc("DefWindowProcW")
	pGetMessageW          = user32.NewProc("GetMessageW")
	pTranslateMessage     = user32.NewProc("TranslateMessage")
	pDispatchMessageW     = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW     = user32.NewProc("IsDialogMessageW")
	pPostMessageW         = user32.NewProc("PostMessageW")
	pSendMessageW         = user32.NewProc("SendMessageW")
	pPostQuitMessage      = user32.NewProc("PostQuitMessage")
	pShowWindow           = user32.NewProc("ShowWindow")
	pUpdateWindow         = user32.NewProc("UpdateWindow")
	pEnableWindow         = user32.NewProc("EnableWindow")
	pSetWindowTextW       = user32.NewProc("SetWindowTextW")
	pMessageBoxW          = user32.NewProc("MessageBoxW")
	pLoadCursorW          = user32.NewProc("LoadCursorW")
	pLoadIconW            = user32.NewProc("LoadIconW")
	pGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	pDestroyWindow        = user32.NewProc("DestroyWindow")
	pAdjustWindowRectEx   = user32.NewProc("AdjustWindowRectEx")
	pSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	pGetDpiForSystem      = user32.NewProc("GetDpiForSystem")
	pFlashWindow          = user32.NewProc("FlashWindow")
	pMessageBeep          = user32.NewProc("MessageBeep")
	pBeginPaint           = user32.NewProc("BeginPaint")
	pEndPaint             = user32.NewProc("EndPaint")
	pFillRect             = user32.NewProc("FillRect")
	pGetDC                = user32.NewProc("GetDC")
	pReleaseDC            = user32.NewProc("ReleaseDC")
	pSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	pCreateFontW          = gdi32.NewProc("CreateFontW")
	pShellExecuteExW      = shell32.NewProc("ShellExecuteExW")
	pWaitForSingleObject  = kernel32.NewProc("WaitForSingleObject")
	pCloseHandle          = kernel32.NewProc("CloseHandle")
	pCreateSolidBrush     = gdi32.NewProc("CreateSolidBrush")
	pSetBkColor           = gdi32.NewProc("SetBkColor")
	pSetTextColor         = gdi32.NewProc("SetTextColor")
	pCreateDIBSection     = gdi32.NewProc("CreateDIBSection")
	pDeleteObject         = gdi32.NewProc("DeleteObject")
	pCreateCompatibleDC   = gdi32.NewProc("CreateCompatibleDC")
	pSelectObject         = gdi32.NewProc("SelectObject")
	pSetBkMode            = gdi32.NewProc("SetBkMode")
	pDeleteDC             = gdi32.NewProc("DeleteDC")
	pGdiFlush             = gdi32.NewProc("GdiFlush")
	pDrawTextW            = user32.NewProc("DrawTextW")
	pGetDeviceCaps        = gdi32.NewProc("GetDeviceCaps")
	pGetModuleHandleW     = kernel32.NewProc("GetModuleHandleW")
	pCreateActCtxW        = kernel32.NewProc("CreateActCtxW")
	pActivateActCtx       = kernel32.NewProc("ActivateActCtx")
	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
	pImageListCreate      = comctl32.NewProc("ImageList_Create")
	pImageListAdd         = comctl32.NewProc("ImageList_Add")
	pShellExecuteW        = shell32.NewProc("ShellExecuteW")
)

const (
	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsExClientEdge = 0x00000200

	wmDestroy        = 0x0002
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmSetFont        = 0x0030
	wmCommand        = 0x0111
	wmCtlColorStatic = 0x0138
	wmApp            = 0x8000

	ssLeft    = 0x0
	bsPush    = 0x0
	bsDefPush = 0x1

	pbmSetRange32 = 0x0406
	pbmSetPos     = 0x0402

	lvsReport        = 0x0001
	lvsSingleSel     = 0x0004
	lvsNoSortHeader  = 0x8000
	lvsShowSelAlways = 0x0008
	lvmFirst         = 0x1000
	lvmSetImageList  = lvmFirst + 3
	lvmEnsureVisible = lvmFirst + 19
	lvmSetExStyle    = lvmFirst + 54
	lvmInsertItemW   = lvmFirst + 77
	lvmInsertColW    = lvmFirst + 97
	lvmSetItemW      = lvmFirst + 76
	lvmSetItemTextW  = lvmFirst + 116
	lvmDeleteAll     = lvmFirst + 9
	lvifText         = 0x1
	lvifImage        = 0x2
	lvcfWidth        = 0x2
	lvcfText         = 0x4
	lvsExFullRow     = 0x20
	lvsExDoubleBuf   = 0x10000

	idButton  = 100
	mbYesNo   = 0x4
	mbIconQ   = 0x20
	mbIconErr = 0x10
	idYes     = 6
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

type rect struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type lvColumn struct {
	mask       uint32
	fmt        int32
	cx         int32
	pszText    *uint16
	cchTextMax int32
	iSubItem   int32
	iImage     int32
	iOrder     int32
}

type lvItem struct {
	mask       uint32
	iItem      int32
	iSubItem   int32
	state      uint32
	stateMask  uint32
	pszText    *uint16
	cchTextMax int32
	iImage     int32
	lParam     uintptr
	iIndent    int32
	iGroupId   int32
	cColumns   uint32
	puColumns  *uint32
	piColFmt   *int32
	iGroup     int32
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type actCtx struct {
	cbSize                 uint32
	dwFlags                uint32
	lpSource               *uint16
	wProcessorArchitecture uint16
	wLangId                uint16
	lpAssemblyDirectory    *uint16
	lpResourceName         *uint16
	lpApplicationName      *uint16
	hModule                uintptr
}

func w16(s string) *uint16     { p, _ := syscall.UTF16PtrFromString(s); return p }
func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

// ---------- petits utilitaires Windows utilisés aussi par main.go ----------

func fatal(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(w16(text))), uintptr(unsafe.Pointer(w16(title))), mbIconErr)
}

func isAdmin() bool {
	f, err := os.Open(`\\.\PHYSICALDRIVE0`)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

// Relance le programme avec les droits administrateur (une seule demande Windows).
// wait permet d'attendre la copie administrateur (pour placer les icônes sans droits élevés).
func relaunchElevated(args string) (ok bool, wait func(ms uint32) bool) {
	exe, err := os.Executable()
	if err != nil {
		return false, nil
	}
	type shellExecuteInfo struct {
		cbSize       uint32
		fMask        uint32
		hwnd         uintptr
		lpVerb       *uint16
		lpFile       *uint16
		lpParameters *uint16
		lpDirectory  *uint16
		nShow        int32
		hInstApp     uintptr
		lpIDList     uintptr
		lpClass      *uint16
		hkeyClass    uintptr
		dwHotKey     uint32
		hIcon        uintptr
		hProcess     uintptr
	}
	sei := shellExecuteInfo{fMask: 0x40 /* SEE_MASK_NOCLOSEPROCESS */, lpVerb: w16("runas"), lpFile: w16(exe),
		lpParameters: w16(args), lpDirectory: w16(filepath.Dir(exe)), nShow: 1}
	sei.cbSize = uint32(unsafe.Sizeof(sei))
	r, _, _ := pShellExecuteExW.Call(uintptr(unsafe.Pointer(&sei)))
	if r == 0 {
		return false, nil
	}
	h := sei.hProcess
	if h == 0 {
		return true, nil
	}
	// wait : attend au plus ms millisecondes ; true quand la copie administrateur est terminée.
	return true, func(ms uint32) bool {
		r, _, _ := pWaitForSingleObject.Call(h, uintptr(ms))
		return r == 0 // WAIT_OBJECT_0
	}
}

func openURL(u string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(w16("open"))), uintptr(unsafe.Pointer(w16(u))), 0, 0, 1)
}

// ---------- la fenêtre ----------

type winUI struct {
	mu        sync.Mutex
	queue     []func()
	hwnd      uintptr
	step      uintptr
	prog      uintptr
	list      uintptr
	summary   uintptr
	button    uintptr
	title     uintptr
	subtitle  uintptr
	fontText  uintptr
	fontTitle uintptr
	fontBold  uintptr
	mint      uintptr
	white     uintptr
	dpi       int32
	finished  bool
	done      chan struct{}
	apps      []App
}

var theUI *winUI

func newUI() UI { theUI = &winUI{done: make(chan struct{}), dpi: 96}; return theUI }

func (u *winUI) s(v int32) int32 { return v * u.dpi / 96 }

// post exécute f dans le fil de la fenêtre (seul autorisé à toucher aux contrôles).
func (u *winUI) post(f func()) {
	u.mu.Lock()
	u.queue = append(u.queue, f)
	u.mu.Unlock()
	pPostMessageW.Call(u.hwnd, wmApp, 0, 0)
}

func (u *winUI) send(h uintptr, m uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(m), w, l)
	return r
}

func (u *winUI) child(class, text string, style uint32, exStyle uint32, x, y, w, h int32, id uintptr) uintptr {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	r, _, _ := pCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(w16(class))), uintptr(unsafe.Pointer(w16(text))),
		uintptr(wsChild|wsVisible|style), uintptr(u.s(x)), uintptr(u.s(y)), uintptr(u.s(w)), uintptr(u.s(h)), u.hwnd, id, hinst, 0)
	u.send(r, wmSetFont, u.fontText, 1)
	return r
}

// Active le style visuel moderne des contrôles (Windows 10/11) sans ressource intégrée.
func enableVisualStyles() {
	const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency>
</assembly>`
	f, err := os.CreateTemp("", "instalyo-*.manifest")
	if err != nil {
		return
	}
	f.WriteString(manifest)
	f.Close()
	defer os.Remove(f.Name())
	ac := actCtx{lpSource: w16(f.Name())}
	ac.cbSize = uint32(unsafe.Sizeof(ac))
	h, _, _ := pCreateActCtxW.Call(uintptr(unsafe.Pointer(&ac)))
	if h != 0 && h != ^uintptr(0) {
		var cookie uintptr
		pActivateActCtx.Call(h, uintptr(unsafe.Pointer(&cookie)))
	}
}

// Convertit un logo PNG (base64) ou une pastille de couleur en bitmap 32 bits pour la liste.
func (u *winUI) iconBitmap(a App, size int) uintptr {
	img := decodeIcon(a.Icon)
	px := make([]byte, size*size*4)
	if img != nil {
		b := img.Bounds()
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				// échantillonnage moyen (boîte) pour réduire proprement
				x0, x1 := b.Min.X+x*b.Dx()/size, b.Min.X+(x+1)*b.Dx()/size
				y0, y1 := b.Min.Y+y*b.Dy()/size, b.Min.Y+(y+1)*b.Dy()/size
				if x1 <= x0 {
					x1 = x0 + 1
				}
				if y1 <= y0 {
					y1 = y0 + 1
				}
				var r, g, bl, al, n uint32
				for yy := y0; yy < y1; yy++ {
					for xx := x0; xx < x1; xx++ {
						c := color.NRGBAModel.Convert(img.At(xx, yy)).(color.NRGBA)
						a := uint32(c.A)
						r += uint32(c.R) * a / 255
						g += uint32(c.G) * a / 255
						bl += uint32(c.B) * a / 255
						al += a
						n++
					}
				}
				i := (y*size + x) * 4 // BGRA prémultiplié
				px[i], px[i+1], px[i+2], px[i+3] = byte(bl/n), byte(g/n), byte(r/n), byte(al/n)
			}
		}
	} else {
		// pas de logo : carré arrondi coloré avec l'initiale, comme sur le site
		h := 0
		for _, ch := range a.Name {
			h = (h*31 + int(ch)) % 360
		}
		cr, cg, cb := hsl(float64(h), .55, .42)
		rad := size / 5
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				if inRounded(x, y, size, rad) {
					i := (y*size + x) * 4
					px[i], px[i+1], px[i+2], px[i+3] = cb, cg, cr, 255
				}
			}
		}
	}
	bih := bitmapInfoHeader{biWidth: int32(size), biHeight: -int32(size), biPlanes: 1, biBitCount: 32}
	bih.biSize = uint32(unsafe.Sizeof(bih))
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bih)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return 0
	}
	copy(unsafe.Slice((*byte)(bits), len(px)), px)
	if img == nil {
		u.drawLetters(hbm, bits, size, initials(a.Name))
	}
	return hbm
}

// Écrit les initiales en blanc avec GDI, puis rend les pixels touchés opaques
// (GDI ne gère pas la transparence et remet l'alpha à 0 là où il dessine).
func (u *winUI) drawLetters(hbm uintptr, bits unsafe.Pointer, size int, text string) {
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(dc, hbm)
	f, _, _ := pCreateFontW.Call(uintptr(-int32(size)*45/100), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(w16("Segoe UI"))))
	of, _, _ := pSelectObject.Call(dc, f)
	pSetBkMode.Call(dc, 1) // TRANSPARENT
	pSetTextColor.Call(dc, rgb(255, 255, 255))
	r := rect{0, 0, int32(size), int32(size)}
	t := w16(text)
	pDrawTextW.Call(dc, uintptr(unsafe.Pointer(t)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x1|0x4|0x20) // centré
	pGdiFlush.Call()
	pSelectObject.Call(dc, of)
	pSelectObject.Call(dc, old)
	pDeleteObject.Call(f)
	pDeleteDC.Call(dc)
	px := unsafe.Slice((*byte)(bits), size*size*4)
	rad := size / 5
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inRounded(x, y, size, rad) {
				px[(y*size+x)*4+3] = 255
			}
		}
	}
}

func decodeIcon(s string) image.Image {
	if s == "" {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width > 512 || cfg.Height > 512 {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return img
}

func (u *winUI) Start(title, subtitle string, apps []App) {
	u.apps = apps
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread() // la fenêtre et sa boucle de messages restent sur ce fil
		u.create(title, subtitle, apps)
		close(ready)
		var m msg
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			if d, _, _ := pIsDialogMessageW.Call(u.hwnd, uintptr(unsafe.Pointer(&m))); d != 0 {
				continue
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		close(u.done)
	}()
	<-ready
}

func (u *winUI) create(title, subtitle string, apps []App) {
	// netteté sur les écrans à haute résolution
	if pSetProcessDPIAware.Find() == nil {
		pSetProcessDPIAware.Call()
	}
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			u.dpi = int32(d)
		}
	} else if dc, _, _ := pGetDC.Call(0); dc != 0 {
		if d, _, _ := pGetDeviceCaps.Call(dc, 88); d >= 96 { // LOGPIXELSX
			u.dpi = int32(d)
		}
		pReleaseDC.Call(0, dc)
	}
	enableVisualStyles()
	icc := struct{ size, classes uint32 }{8, 0x1 | 0x20 | 0x4000} // listview, progress, standard
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	mkFont := func(size int32, weight int32) uintptr {
		f, _, _ := pCreateFontW.Call(uintptr(-u.s(size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(w16("Segoe UI"))))
		return f
	}
	u.fontText, u.fontTitle, u.fontBold = mkFont(15, 400), mkFont(26, 700), mkFont(15, 600)
	u.mint, _, _ = pCreateSolidBrush.Call(rgb(0xb8, 0xf5, 0xd0))
	u.white, _, _ = pCreateSolidBrush.Call(rgb(255, 255, 255))

	hinst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)
	icon, _, _ := pLoadIconW.Call(0, 32512)
	cls := w16("InstalyoProgress")
	wc := wndClassEx{lpfnWndProc: syscall.NewCallback(wndProc), hInstance: hinst, hCursor: cursor, hIcon: icon, hIconSm: icon,
		hbrBackground: u.white, lpszClassName: cls}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	const cw, ch = 560, 520
	style := uint32(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	r := rect{0, 0, u.s(cw), u.s(ch)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0, 0)
	ww, wh := r.right-r.left, r.bottom-r.top
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	u.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(w16("Instalyo"))), uintptr(style),
		uintptr((int32(sw)-ww)/2), uintptr((int32(sh)-wh)/2), uintptr(ww), uintptr(wh), 0, 0, hinst, 0)

	u.title = u.child("STATIC", "Instalyo", ssLeft, 0, 24, 18, 500, 36, 0)
	u.send(u.title, wmSetFont, u.fontTitle, 1)
	u.subtitle = u.child("STATIC", title+" · "+subtitle, ssLeft, 0, 24, 58, 512, 22, 0)
	u.step = u.child("STATIC", tr("Préparation…", "Preparing…"), ssLeft, 0, 24, 104, 512, 22, 0)
	u.send(u.step, wmSetFont, u.fontBold, 1)
	u.prog = u.child("msctls_progress32", "", 0, 0, 24, 132, 512, 14, 0)
	u.send(u.prog, pbmSetRange32, 0, uintptr(len(apps)))

	u.list = u.child("SysListView32", "", lvsReport|lvsSingleSel|lvsNoSortHeader|lvsShowSelAlways|wsTabStop, wsExClientEdge, 24, 160, 512, 270, 0)
	u.send(u.list, lvmSetExStyle, 0, lvsExFullRow|lvsExDoubleBuf)
	for i, c := range []struct {
		t string
		w int32
	}{{tr("Logiciel", "App"), 250}, {tr("État", "Status"), 236}} {
		col := lvColumn{mask: lvcfText | lvcfWidth, cx: u.s(c.w), pszText: w16(c.t)}
		u.send(u.list, lvmInsertColW, uintptr(i), uintptr(unsafe.Pointer(&col)))
	}
	u.fill(apps)

	u.summary = u.child("STATIC", tr("Vous pouvez continuer à utiliser votre PC pendant l'installation.", "You can keep using your PC during the installation."), ssLeft, 0, 24, 442, 380, 60, 0)
	u.button = u.child("BUTTON", tr("Annuler", "Cancel"), bsPush|wsTabStop, 0, 416, 446, 120, 34, idButton)

	pShowWindow.Call(u.hwnd, 1)
	pUpdateWindow.Call(u.hwnd)
	pSetForegroundWindow.Call(u.hwnd)
}

// fill remplit la liste : logo, nom et état « En attente » de chaque logiciel.
func (u *winUI) fill(apps []App) {
	u.apps = apps
	u.send(u.list, lvmDeleteAll, 0, 0)
	u.send(u.prog, pbmSetRange32, 0, uintptr(len(apps)))
	u.send(u.prog, pbmSetPos, 0, 0)
	// logos : liste d'images 32 bits (taille 28 px adaptée à l'écran)
	sz := int(u.s(28))
	himl, _, _ := pImageListCreate.Call(uintptr(sz), uintptr(sz), 0x20 /*ILC_COLOR32*/, uintptr(len(apps)+1), 4)
	for _, a := range apps {
		hbm := u.iconBitmap(a, sz)
		pImageListAdd.Call(himl, hbm, 0)
		pDeleteObject.Call(hbm)
	}
	u.send(u.list, lvmSetImageList, 1 /*LVSIL_SMALL*/, himl)
	for i, a := range apps {
		it := lvItem{mask: lvifText | lvifImage, iItem: int32(i), pszText: w16(a.Name), iImage: int32(i)}
		u.send(u.list, lvmInsertItemW, 0, uintptr(unsafe.Pointer(&it)))
		u.setStatus(i, tr("En attente", "Waiting"))
	}
}

// SetApps remplace la liste (mode « tout mettre à jour » : connue seulement après la recherche).
func (u *winUI) SetApps(apps []App) {
	done := make(chan struct{})
	u.post(func() { u.fill(apps); close(done) })
	<-done
}

func (u *winUI) setStatus(i int, text string) {
	it := lvItem{iSubItem: 1, pszText: w16(text)}
	u.send(u.list, lvmSetItemTextW, uintptr(i), uintptr(unsafe.Pointer(&it)))
}

var statusMark = map[Status]string{Waiting: "", Running: "▶  ", Done: "✓  ", Failed: "✗  "}

func (u *winUI) Step(text string) {
	u.post(func() { pSetWindowTextW.Call(u.step, uintptr(unsafe.Pointer(w16(text)))) })
}

func (u *winUI) Item(i int, st Status, text string) {
	u.post(func() {
		u.setStatus(i, statusMark[st]+text)
		if st == Running {
			u.send(u.list, lvmEnsureVisible, uintptr(i), 0)
		}
	})
}

func (u *winUI) Progress(done, total int) {
	u.post(func() { u.send(u.prog, pbmSetPos, uintptr(done), 0) })
}

func (u *winUI) Finish(summary string, ok bool) {
	u.post(func() {
		u.finished = true
		step := tr("Installation terminée", "Installation complete")
		if !ok {
			step = tr("Installation terminée, avec des points à vérifier", "Installation complete, with items to check")
		}
		if upgradeMode {
			step = tr("Mise à jour terminée", "Update complete")
			if !ok {
				step = tr("Mise à jour terminée, avec des points à vérifier", "Update complete, with items to check")
			}
		}
		pSetWindowTextW.Call(u.step, uintptr(unsafe.Pointer(w16(step))))
		pSetWindowTextW.Call(u.summary, uintptr(unsafe.Pointer(w16(summary))))
		pSetWindowTextW.Call(u.button, uintptr(unsafe.Pointer(w16(tr("Fermer", "Close")))))
		pEnableWindow.Call(u.button, 1)
		pFlashWindow.Call(u.hwnd, 1)
		pMessageBeep.Call(0x40)
	})
}

func (u *winUI) Cancelled() bool { return cancelFlag.Load() }
func (u *winUI) Wait()           { <-u.done }

// Fermer ou Annuler : pendant l'installation, on demande confirmation puis on s'arrête
// après le logiciel en cours (couper un installateur au milieu pourrait abîmer le logiciel).
func (u *winUI) onCloseRequest() {
	if u.finished {
		pDestroyWindow.Call(u.hwnd)
		return
	}
	if cancelFlag.Load() {
		return
	}
	r, _, _ := pMessageBoxW.Call(u.hwnd, uintptr(unsafe.Pointer(w16(tr("Arrêter maintenant ? Le logiciel en cours d'installation sera interrompu.", "Stop now? The app being installed will be interrupted.")))),
		uintptr(unsafe.Pointer(w16("Instalyo"))), mbYesNo|mbIconQ)
	if r == idYes {
		cancelFlag.Store(true)
		pSetWindowTextW.Call(u.button, uintptr(unsafe.Pointer(w16(tr("Arrêt…", "Stopping…")))))
		pEnableWindow.Call(u.button, 0)
		pSetWindowTextW.Call(u.step, uintptr(unsafe.Pointer(w16(tr("Arrêt en cours…", "Stopping…")))))
		go stopCurrent() // interrompt tout de suite winget ou Chocolatey (et l'installateur qu'ils ont lancé)
	}
}

func wndProc(hwnd, m, wp, lp uintptr) uintptr {
	u := theUI
	switch uint32(m) {
	case wmApp:
		u.mu.Lock()
		q := u.queue
		u.queue = nil
		u.mu.Unlock()
		for _, f := range q {
			f()
		}
		return 0
	case wmCommand:
		if wp&0xffff == idButton {
			u.onCloseRequest()
		}
		return 0
	case wmClose:
		u.onCloseRequest()
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		band := rect{0, 0, u.s(560), u.s(88)}
		pFillRect.Call(hdc, uintptr(unsafe.Pointer(&band)), u.mint)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmCtlColorStatic:
		hdc := wp
		if lp == u.title || lp == u.subtitle {
			pSetBkColor.Call(hdc, rgb(0xb8, 0xf5, 0xd0))
			pSetTextColor.Call(hdc, rgb(11, 11, 11))
			return u.mint
		}
		pSetBkColor.Call(hdc, rgb(255, 255, 255))
		pSetTextColor.Call(hdc, rgb(30, 30, 30))
		return u.white
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
	return r
}
