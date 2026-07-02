package config

import (
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"
)

// Configuration struct for the application
type Config struct {
	Endpoint          string
	CSVPath           string
	InfluxURL         string
	InfluxToken       string
	InfluxOrg         string
	InfluxBucket      string
	MeasurementPrefix string
	Timeout           time.Duration
}

// Generate default configuration values
func Default() Config {
	return Config{
		InfluxURL: "http://localhost:8086",
		Timeout:   30 * time.Second,
	}
}

// Parse command-line arguments and return a Config struct
func Parse(args []string) (Config, error) {

	cfg := Default()
	fs := flag.NewFlagSet("opcua-recorder", flag.ContinueOnError)
	fs.StringVar(&cfg.Endpoint, "opcua-endpoint", cfg.Endpoint, "OPC UA endpoint URL")
	fs.StringVar(&cfg.CSVPath, "csv", cfg.CSVPath, "Path to the CSV file containing node definitions")
	fs.StringVar(&cfg.InfluxURL, "influx-url", cfg.InfluxURL, "InfluxDB URL")
	fs.StringVar(&cfg.InfluxToken, "influx-token", cfg.InfluxToken, "InfluxDB token")
	fs.StringVar(&cfg.InfluxOrg, "influx-org", cfg.InfluxOrg, "InfluxDB organization")
	fs.StringVar(&cfg.InfluxBucket, "influx-bucket", cfg.InfluxBucket, "InfluxDB bucket")
	fs.StringVar(&cfg.MeasurementPrefix, "measurement-prefix", cfg.MeasurementPrefix, "Optional prefix added to every measurement name")
	fs.DurationVar(&cfg.Timeout, "timeout", cfg.Timeout, "Overall run timeout")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.Endpoint) == "" {
		errs = append(errs, errors.New("opcua endpoint is required"))
	}
	if strings.TrimSpace(c.CSVPath) == "" {
		errs = append(errs, errors.New("csv path is required"))
	}
	if strings.TrimSpace(c.InfluxURL) == "" {
		errs = append(errs, errors.New("influx url is required"))
	}
	if strings.TrimSpace(c.InfluxToken) == "" {
		errs = append(errs, errors.New("influx token is required"))
	}
	if strings.TrimSpace(c.InfluxOrg) == "" {
		errs = append(errs, errors.New("influx org is required"))
	}
	if strings.TrimSpace(c.InfluxBucket) == "" {
		errs = append(errs, errors.New("influx bucket is required"))
	}
	if c.Timeout <= 0 {
		errs = append(errs, fmt.Errorf("timeout must be greater than zero"))
	}
	return errors.Join(errs...)
}
