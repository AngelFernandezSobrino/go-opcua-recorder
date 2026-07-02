package config

import "testing"

func TestParseAndValidate(t *testing.T) {
	cfg, err := Parse([]string{
		"--opcua-endpoint", "opc.tcp://localhost:4840",
		"--csv", "nodes.csv",
		"--influx-url", "http://localhost:8086",
		"--influx-token", "token",
		"--influx-org", "org",
		"--influx-bucket", "bucket",
	})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.Endpoint != "opc.tcp://localhost:4840" {
		t.Fatalf("unexpected endpoint: %s", cfg.Endpoint)
	}
	if cfg.Timeout <= 0 {
		t.Fatalf("expected positive timeout")
	}
}

func TestValidateMissingFields(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}