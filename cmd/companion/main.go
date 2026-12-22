// The companion is built for Linux, bundled inside the Windows executables and
// started by Windows only for a distribution explicitly selected by the user.
package main

import (
	"context"
	"os"
	"time"

	"nettrace/internal/wsl"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 165*time.Second)
	defer cancel()
	if wsl.Serve(ctx, os.Stdin, os.Stdout) != nil {
		os.Exit(1)
	}
}
