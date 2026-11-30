package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

type Config struct {
	HTTPAddr string
}

func Load() (Config, error) {
	addr, exists := os.LookupEnv("HTTP_ADDR")
	if !exists {
		addr = ":8080"
	}

	_, port, err := net.SplitHostPort(addr)

	if err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_ADDR: %w", err)
	}

	portNumber, err := strconv.Atoi(port)

	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("HTTP_ADDR port must be between 1 and 65535; got %q", port)
	}

	return Config{HTTPAddr: addr}, nil
}
