package report

import (
	"testing"
	"time"
)

func TestRangeAndPrevious(t *testing.T) {
	q := Query{From: "2026-12-01", To: "2026-12-07"}
	from, to, err := q.Range(time.UTC)
	if err != nil || from.Day() != 1 || to.Day() != 8 {
		t.Fatalf("range = %v %v %v", from, to, err)
	}
	if p := q.Previous(); p.From != "2026-11-24" || p.To != "2026-11-30" {
		t.Fatalf("previous = %+v", p)
	}
	if _, _, err := (Query{From: "2026-12-07", To: "2026-12-01"}).Range(time.UTC); err == nil {
		t.Fatal("reversed range accepted")
	}
}

func TestPercent(t *testing.T) {
	for _, c := range []struct {
		part, whole int64
		want        string
	}{{1, 3, "33.3%"}, {-1, 4, "-25.0%"}, {5, 0, ""}, {2, 2, "100.0%"}} {
		if got := Percent(c.part, c.whole); got != c.want {
			t.Errorf("Percent(%d, %d) = %q, want %q", c.part, c.whole, got, c.want)
		}
	}
}
