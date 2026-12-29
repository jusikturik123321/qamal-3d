//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func findBrowserExe() string {
	pf := os.Getenv("ProgramFiles")
	pfx86 := os.Getenv("ProgramFiles(x86)")
	localApp := os.Getenv("LOCALAPPDATA")

	candidates := []string{
		filepath.Join(pfx86, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(localApp, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pfx86, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(localApp, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pf, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
		filepath.Join(localApp, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
	}

	for _, c := range candidates {
		if c == "" {
			continue
		}
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	for _, name := range []string{"msedge.exe", "chrome.exe", "brave.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func launchWindow(url string, done chan struct{}) bool {
	browser := findBrowserExe()
	if browser != "" {
		localApp := os.Getenv("LOCALAPPDATA")
		if localApp == "" {
			localApp = os.TempDir()
		}
		profileDir := filepath.Join(localApp, "Qamal3D", "profile")
		_ = os.MkdirAll(profileDir, 0o755)

		args := []string{
			"--app=" + url,
			"--user-data-dir=" + profileDir,
			"--window-size=1280,720",
			"--autoplay-policy=no-user-gesture-required",
			"--ignore-gpu-blocklist",
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-features=Translate",
		}
		cmd := exec.Command(browser, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err == nil {
			if done != nil {
				go func() {
					_ = cmd.Wait()
					close(done)
				}()
			}
			return true
		}
	}

	// Fallback to system default browser if Edge/Chrome/Brave are not installed.
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
	return false
}
