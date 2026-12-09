// Package units converts money (int64 minor units, 2 decimals) and quantities
// (int64 milli-units, 3 decimals) to and from text, and does the integer math
// between them. No floating point anywhere.
package units

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

const QtyScale = 1000 // 1 piece = 1000 milli-units

var ErrFormat = errors.New("not a valid number")

// ParseMoney parses "1,234.5" into minor units (123450).
func ParseMoney(s string) (int64, error) { return parseFixed(s, 2) }

// ParseQty parses "1.25" into milli-units (1250).
func ParseQty(s string) (int64, error) { return parseFixed(s, 3) }

func parseFixed(s string, decimals int) (int64, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" && frac == "" || len(frac) > decimals || len(whole) > 15 {
		return 0, ErrFormat
	}
	frac += strings.Repeat("0", decimals-len(frac))
	if whole == "" {
		whole = "0"
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, ErrFormat
		}
	}
	v, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		return 0, ErrFormat
	}
	if neg {
		v = -v
	}
	return v, nil
}

// FormatMoney renders minor units as "1,234.50".
func FormatMoney(v int64) string { return group(formatFixed(v, 2)) }

// FormatQty renders milli-units without trailing zeros: 12000 -> "12", 1500 -> "1.5".
func FormatQty(v int64) string {
	s := formatFixed(v, 3)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return group(s)
}

func formatFixed(v int64, decimals int) string {
	sign := ""
	u := uint64(v)
	if v < 0 {
		sign, u = "-", uint64(-v)
	}
	s := strconv.FormatUint(u, 10)
	if len(s) <= decimals {
		s = strings.Repeat("0", decimals-len(s)+1) + s
	}
	return sign + s[:len(s)-decimals] + "." + s[len(s)-decimals:]
}

func group(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, frac, hasFrac := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if hasFrac {
		return sign + b.String() + "." + frac
	}
	return sign + b.String()
}

// Value is qty (milli-units) times a per-unit amount, rounded half away from zero.
func Value(qty, perUnit int64) int64 { return divRound(mul(qty, perUnit), QtyScale) }

// AvgCost is the moving weighted average after receiving inQty at inCost.
// Stock at or below zero has no meaningful cost, so the incoming cost replaces it.
func AvgCost(oldQty, oldAvg, inQty, inCost int64) int64 {
	if oldQty <= 0 || oldQty+inQty <= 0 {
		return inCost
	}
	return divRound(mul(oldQty, oldAvg)+mul(inQty, inCost), oldQty+inQty)
}

func mul(a, b int64) int64 {
	if a != 0 && (a*b/a != b || (a == -1 && b == math.MinInt64)) {
		panic("units: overflow")
	}
	return a * b
}

func divRound(n, d int64) int64 {
	q, r := n/d, n%d
	if 2*abs(r) >= abs(d) {
		if (n < 0) != (d < 0) {
			q--
		} else {
			q++
		}
	}
	return q
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
