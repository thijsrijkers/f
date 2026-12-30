package tui

import (
	"fmt"
	"io"
)

func Version(w io.Writer, version string) {
	if isTTY(w) {
		writeTo(w, fg(solid(stemColor), "F")+" "+fg(highlightColor, version)+"\n")
		return
	}
	fmt.Fprintf(w, "F %s\n", version)
}
