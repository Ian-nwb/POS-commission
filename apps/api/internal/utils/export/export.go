// Package export renders a table as CSV or PDF. Every list and report uses it.
package export

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/signature"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/border"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/consts/orientation"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"

	"pos/api/internal/utils/apperror"
)

type Column struct {
	Header string
	Width  int  // relative width; defaults to 1
	Right  bool // right-align (numbers)
}

type Table struct {
	Title       string
	Company     string
	Filters     []string // human-readable filter lines, e.g. "Branch: Makati"
	GeneratedBy string
	Timezone    string // IANA name; times are shown in it (UTC if empty or invalid)
	Columns     []Column
	Rows        [][]string
	Notes       []string // PDF only: lines printed under the table, e.g. totals
	Signatures  []string // PDF only: signature lines, e.g. "Received by"
	RowHeight   float64  // PDF only: fixed row height in mm, e.g. room to write by hand; 0 = fit content
	Totals      int      // the last Totals rows are totals, kept at the bottom when the screen sorts
}

// Time formats a timestamp in the table's timezone, e.g. "08 Dec 2026, 14:05".
func (t Table) Time(at time.Time) string {
	loc, err := time.LoadLocation(t.Timezone)
	if err != nil {
		loc = time.UTC
	}
	return at.In(loc).Format("02 Jan 2006, 15:04")
}

// CSV renders UTF-8 with a BOM so Excel detects the encoding.
func CSV(t Table) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	head := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		head[i] = c.Header
	}
	if err := w.Write(head); err != nil {
		return nil, err
	}
	for _, r := range t.Rows {
		if err := w.Write(sanitize(r)); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// sanitize neutralises spreadsheet formula injection in user-entered text.
func sanitize(r []string) []string {
	out := make([]string, len(r))
	for i, v := range r {
		if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) && !isNumber(v) {
			v = "'" + v
		}
		out[i] = v
	}
	return out
}

func isNumber(s string) bool {
	_, err := fmt.Sscanf(strings.ReplaceAll(s, ",", ""), "%f", new(float64))
	return err == nil
}

var (
	ink     = &props.Color{Red: 22, Green: 25, Blue: 31}
	muted   = &props.Color{Red: 104, Green: 112, Blue: 128}
	headBg  = &props.Color{Red: 238, Green: 240, Blue: 243}
	divider = &props.Color{Red: 226, Green: 229, Blue: 234}
)

