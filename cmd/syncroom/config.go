package main

import (
	"fmt"
	"os"
	"strconv"
)

// validate the configured port and bind only to loopback
func serverAddr() (string, error) {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	portNumber, err := strconv.Atoi(port)

	if err != nil {
		return "", fmt.Errorf("invalid port: %q", port)
	}

	if portNumber < 1 || portNumber > 65535 {
		return "", fmt.Errorf("invalid port: %q", port)
	}

	return "127.0.0.1:" + port, nil
}
