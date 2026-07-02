# go-opcua-recorder

Recorder of values from a OPC UA server, based on the nodes defined in a CSV file and writing the values into InfluxDB.

## CSV Format

The recorder expects a header row with at least these columns:

- `node_id`
- `measurement`
- `field`

Any additional columns become InfluxDB tags when the value is non-empty.

Example:

```csv
node_id,measurement,field,site,line
ns=2;s=Machine1.Temperature,machine_metrics,temperature,plant-a,line-1
ns=2;s=Machine1.Pressure,machine_metrics,pressure,plant-a,line-1
```

## Run

```bash
make build
make run
```
