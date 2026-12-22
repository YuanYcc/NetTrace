//go:build !windows

package wsl

import (
	"context"
	"os/exec"
)

func Distributions() []string                       { return []string{} }
func command(_ context.Context, _ string) *exec.Cmd { return nil }
