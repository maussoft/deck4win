//go:build windows

package ui

import _ "embed"

// With --demo deck4win opens a deck that is made up, to make a screenshot
// without one of the user. The settings of the user are not read, and
// nothing is saved. The deck has no file, so Save asks for a name.

//go:embed demo.md
var demoDeck string
