package main

import "testing"

// check the default address when no port is set
func TestServerAddrDefault(t *testing.T) {
	t.Setenv("PORT", "")

	got, err := serverAddr()
	if err != nil {
		t.Fatal(err)
	}

	if got != "127.0.0.1:8080" {
		t.Errorf("default address = %q, want 127.0.0.1:8080", got)
	}
}

// check that a valid custom port is used
func TestServerAddrCustomPort(t *testing.T) {
	t.Setenv("PORT", "9090")

	got, err := serverAddr()
	if err != nil {
		t.Fatal(err)
	}

	if got != "127.0.0.1:9090" {
		t.Errorf("custom address = %q, want 127.0.0.1:9090", got)
	}
}

// reject malformed and out-of-range ports
func TestServerAddrInvalidPort(t *testing.T) {
	for _, port := range []string{"banana", "-1", "0", "65536"} {
		t.Setenv("PORT", port)
		got, err := serverAddr()
		if err == nil || got != "" {
			t.Errorf("PORT=%q returned %q, %v; want empty address and error", port, got, err)
		}
	}
}

// accept both ends of the valid port range
func TestServerAddrPortLimits(t *testing.T) {
	for _, port := range []string{"1", "65535"} {
		t.Setenv("PORT", port)
		got, err := serverAddr()
		if err != nil || got != "127.0.0.1:"+port {
			t.Errorf("PORT=%q returned %q, %v", port, got, err)
		}
	}
}