// PDF renders an A4 table with a header block and page numbers.
func PDF(t Table) ([]byte, error) {
	grid := 0
	for _, c := range t.Columns {
		grid += max(c.Width, 1)
	}
	orient := orientation.Vertical
	if grid > 12 {
		orient = orientation.Horizontal
	}
	cfg := config.NewBuilder().
		WithOrientation(orient).
		WithMaxGridSize(grid).
		WithLeftMargin(12).WithRightMargin(12).WithTopMargin(12).
		WithDefaultFont(&props.Font{Size: 8, Color: ink}).
		WithPageNumber(props.PageNumber{Pattern: "Page {current} of {total}", Place: props.RightBottom, Size: 7, Color: muted}).
		WithTitle(t.Title, true).
		Build()
	m := maroto.New(cfg)

	m.AddRows(text.NewRow(7, t.Company, props.Text{Size: 8, Color: muted}))
	m.AddRows(text.NewRow(9, t.Title, props.Text{Size: 13, Style: fontstyle.Bold}))
	meta := append([]string{}, t.Filters...)
	meta = append(meta, "Generated "+t.Time(time.Now())+" by "+t.GeneratedBy)
	for _, line := range meta {
		m.AddRows(text.NewRow(5, line, props.Text{Size: 8, Color: muted}))
	}
	m.AddRows(row.New(4))

	head := make([]core.Col, len(t.Columns))
	for i, c := range t.Columns {
		head[i] = text.NewCol(max(c.Width, 1), c.Header, cellText(c, true)).
			WithStyle(&props.Cell{BackgroundColor: headBg})
	}
	if err := m.RegisterHeader(row.New(7).Add(head...)); err != nil {
		// The header block above already takes space on page one; a repeating header is a nice-to-have.
		m.AddRow(7, head...)
	}

	for _, r := range t.Rows {
		cols := make([]core.Col, len(t.Columns))
		for i, c := range t.Columns {
			v := ""
			if i < len(r) {
				v = r[i]
			}
			cols[i] = text.NewCol(max(c.Width, 1), v, cellText(c, false)).
				WithStyle(&props.Cell{BorderType: border.Bottom, BorderColor: divider, BorderThickness: 0.1})
		}
		if t.RowHeight > 0 {
			m.AddRow(t.RowHeight, cols...)
		} else {
			m.AddAutoRow(cols...)
		}
	}
	if len(t.Rows) == 0 {
		m.AddRows(text.NewRow(8, "No records match the selected filters.", props.Text{Top: 2, Color: muted}))
	}
	if len(t.Notes) > 0 {
		m.AddRows(row.New(3))
		for _, n := range t.Notes {
			m.AddRows(text.NewRow(5, n, props.Text{Size: 9, Style: fontstyle.Bold, Align: align.Right}))
		}
	}
	if len(t.Signatures) > 0 {
		cols := make([]core.Col, len(t.Signatures))
		for i, label := range t.Signatures {
			cols[i] = col.New(grid / len(t.Signatures)).Add(signature.New(label, props.Signature{FontSize: 8, FontColor: muted, LineColor: muted}))
		}
		m.AddRows(row.New(14), row.New(18).Add(cols...))
	}

	doc, err := m.Generate()
	if err != nil {
		return nil, err
	}
	return doc.GetBytes(), nil
}

func cellText(c Column, head bool) props.Text {
	p := props.Text{Top: 1.5, Bottom: 1.5, Left: 1.5, Right: 1.5, Size: 8}
	if head {
		p.Style, p.Size, p.Color = fontstyle.Bold, 7, muted
	}
	if c.Right {
		p.Align = align.Right
	}
	return p
}

// JSON is how reports reach the screen: the same table the CSV and PDF are made from.
type JSON struct {
	Title   string     `json:"title"`
	Filters []string   `json:"filters"`
	Columns []JSONCol  `json:"columns"`
	Rows    [][]string `json:"rows"`
	Notes   []string   `json:"notes"`
	Totals  int        `json:"totals"`
}

type JSONCol struct {
	Header string `json:"header"`
	Right  bool   `json:"right"`
}

// SendReport answers with the table as JSON, or as a download when format is csv or pdf.
func SendReport(c fiber.Ctx, format, filename string, t Table) error {
	if format != "" {
		return Send(c, format, filename, t)
	}
	cols := make([]JSONCol, len(t.Columns))
	for i, col := range t.Columns {
		cols[i] = JSONCol{Header: col.Header, Right: col.Right}
	}
	rows, filters, notes := t.Rows, t.Filters, t.Notes
	if rows == nil {
		rows = [][]string{}
	}
	if filters == nil {
		filters = []string{}
	}
	if notes == nil {
		notes = []string{}
	}
	return c.JSON(JSON{Title: t.Title, Filters: filters, Columns: cols, Rows: rows, Notes: notes, Totals: t.Totals})
}

// Send writes the table in the requested format ("csv" or "pdf") as a download.
func Send(c fiber.Ctx, format, filename string, t Table) error {
	var (
		body []byte
		err  error
		ct   string
	)
	switch format {
	case "csv":
		body, err = CSV(t)
		ct = "text/csv; charset=utf-8"
	case "pdf":
		body, err = PDF(t)
		ct = "application/pdf"
	default:
		return apperror.Field("format", "Must be csv or pdf.")
	}
	if err != nil {
		return err
	}
	c.Attachment(fmt.Sprintf("%s-%s.%s", filename, time.Now().Format("20060102-1504"), format))
	c.Set(fiber.HeaderContentType, ct)
	return c.Send(body)
}
