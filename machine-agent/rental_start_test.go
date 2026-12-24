package main

import (
	"os/exec"
	"runtime"
	"testing"
)

// The entry of the rental image, run with stand-ins for what it starts: rental-start-test.sh says what is held.
func TestRentalStartScript(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the script is the entry of a Linux image; elsewhere: bash rental-start-test.sh")
	}
	if out, err := exec.Command("bash", "rental-start-test.sh").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
