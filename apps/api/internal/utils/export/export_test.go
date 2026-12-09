package export

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestCSVHasBOMAndNeutralisesFormulas(t *testing.T) {
	b, err := CSV(Table{Columns: []Column{{Header: "Name"}, {Header: "Amount"}},
		Rows: [][]string{{"=HYPERLINK(\"x\")", "-12.50"}, {"@SUM(A1)", "1,200.00"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("\xEF\xBB\xBF")) {
		t.Fatal("missing UTF-8 BOM")
	}
	s := string(b)
	for _, want := range []string{`"'=HYPERLINK(""x"")"`, "-12.50", "'@SUM(A1)", `"1,200.00"`} {
		if !strings.Contains(s, want) {
			t.Errorf("CSV missing %q:\n%s", want, s)
		}
	}
}

func TestPDFRendersAndTimeUsesTimezone(t *testing.T) {
	tbl := Table{Title: "T", Timezone: "Asia/Manila", Columns: []Column{{Header: "A"}}, Rows: [][]string{{"x"}}}
	b, err := PDF(tbl)
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("not a PDF: %v", err)
	}
	if got := tbl.Time(time.Date(2026, 1, 1, 6, 0, 0, 0, time.UTC)); got != "01 Jan 2026, 14:00" {
		t.Errorf("Time = %q", got)
	}
}
