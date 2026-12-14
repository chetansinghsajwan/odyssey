// Package config reads the server's settings from the environment, so the same binary runs
// locally and on Cloud Run.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds the settings the server needs to start.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port int

	// DatabaseURL is the connection string of the Postgres database, for example
	// postgres://user:password@host:5432/odyssey?sslmode=require.
	DatabaseURL string

	// ReceiptsDir is the directory on local disk where receipt files are kept.
	ReceiptsDir string
}

// defaultReceiptsDir is where receipts go when RECEIPTS_DIR is not set. It is under .dev, which
// git ignores, so a local run never commits a receipt.
const defaultReceiptsDir = ".dev/receipts"

// Load reads the settings from the environment. It fails when a setting is missing or invalid,
// because the server must not start on a guessed value.
func Load() (Config, error) {
	rawPort := os.Getenv("PORT")
	if rawPort == "" {
		return Config{}, fmt.Errorf("PORT is not set: set it to the port the server should listen on")
	}

	port, err := strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT is %q: it must be a number from 1 to 65535", rawPort)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is not set: set it to the Postgres connection string")
	}

	receiptsDir := os.Getenv("RECEIPTS_DIR")
	if receiptsDir == "" {
		receiptsDir = defaultReceiptsDir
	}

	return Config{Port: port, DatabaseURL: databaseURL, ReceiptsDir: receiptsDir}, nil
}
