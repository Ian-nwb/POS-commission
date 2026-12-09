// Package csvin reads uploaded CSV files with a header row into maps keyed by
// lowercase column name (spaces become underscores), the way spreadsheets export them (optional BOM).
package csvin

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Row struct {
	Line   int // 1-based line in the file, for error messages
	Values map[string]string
}

func (r Row) Get(col string) string { return strings.TrimSpace(r.Values[col]) }

// Read parses the file, checks the required columns exist, and refuses more than maxRows rows.
func Read(r io.Reader, maxRows int, required ...string) ([]Row, error) {
	data, err := io.ReadAll(io.LimitReader(r, 8<<20))
	if err != nil {
		return nil, err
	}
	cr := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))))
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("The file is empty.")
	}
	if err != nil {
		return nil, fmt.Errorf("The file is not a valid CSV: %w", err)
	}
	cols := make([]string, len(head))
	for i, h := range head {
		cols[i] = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(h)), " ", "_")
	}
	for _, req := range required {
		if !contains(cols, req) {
			return nil, fmt.Errorf("Missing column %q. Required columns: %s.", req, strings.Join(required, ", "))
		}
	}
	var rows []Row
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("The file is not a valid CSV: %w", err)
		}
		line, _ := cr.FieldPos(0)
		if blank(rec) {
			continue
		}
		if len(rows) == maxRows {
			return nil, fmt.Errorf("The file has more than %d rows. Split it into smaller files.", maxRows)
		}
		v := make(map[string]string, len(cols))
		for i, c := range cols {
			if i < len(rec) {
				v[c] = rec[i]
			}
		}
		rows = append(rows, Row{Line: line, Values: v})
	}
	if len(rows) == 0 {
		return nil, errors.New("The file has no data rows.")
	}
	return rows, nil
}

func contains(cols []string, c string) bool {
	for _, x := range cols {
		if x == c {
			return true
		}
	}
	return false
}

func blank(rec []string) bool {
	for _, f := range rec {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}
