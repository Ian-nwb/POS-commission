//go:build js && wasm

// Command wasm exposes the engine to the POS as posengine.compute / tender / refund.
// Each takes and returns JSON strings; results are {"ok": ...} or {"error": {"field", "message"}}.
package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	"pos/posengine"
)

func reply(v any, err error) any {
	out := map[string]any{"ok": v}
	if err != nil {
		var e *posengine.Error
		if !errors.As(err, &e) {
			e = &posengine.Error{Message: err.Error()}
		}
		out = map[string]any{"error": e}
	}
	b, _ := json.Marshal(out)
	return string(b)
}

func handler[T any](fn func(T) (any, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		var in T
		if len(args) != 1 {
			return reply(nil, errors.New("expected one JSON argument"))
		}
		if err := json.Unmarshal([]byte(args[0].String()), &in); err != nil {
			return reply(nil, err)
		}
		return reply(fn(in))
	})
}

type tenderIn struct {
	Total    int64               `json:"total"`
	Payments []posengine.Payment `json:"payments"`
}

type refundIn struct {
	Amount         int64 `json:"amount"`
	SoldQty        int64 `json:"sold_qty"`
	ReturnedBefore int64 `json:"returned_before"`
	Qty            int64 `json:"qty"`
}

func main() {
	js.Global().Set("posengine", js.ValueOf(map[string]any{
		"compute": handler(func(in posengine.Input) (any, error) { return posengine.Compute(in) }),
		"tender": handler(func(in tenderIn) (any, error) {
			change, err := posengine.Tender(in.Total, in.Payments)
			return map[string]int64{"change": change}, err
		}),
		"refund": handler(func(in refundIn) (any, error) {
			amount, err := posengine.RefundShare(in.Amount, in.SoldQty, in.ReturnedBefore, in.Qty)
			return map[string]int64{"amount": amount}, err
		}),
	}))
	select {} // keep the exports alive
}
