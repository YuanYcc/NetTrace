//go:build !linux && !windows

package observe

import "context"

func collect(context.Context, query) snapshot {
	return snapshot{partial: true}
}
