package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go-opcua-recorder/internal/app"
	"go-opcua-recorder/internal/config"
	influxclient "go-opcua-recorder/internal/influx"
	opcuaclient "go-opcua-recorder/internal/opcua"
)

func main() {

	cfg, err := config.Parse(os.Args[1:])

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	newReader := func(endpoint string) (app.Reader, error) {
		return opcuaclient.New(endpoint)
	}
	newWriter := func(cfg config.Config) (app.Writer, error) {
		return influxclient.New(cfg.InfluxURL, cfg.InfluxToken, cfg.InfluxOrg, cfg.InfluxBucket)
	}

	if err := app.Run(ctx, cfg, newReader, newWriter); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
