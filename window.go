package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

type windowOpener struct {
	url string
	mu  sync.Mutex
	cmd *exec.Cmd
}

func newWindowOpener(url string) *windowOpener {
	return &windowOpener{url: url}
}

func findBrowser() string {
	candidates := []string{
		"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
		"brave-browser", "microsoft-edge", "vivaldi-stable",
	}
	for _, name := range candidates {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func (w *windowOpener) Open() {
	w.mu.Lock()
	defer w.mu.Unlock()

	browser := findBrowser()
	if browser == "" {
		if err := exec.Command("xdg-open", w.url).Start(); err != nil {
			log.Printf("could not open browser: %v", err)
		}
		return
	}

	dir, err := dataDir()
	if err != nil {
		log.Printf("datadir: %v", err)
		return
	}
	profile := filepath.Join(dir, "chrome-profile")
	if err := os.MkdirAll(profile, 0o700); err != nil {
		log.Printf("perfil: %v", err)
	}
	cmd := exec.Command(browser,
		"--app="+w.url,
		"--user-data-dir="+profile,
		"--class=gtasks",
		"--window-size=940,720",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-features=Translate",
	)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		log.Printf("could not open window: %v", err)
		return
	}
	w.cmd = cmd
	go func(c *exec.Cmd) {
		if err := c.Wait(); err != nil {
			log.Printf("window closed: %v", err)
		}
	}(cmd)
}

func (w *windowOpener) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cmd != nil && w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
		w.cmd = nil
	}
}
