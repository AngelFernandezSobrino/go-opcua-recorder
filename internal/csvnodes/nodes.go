package csvnodes

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type Node struct {
	NodeID      string
	Measurement string
	Field       string
	Tags        map[string]string
}

func Load(path string) ([]Node, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("csv file %q is empty", path)
	}

	headers := normalizeHeaders(records[0])
	index := map[string]int{}
	for i, header := range headers {
		index[header] = i
	}

	for _, required := range []string{"node_id", "measurement", "field"} {
		if _, ok := index[required]; !ok {
			return nil, fmt.Errorf("csv file %q is missing required column %q", path, required)
		}
	}

	nodes := make([]Node, 0, len(records)-1)
	for rowIndex, record := range records[1:] {
		if len(record) < len(headers) {
			return nil, fmt.Errorf("row %d has %d values, want at least %d", rowIndex+2, len(record), len(headers))
		}

		node := Node{
			NodeID:      strings.TrimSpace(record[index["node_id"]]),
			Measurement: strings.TrimSpace(record[index["measurement"]]),
			Field:       strings.TrimSpace(record[index["field"]]),
			Tags:        map[string]string{},
		}

		for column, columnIndex := range index {
			if column == "node_id" || column == "measurement" || column == "field" {
				continue
			}
			value := strings.TrimSpace(record[columnIndex])
			if value != "" {
				node.Tags[column] = value
			}
		}

		if node.NodeID == "" || node.Measurement == "" || node.Field == "" {
			return nil, fmt.Errorf("row %d must not contain empty node_id, measurement, or field values", rowIndex+2)
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}

func normalizeHeaders(headers []string) []string {
	normalized := make([]string, len(headers))
	for i, header := range headers {
		normalized[i] = normalizeHeader(header)
	}
	return normalized
}

func normalizeHeader(header string) string {
	cleaned := strings.TrimSpace(strings.ToLower(header))
	cleaned = strings.ReplaceAll(cleaned, " ", "_")
	cleaned = strings.ReplaceAll(cleaned, "-", "_")
	return cleaned
}