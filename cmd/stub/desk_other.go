//go:build !windows

package main

// Hors de Windows (tests) : pas de bureau à arranger.

func getShellDirs() (shellDirs, bool)         { return shellDirs{}, false }
func notifyShell(path string, created bool)   {}
func applyPositions(planPath string) string   { return "" }
func createShortcut(target, lnk string) error { return nil }
