//go:build windows && wslbundle

package wsl

import _ "embed"

//go:embed companion.bin
var companion []byte
