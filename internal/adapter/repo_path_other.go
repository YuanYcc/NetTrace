//go:build !windows

package adapter

func localRepoDrive(_ string) bool { return true }
