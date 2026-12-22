package wsl

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// The registry query enumerates WSL 2 distributions without starting them.
func Distributions() []string {
	list := []string{}
	if len(companion) == 0 {
		return list
	}
	base, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Lxss`, registry.READ)
	if err != nil {
		return list
	}
	defer base.Close()
	names, _ := base.ReadSubKeyNames(-1)
	def, _, _ := base.GetStringValue("DefaultDistribution")
	for _, id := range names {
		k, err := registry.OpenKey(base, id, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		name, _, _ := k.GetStringValue("DistributionName")
		version, _, _ := k.GetIntegerValue("Version")
		k.Close()
		if version != 2 || name == "" || strings.HasPrefix(name, "-") || strings.HasPrefix(strings.ToLower(name), "docker-desktop") {
			continue
		}
		if id == def {
			list = slices.Insert(list, 0, name)
		} else {
			list = append(list, name)
		}
	}
	return list
}

func command(ctx context.Context, distro string) *exec.Cmd {
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return nil
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "wsl.exe"), "--distribution", distro, "--cd", "~", "--exec", "/bin/sh", "-c", bootstrap)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
