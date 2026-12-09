package services

import (
	"testing"
	"time"

	"pos/api/modules/reporting/internal/models"
	salc "pos/api/modules/sales/contract"
)

func TestProjectSaleAndReturn(t *testing.T) {
	manila, _ := time.LoadLocation("Asia/Manila")
	at := time.Date(2026, 12, 7, 16, 30, 0, 0, time.UTC) // 00:30 on the 8th in Manila
	sale := salc.SaleFact{ID: "s1", Number: "MKT-R01-000001", At: at, Subtotal: 20000, Discount: 0, Tax: 2143, Total: 20000, Change: 5000,
		Payments: []salc.FactPayment{{Name: "Cash", Kind: "cash", Amount: 25000}},
		Lines: []salc.FactLine{
			{ProductID: "p1", Qty: 2000, Price: 10000, UnitPrice: 10000, Gross: 20000, Tax: 2143, Net: 17857, Total: 20000},
		}}
	d, lines := projectSale(sale, map[string]int64{"p1": 6000}, manila)
	if d.Date != "2026-12-08" || d.Hour != 0 {
		t.Fatalf("sale lands on %s %d, want the Manila date", d.Date, d.Hour)
	}
	if d.Payments[0].Amount != 20000 {
		t.Fatalf("cash = %d, want tendered minus change", d.Payments[0].Amount)
	}
	if lines[0].Cost != 12000 || !lines[0].Costed || d.Net != 17857 {
		t.Fatalf("line = %+v", lines[0])
	}

	ret := salc.ReturnFact{ID: "r1", SaleID: "s1", At: at, RefundTotal: 10000,
		Lines: []salc.FactReturnLine{{Line: 0, ProductID: "p1", Qty: 1000, Refund: 10000}}}
	rd, rl := projectReturn(ret, map[int]models.Line{0: lines[0]}, manila)
	if rl[0].Qty != -1000 || rl[0].Net != -8929 || rl[0].Tax != -1071 || rl[0].Cost != -6000 {
		t.Fatalf("return line = %+v", rl[0])
	}
	if rd.Total != -10000 || rd.Net+d.Net != 8928 {
		t.Fatalf("return doc = %+v", rd)
	}
}

func TestShareRounds(t *testing.T) {
	if share(17857, 1000, 2000) != 8929 || share(-17857, 1000, 2000) != -8929 || share(5, 1, 0) != 0 {
		t.Fatal("share rounding")
	}
}
