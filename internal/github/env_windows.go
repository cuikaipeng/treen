//go:build windows

package github

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func readRegistryEnv(root registry.Key, subkey, name string) string {
	k, err := registry.OpenKey(root, subkey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	val, valType, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	if valType == registry.EXPAND_SZ || strings.Contains(val, "%") {
		if expanded, err := registry.ExpandString(val); err == nil {
			val = expanded
		}
	}
	return strings.TrimSpace(val)
}

func liveWindowsRegistryPATHDirs() []string {
	var dirs []string
	seen := make(map[string]struct{})
	addList := func(raw string) {
		for _, p := range filepath.SplitList(raw) {
			p = strings.TrimSpace(strings.Trim(p, `"`))
			if p == "" {
				continue
			}
			key := strings.ToLower(filepath.Clean(p))
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			dirs = append(dirs, p)
		}
	}
	addList(readRegistryEnv(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, "Path"))
	addList(readRegistryEnv(registry.CURRENT_USER, `Environment`, "Path"))
	return dirs
}

func platformGHSearchDirs() []string {
	dirs := liveWindowsRegistryPATHDirs()
	home, _ := os.UserHomeDir()
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		dirs = append(dirs, filepath.Join(pf, "GitHub CLI"))
	}
	if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
		dirs = append(dirs, filepath.Join(pf86, "GitHub CLI"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		dirs = append(dirs,
			filepath.Join(local, "Programs", "GitHub CLI"),
			filepath.Join(local, "Microsoft", "WinGet", "Links"),
		)
	}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, "scoop", "shims"))
	}
	if pd := os.Getenv("ProgramData"); pd != "" {
		dirs = append(dirs, filepath.Join(pd, "chocolatey", "bin"))
	}
	return dirs
}

func platformLiveEnv(key string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	if v := readRegistryEnv(registry.CURRENT_USER, `Environment`, key); v != "" {
		return v
	}
	return readRegistryEnv(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, key)
}

func platformSystemProxy(target *url.URL) string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	enabled, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return ""
	}
	server, _, err := k.GetStringValue("ProxyServer")
	if err != nil || strings.TrimSpace(server) == "" {
		return ""
	}
	if override, _, err := k.GetStringValue("ProxyOverride"); err == nil {
		if matchesProxyBypass(target.Hostname(), override) {
			return ""
		}
	}
	return parseWindowsProxyServer(server, target.Scheme)
}
