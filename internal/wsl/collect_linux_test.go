package wsl

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"time"

	"nettrace/internal/model"
)

func TestCollectionErrorsAreActionableAndRedacted(t *testing.T) {
	j := model.Job{Request: model.Request{Distro: "private distro name", Timeout: 1}}
	program := []byte("fake program")
	list := func() []string { return []string{j.Distro} }
	missing := func(context.Context, string) *exec.Cmd { return nil }
	sh := func(script string) func(context.Context, string) *exec.Cmd {
		return func(ctx context.Context, _ string) *exec.Cmd {
			return exec.CommandContext(ctx, "/bin/sh", "-c", script)
		}
	}
	cs := []struct {
		name    string
		program []byte
		list    func() []string
		launch  func(context.Context, string) *exec.Cmd
		want    string
		timeout time.Duration
	}{
		{"missing bundle", nil, list, missing, "wsl_bundle_missing", 2 * time.Second},
		{"distro missing", program, func() []string { return nil }, missing, "wsl_distro_unavailable", 2 * time.Second},
		{"cannot create command", program, list, missing, "wsl_launch_failed", 2 * time.Second},
		{"cannot start", program, list, func(ctx context.Context, _ string) *exec.Cmd {
			return exec.CommandContext(ctx, "/nonexistent-nettrace-test-command")
		}, "wsl_launch_failed", 2 * time.Second},
		{"bootstrap exit", program, list, sh("cat >/dev/null; printf private-details; exit 1"), "wsl_launch_failed", 2 * time.Second},
		{"bad json", program, list, sh("cat >/dev/null; printf private-details"), "wsl_response_invalid", 2 * time.Second},
		{"deadline", program, list, sh("exec sleep 10"), "wsl_timeout", 100 * time.Millisecond},
	}
	for _, tc := range cs {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), tc.timeout)
			defer cancel()
			e := collect(ctx, j, nil, tc.program, tc.list, tc.launch)
			if e.Kind != "wsl" || e.Error != tc.want || len(e.Routes) != 0 {
				t.Fatalf("wrong error: %+v", e)
			}
			raw, _ := json.Marshal(e)
			if strings.Contains(string(raw), "private") {
				t.Fatal("raw error escaped")
			}
		})
	}
}
