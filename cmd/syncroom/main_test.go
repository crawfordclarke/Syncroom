package main

import (
	"fmt"
	"testing"
)

// check the greeting for a given name
func TestStartupMessage(t *testing.T) {
	got := startupMessage("Cueweave")
	want := "Cueweave scaffold ready"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// show the greeting without starting a server
func Example() {
	fmt.Println(startupMessage("Syncroom"))
	// Output: Syncroom scaffold ready
}
