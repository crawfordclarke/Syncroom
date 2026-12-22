package main

import "testing"

func TestStartupMessage(t *testing.T) {
	got := startupMessage("Cueweave")
	want := "Cueweave scaffold ready"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

}

func Example() {
	main()
	// Output: Syncroom scaffold ready
}
