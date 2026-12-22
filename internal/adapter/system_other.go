//go:build !windows

package adapter

import (
	"nettrace/internal/probe"
	"os/exec"
)

func hide(_ *exec.Cmd)                   {}
func system(_ probe.Target, _ *Snapshot) {}
