//go:build windows

package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const createNoWindow = 0x08000000

func hideCmdWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}

func platformExtraPATHDirs() []string {
	var dirs []string
	readRegPath := func(root registry.Key, subkey string) {
		k, err := registry.OpenKey(root, subkey, registry.QUERY_VALUE)
		if err != nil {
			return
		}
		defer k.Close()
		val, valType, err := k.GetStringValue("Path")
		if err != nil || strings.TrimSpace(val) == "" {
			return
		}
		if valType == registry.EXPAND_SZ || strings.Contains(val, "%") {
			if expanded, err := registry.ExpandString(val); err == nil {
				val = expanded
			}
		}
		for _, p := range filepath.SplitList(val) {
			p = strings.TrimSpace(strings.Trim(p, `"`))
			if p != "" {
				dirs = append(dirs, p)
			}
		}
	}
	readRegPath(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)
	readRegPath(registry.CURRENT_USER, `Environment`)
	return dirs
}
