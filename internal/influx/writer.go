package influx

import (
	"context"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

type Writer struct {
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
}

func New(cfgURL, token, org, bucket string) (*Writer, error) {
	client := influxdb2.NewClient(cfgURL, token)
	return &Writer{
		client:   client,
		writeAPI: client.WriteAPIBlocking(org, bucket),
	}, nil
}

func (w *Writer) WritePoint(ctx context.Context, measurement string, tags map[string]string, fields map[string]any, timestamp time.Time) error {
	point := write.NewPoint(measurement, tags, fields, timestamp)
	return w.writeAPI.WritePoint(ctx, point)
}

func (w *Writer) Close() {
	if w.client != nil {
		w.client.Close()
	}
}