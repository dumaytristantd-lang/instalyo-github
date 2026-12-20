//go:build !windows

package main

// Version console, uniquement pour tester la logique hors de Windows.

import (
	"fmt"
	"os"
	"os/exec"
)

func hideWindow(cmd *exec.Cmd)                               {}
func fatal(title, text string)                               { fmt.Println(title + " : " + text) }
func isAdmin() bool                                          { return false }
func relaunchElevated(args string) (bool, func(uint32) bool) { return false, nil }
func openURL(u string)                                       { fmt.Println("  (ouverture de", u+")") }

type consoleUI struct {
	apps []App
	done chan struct{}
}

func newUI() UI { return &consoleUI{done: make(chan struct{})} }

func (c *consoleUI) Start(t, s string, apps []App) { c.apps = apps; fmt.Println(t, "·", s) }
func (c *consoleUI) Step(t string)                 { fmt.Println("»", t) }
func (c *consoleUI) SetApps(apps []App)            { c.apps = apps }
func (c *consoleUI) Item(i int, st Status, t string) {
	fmt.Printf("  [%d] %s : %s\n", i+1, c.apps[i].Name, t)
}
func (c *consoleUI) Progress(d, t int)        { fmt.Printf("  progression %d/%d\n", d, t) }
func (c *consoleUI) Finish(s string, ok bool) { fmt.Println("==", s); close(c.done) }
func (c *consoleUI) Cancelled() bool          { return cancelFlag.Load() }
func (c *consoleUI) Wait()                    { <-c.done }

func killTree(pid int) {
	if p, err := os.FindProcess(pid); err == nil {
		p.Kill()
	}
}
