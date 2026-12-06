//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "deck4win is a Windows application; build it with GOOS=windows (or use deck4win-cli)")
	os.Exit(1)
}
