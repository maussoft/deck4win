// Command deck4win makes slide decks of Markdown files, with the look and
// the layouts of the slides in themes.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/maussoft/deck4win/internal/ui"
	"github.com/rodrigocfd/windigo/co"
	wui "github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	runtime.LockOSThread() // the Win32 GUI is single-threaded

	defer func() {
		if r := recover(); r != nil {
			wui.MsgError(nil, "deck4win", "deck4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()

	// COM is needed for the file dialogs and the RichEdit control.
	win.CoInitializeEx(co.COINIT_APARTMENTTHREADED | co.COINIT_DISABLE_OLE1DDE)
	defer win.CoUninitialize()

	os.Exit(ui.Run(version, ui.Options{Path: strings.Join(os.Args[1:], " ")}))
}
