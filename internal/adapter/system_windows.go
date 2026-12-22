package adapter

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows/registry"
	"nettrace/internal/probe"
)

func hide(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

func system(t probe.Target, s *Snapshot) {
	k, e := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if e != nil {
		s.note("system_unreadable")
		return
	}
	defer k.Close()
	enabled, _, _ := k.GetIntegerValue("ProxyEnable")
	pac, _, _ := k.GetStringValue("AutoConfigURL")
	raw, _, _ := k.GetStringValue("ProxyServer")
	overrides, _, _ := k.GetStringValue("ProxyOverride")
	if enabled != 1 {
		raw = ""
	}
	systemSettings(t, s, raw, overrides, pac != "")
}
