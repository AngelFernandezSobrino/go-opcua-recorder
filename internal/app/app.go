package app

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"go-opcua-recorder/internal/config"
	"go-opcua-recorder/internal/csvnodes"
)

type Reader interface {
	Connect(context.Context) error
	Close(context.Context) error
	ReadValue(context.Context, string) (any, error)
}

type Writer interface {
	WritePoint(context.Context, string, map[string]string, map[string]any, time.Time) error
	Close()
}

type ReaderFactory func(endpoint string) (Reader, error)
type WriterFactory func(cfg config.Config) (Writer, error)

func Run(ctx context.Context, cfg config.Config, newReader ReaderFactory, newWriter WriterFactory) error {
	nodes, err := csvnodes.Load(cfg.CSVPath)
	if err != nil {
		return err
	}

	reader, err := newReader(cfg.Endpoint)
	if err != nil {
		return err
	}
	defer reader.Close(context.Background())

	if err := reader.Connect(ctx); err != nil {
		return err
	}

	writer, err := newWriter(cfg)
	if err != nil {
		return err
	}
	defer writer.Close()

	for _, node := range nodes {
		value, err := reader.ReadValue(ctx, node.NodeID)
		if err != nil {
			return fmt.Errorf("read node %s: %w", node.NodeID, err)
		}

		fieldValue, err := normalizeFieldValue(value)
		if err != nil {
			return fmt.Errorf("node %s: %w", node.NodeID, err)
		}

		fields := map[string]any{node.Field: fieldValue}
		measurement := cfg.MeasurementPrefix + node.Measurement
		if err := writer.WritePoint(ctx, measurement, node.Tags, fields, time.Now().UTC()); err != nil {
			return fmt.Errorf("write node %s: %w", node.NodeID, err)
		}
	}

	return nil
}

func normalizeFieldValue(value any) (any, error) {
	if value == nil {
		return nil, fmt.Errorf("opc ua value is nil")
	}

	switch typed := value.(type) {
	case bool, string, []byte, time.Time, float64, int64, uint64:
		return typed, nil
	case float32:
		return float64(typed), nil
	}

	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return nil, fmt.Errorf("opc ua value is invalid")
	}

	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		return rv.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return rv.Uint(), nil
	case reflect.Float32, reflect.Float64:
		return rv.Float(), nil
	}

	return nil, fmt.Errorf("unsupported OPC UA value type %T", value)
}
