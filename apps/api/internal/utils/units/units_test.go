package units

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]int64{"0": 0, "12": 1200, "1,234.5": 123450, ".5": 50, "-3.25": -325, "7.": 700} {
		if got, err := ParseMoney(in); err != nil || got != want {
			t.Errorf("ParseMoney(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "1.234", "abc", "1e3", "--1", "1.2.3"} {
		if _, err := ParseMoney(bad); err == nil {
			t.Errorf("ParseMoney(%q) should fail", bad)
		}
	}
	if got, _ := ParseQty("1.5"); got != 1500 {
		t.Errorf("ParseQty = %d", got)
	}
}

func TestFormat(t *testing.T) {
	cases := map[int64]string{0: "0.00", 5: "0.05", 123450: "1,234.50", -100000099: "-1,000,000.99"}
	for in, want := range cases {
		if got := FormatMoney(in); got != want {
			t.Errorf("FormatMoney(%d) = %q; want %q", in, got, want)
		}
	}
	for in, want := range map[int64]string{12000: "12", 1500: "1.5", 250: "0.25", -2000: "-2", 1234000: "1,234"} {
		if got := FormatQty(in); got != want {
			t.Errorf("FormatQty(%d) = %q; want %q", in, got, want)
		}
	}
}

func TestMath(t *testing.T) {
	if got := Value(1500, 1999); got != 2999 { // 1.5 x 19.99 = 29.985 -> 29.99
		t.Errorf("Value = %d", got)
	}
	if got := Value(-1500, 1999); got != -2999 {
		t.Errorf("Value negative = %d", got)
	}
	// 10 @ 50.00 then 30 @ 60.00 -> 57.50
	if got := AvgCost(10000, 5000, 30000, 6000); got != 5750 {
		t.Errorf("AvgCost = %d", got)
	}
	if got := AvgCost(-2000, 5000, 3000, 7000); got != 7000 {
		t.Errorf("AvgCost from negative stock = %d", got)
	}
}
