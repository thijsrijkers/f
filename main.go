package main

import (
	"time"

	"f/tui"
)

func main() {
	tui.Splash()

	spinning := tui.Start("Starting F spinner")
	time.Sleep(4 * time.Second)
	spinning.Done("Stopped F spinner")

	failing := tui.Start("Trying something that fails")
	time.Sleep(2 * time.Second)
	failing.Fail("It failed (on purpose)")
}
