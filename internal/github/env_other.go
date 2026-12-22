//go:build !windows

package github

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func platformGHSearchDirs() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		dirs := []string{
			"/opt/homebrew/bin",
			"/usr/local/bin",
			"/opt/local/bin",
			"/nix/var/nix/profiles/default/bin",
		}
		if home != "" {
			dirs = append(dirs,
				filepath.Join(home, ".local", "bin"),
				filepath.Join(home, ".nix-profile", "bin"),
			)
		}
		return dirs
	default:
		dirs := []string{
			"/usr/local/bin",
			"/usr/bin",
			"/snap/bin",
			"/home/linuxbrew/.linuxbrew/bin",
		}
		if home != "" {
			dirs = append(dirs, filepath.Join(home, ".local", "bin"))
		}
		return dirs
	}
}

func platformLiveEnv(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func platformSystemProxy(*url.URL) string {
	return ""
}
