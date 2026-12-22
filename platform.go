package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/treen/locales"
)

func primaryMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Super
	}
	return ui.Ctrl
}

func isMac() bool     { return runtime.GOOS == "darwin" }
func isWindows() bool { return runtime.GOOS == "windows" }

// ensureDesktopPATH appends common package-manager and user bin directories to PATH
// when Treen is launched as a GUI app (e.g., macOS Finder/Dock where PATH defaults to
// /usr/bin:/bin:/usr/sbin:/sbin, omitting /opt/homebrew/bin where gh, git-lfs, etc. live).
func ensureDesktopPATH() {
	home, _ := os.UserHomeDir()
	var extras []string
	switch runtime.GOOS {
	case "darwin":
		extras = []string{
			"/opt/homebrew/bin",
			"/opt/homebrew/sbin",
			"/usr/local/bin",
			"/usr/local/sbin",
			"/opt/local/bin",
			"/nix/var/nix/profiles/default/bin",
		}
		if home != "" {
			extras = append(extras,
				filepath.Join(home, ".local", "bin"),
				filepath.Join(home, "go", "bin"),
				filepath.Join(home, ".cargo", "bin"),
				filepath.Join(home, ".nix-profile", "bin"),
			)
		}
	case "linux":
		extras = []string{
			"/usr/local/bin",
			"/snap/bin",
			"/home/linuxbrew/.linuxbrew/bin",
		}
		if home != "" {
			extras = append(extras,
				filepath.Join(home, ".local", "bin"),
				filepath.Join(home, "go", "bin"),
				filepath.Join(home, ".cargo", "bin"),
			)
		}
	case "windows":
		extras = append(extras, platformExtraPATHDirs()...)
		if pf := os.Getenv("ProgramFiles"); pf != "" {
			extras = append(extras,
				filepath.Join(pf, "Git", "cmd"),
				filepath.Join(pf, "GitHub CLI"),
			)
		}
		if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
			extras = append(extras, filepath.Join(pf86, "GitHub CLI"))
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			extras = append(extras,
				filepath.Join(local, "Programs", "GitHub CLI"),
				filepath.Join(local, "Microsoft", "WinGet", "Links"),
				filepath.Join(local, "Programs", "Microsoft VS Code", "bin"),
			)
		}
		if home != "" {
			extras = append(extras, filepath.Join(home, "scoop", "shims"))
		}
		if pd := os.Getenv("ProgramData"); pd != "" {
			extras = append(extras, filepath.Join(pd, "chocolatey", "bin"))
		}
	}

	cur := os.Getenv("PATH")
	parts := filepath.SplitList(cur)
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		key := filepath.Clean(p)
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		seen[key] = struct{}{}
	}

	changed := false
	for _, dir := range extras {
		if dir == "" {
			continue
		}
		key := filepath.Clean(dir)
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if _, ok := seen[key]; ok {
			continue
		}
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			parts = append(parts, dir)
			seen[key] = struct{}{}
			changed = true
		}
	}
	if changed {
		_ = os.Setenv("PATH", strings.Join(parts, string(os.PathListSeparator)))
	}
}

func openInEditor(target, configured string) error {
	configured = strings.TrimSpace(configured)
	if configured != "" {
		if runtime.GOOS == "darwin" && (strings.HasSuffix(configured, ".app") || strings.Contains(configured, " ")) {
			cmd := exec.Command("open", "-a", configured, target)
			return cmd.Start()
		}
		if _, err := exec.LookPath(configured); err == nil {
			cmd := exec.Command(configured, target)
			hideCmdWindow(cmd)
			return cmd.Start()
		}
		if runtime.GOOS == "darwin" {
			cmd := exec.Command("open", "-a", configured, target)
			return cmd.Start()
		}
		return fmt.Errorf("editor %q not found", configured)
	}

	// Auto-detect common editors in PATH.
	for _, bin := range []string{"cursor", "code", "zed", "windsurf", "codium", "subl"} {
		if _, err := exec.LookPath(bin); err == nil {
			cmd := exec.Command(bin, target)
			hideCmdWindow(cmd)
			return cmd.Start()
		}
	}
	if runtime.GOOS == "darwin" {
		for _, appName := range []string{"Cursor", "Visual Studio Code", "Zed", "Sublime Text", "TextEdit"} {
			if exec.Command("open", "-Ra", appName).Run() == nil {
				return exec.Command("open", "-a", appName, target).Start()
			}
		}
	}
	return mygo.Shell.OpenPath(target)
}

func openInTerminal(dir, configured string) error {
	configured = strings.TrimSpace(configured)
	switch runtime.GOOS {
	case "darwin":
		if configured != "" {
			return exec.Command("open", "-a", configured, dir).Start()
		}
		for _, appName := range []string{"Ghostty", "iTerm", "Warp", "WezTerm", "Alacritty", "Terminal"} {
			if exec.Command("open", "-Ra", appName).Run() == nil {
				return exec.Command("open", "-a", appName, dir).Start()
			}
		}
		return exec.Command("open", "-a", "Terminal", dir).Start()
	case "windows":
		if configured != "" {
			cmd := exec.Command(configured, dir)
			return cmd.Start()
		}
		if _, err := exec.LookPath("wt.exe"); err == nil {
			return exec.Command("wt.exe", "-d", dir).Start()
		}
		cmd := exec.Command("cmd.exe", "/c", "start", "powershell.exe", "-NoExit", "-Command", "Set-Location -LiteralPath '"+strings.ReplaceAll(dir, "'", "''")+"'")
		hideCmdWindow(cmd)
		return cmd.Start()
	default:
		if configured != "" {
			cmd := exec.Command(configured)
			cmd.Dir = dir
			return cmd.Start()
		}
		candidates := [][]string{
			{"ghostty", "--working-directory=" + dir},
			{"kitty", "--directory", dir},
			{"alacritty", "--working-directory", dir},
			{"wezterm", "start", "--cwd", dir},
			{"gnome-terminal", "--working-directory=" + dir},
			{"konsole", "--workdir", dir},
			{"x-terminal-emulator"},
			{"xterm"},
		}
		for _, args := range candidates {
			if _, err := exec.LookPath(args[0]); err == nil {
				cmd := exec.Command(args[0], args[1:]...)
				cmd.Dir = dir
				return cmd.Start()
			}
		}
		return fmt.Errorf("no terminal emulator found")
	}
}

func formatRelativeTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return locales.JustNow()
	case d < time.Hour:
		return locales.MinutesAgo(strconv.Itoa(int(d.Minutes())))
	case d < 24*time.Hour:
		return locales.HoursAgo(strconv.Itoa(int(d.Hours())))
	case d < 30*24*time.Hour:
		return locales.DaysAgo(strconv.Itoa(int(d.Hours() / 24)))
	default:
		return t.Format("2006-01-02")
	}
}

func formatBytes(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
}
