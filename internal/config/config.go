// Package config reads command-line options and environment overrides.
package config

import (
	"flag"
	"os"
	"strings"
)

// Load returns the listen address, PostgreSQL DSN and accrual URL in that order.
func Load(args []string) (string, string, string) {
	f := flag.NewFlagSet("gophermart", flag.ExitOnError)
	addr := f.String("a", ":8080", "listen address")
	dsn := f.String("d", "", "PostgreSQL URI")
	url := f.String("r", "http://localhost:8081", "accrual URL")
	f.Parse(args)
	for k, p := range map[string]*string{"RUN_ADDRESS": addr, "DATABASE_URI": dsn, "ACCRUAL_SYSTEM_ADDRESS": url} {
		if s := os.Getenv(k); s != "" {
			*p = s
		}
	}
	return *addr, *dsn, strings.TrimRight(*url, "/")
}
