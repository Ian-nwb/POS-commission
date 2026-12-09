package httpx

import (
	"errors"
	"testing"

	"pos/api/internal/utils/apperror"
)

type inner struct {
	Name string `json:"name" validate:"required"`
}

type receipt struct {
	Width int `json:"paper_width" validate:"oneof=58 80"`
}

type outer struct {
	Code string `json:"code" validate:"required"`
	inner
	Receipt receipt `json:"receipt"`
}

func TestValidateFieldNames(t *testing.T) {
	err := Validate(outer{Receipt: receipt{Width: 70}})
	var ae *apperror.Error
	if !errors.As(err, &ae) {
		t.Fatalf("want validation error, got %v", err)
	}
	for _, f := range []string{"code", "name", "receipt.paper_width"} {
		if _, ok := ae.Fields[f]; !ok {
			t.Errorf("missing field %q in %v", f, ae.Fields)
		}
	}
}
