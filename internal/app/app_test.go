package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go-opcua-recorder/internal/config"
)

type fakeReader struct {
	values map[string]any
	reads  []string
}

func (f *fakeReader) Connect(context.Context) error { return nil }
func (f *fakeReader) Close(context.Context) error    { return nil }
func (f *fakeReader) ReadValue(_ context.Context, nodeID string) (any, error) {
	f.reads = append(f.reads, nodeID)
	return f.values[nodeID], nil
}

type fakeWriter struct {
	records []writtenPoint
}

type writtenPoint struct {
	measurement string
	tags        map[string]string
	fields      map[string]any
	timestamp   time.Time
}

func (f *fakeWriter) WritePoint(_ context.Context, measurement string, tags map[string]string, fields map[string]any, timestamp time.Time) error {
	clonedTags := map[string]string{}
	for key, value := range tags {
		clonedTags[key] = value
	}
	clonedFields := map[string]any{}
	for key, value := range fields {
		clonedFields[key] = value
	}
	f.records = append(f.records, writtenPoint{measurement: measurement, tags: clonedTags, fields: clonedFields, timestamp: timestamp})
	return nil
}

func (f *fakeWriter) Close() {}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nodes.csv")
	content := "node_id,measurement,field,site\nns=2;s=Machine1.Temperature,machine_metrics,temperature,plant-a\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg := config.Config{
		Endpoint:          "opc.tcp://localhost:4840",
		CSVPath:           path,
		InfluxURL:         "http://localhost:8086",
		InfluxToken:       "token",
		InfluxOrg:         "org",
		InfluxBucket:      "bucket",
		MeasurementPrefix: "demo_",
		Timeout:           time.Second,
	}

	reader := &fakeReader{values: map[string]any{"ns=2;s=Machine1.Temperature": 42.5}}
	writer := &fakeWriter{}

	if err := Run(context.Background(), cfg, func(string) (Reader, error) { return reader, nil }, func(config.Config) (Writer, error) { return writer, nil }); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if len(reader.reads) != 1 {
		t.Fatalf("expected 1 read, got %d", len(reader.reads))
	}
	if len(writer.records) != 1 {
		t.Fatalf("expected 1 write, got %d", len(writer.records))
	}
	if writer.records[0].measurement != "demo_machine_metrics" {
		t.Fatalf("unexpected measurement: %s", writer.records[0].measurement)
	}
	if writer.records[0].fields["temperature"] != float64(42.5) {
		t.Fatalf("unexpected field value: %#v", writer.records[0].fields)
	}
}