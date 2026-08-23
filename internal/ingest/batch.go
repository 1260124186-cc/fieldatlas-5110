package ingest

import (
	"bufio"
	"encoding/csv"
	"example.com/fieldatlas/internal/catalog"
	"io"
	"strings"
)

type Row struct {
	Species     string
	Region      string
	ObservedAt  string
	Description string
	Tags        []string
}

func ReadRows(r io.Reader) ([]Row, error) {
	reader := csv.NewReader(bufio.NewReader(r))
	rows := make([]Row, 0)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(record) < 5 {
			continue
		}
		tags := strings.Split(record[4], "|")
		rows = append(rows, Row{Species: record[0], Region: record[1], ObservedAt: record[2], Description: record[3], Tags: tags})
	}
	return rows, nil
}
func RowsToInputs(rows []Row) ([]catalog.CreateInput, error) {
	out := make([]catalog.CreateInput, 0, len(rows))
	for _, row := range rows {
		in, err := BuildInput(row.Species, row.Region, row.ObservedAt, row.Description, row.Tags)
		if err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, nil
}
func SafeField(v string) string { return strings.TrimSpace(strings.ReplaceAll(v, "\n", " ")) }
