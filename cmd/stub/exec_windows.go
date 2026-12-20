//go:build windows

package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

// Lance winget, choco ou PowerShell sans ouvrir de fenêtre noire.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// killTree arrête un processus et tous ceux qu'il a lancés (installateur, msiexec…).
func killTree(pid int) {
	k32 := syscall.NewLazyDLL("kernel32.dll")
	snap, _, _ := k32.NewProc("CreateToolhelp32Snapshot").Call(0x2 /* TH32CS_SNAPPROCESS */, 0)
	if snap == 0 || snap == ^uintptr(0) {
		return
	}
	type entry struct {
		size, usage, pid  uint32
		heapID            uintptr
		moduleID, threads uint32
		parent            uint32
		priority          int32
		flags             uint32
		exe               [260]uint16
	}
	children := map[uint32][]uint32{}
	e := entry{}
	e.size = uint32(unsafe.Sizeof(e))
	first, next := k32.NewProc("Process32FirstW"), k32.NewProc("Process32NextW")
	for r, _, _ := first.Call(snap, uintptr(unsafe.Pointer(&e))); r != 0; r, _, _ = next.Call(snap, uintptr(unsafe.Pointer(&e))) {
		children[e.parent] = append(children[e.parent], e.pid)
	}
	k32.NewProc("CloseHandle").Call(snap)
	open, term, closeH := k32.NewProc("OpenProcess"), k32.NewProc("TerminateProcess"), k32.NewProc("CloseHandle")
	var kill func(p uint32, depth int)
	kill = func(p uint32, depth int) {
		if depth > 8 {
			return
		}
		for _, c := range children[p] {
			if c != p {
				kill(c, depth+1)
			}
		}
		if h, _, _ := open.Call(0x1 /* PROCESS_TERMINATE */, 0, uintptr(p)); h != 0 {
			term.Call(h, 1)
			closeH.Call(h)
		}
	}
	kill(uint32(pid), 0)
}
