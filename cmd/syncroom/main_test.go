package main

import (
	"fmt"
	"testing"
)

func TestStartupMessage(t *testing.T) {
	got := startupMessage("Cueweave")
	want := "Cueweave scaffold ready"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func Example() {
	fmt.Println(startupMessage("Syncroom"))
	// Output: Syncroom scaffold ready
}
