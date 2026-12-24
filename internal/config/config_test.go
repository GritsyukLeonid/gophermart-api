package config

import "testing"

func TestConfig(t *testing.T) {
	t.Setenv("RUN_ADDRESS", ":123")
	t.Setenv("DATABASE_URI", "")
	t.Setenv("ACCRUAL_SYSTEM_ADDRESS", "")
	a, d, r := Load([]string{"-a", ":321", "-d", "db", "-r", "http://test/"})
	if a != ":123" || d != "db" || r != "http://test" {
		t.Fatal(a, d, r)
	}
}
