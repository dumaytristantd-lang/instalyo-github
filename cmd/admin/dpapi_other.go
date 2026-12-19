//go:build !windows

package main

// Hors Windows (tests) : pas de DPAPI, le fichier de réglages est limité à l'utilisateur (0600).
func protect(data []byte) ([]byte, error)   { return data, nil }
func unprotect(data []byte) ([]byte, error) { return data, nil }

func shellOpen(u string) bool { return false }
