package tui

import (
	"fmt"
	"io"
)

func Version(w io.Writer, version string) {
	if isTTY(w) {
		writeTo(w, fg(solid(sage[1]), "F")+" "+fg(solid(sage[5]), version)+"\n")
		return
	}
	fmt.Fprintf(w, "F %s\n", version)
}
