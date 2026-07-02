package csvnodes

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nodes.csv")
	content := "node_id,measurement,field,site,line\nns=2;s=Machine1.Temperature,machine_metrics,temperature,plant-a,line-1\nns=2;s=Machine1.Pressure,machine_metrics,pressure,plant-a,line-1\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	nodes, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
	if nodes[0].Tags["site"] != "plant-a" {
		t.Fatalf("unexpected tag value: %#v", nodes[0].Tags)
	}
}

func TestLoadMissingColumn(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nodes.csv")
	content := "node_id,measurement\nns=2;s=Machine1.Temperature,machine_metrics\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}