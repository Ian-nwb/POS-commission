package services

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/modules/inventory/internal/models"
)

func TestReceive(t *testing.T) {
	a, b, extra := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	order := []models.OrderLine{
		{Line: models.Line{ProductID: a, Qty: 10_000}},
		{Line: models.Line{ProductID: b, Qty: 5_000}},
	}

	got, status := receive(order, []models.Line{{ProductID: a, Qty: 10_000}, {ProductID: extra, Qty: 1_000}})
	if status != models.StatusPartial || got[0].Received != 10_000 || got[1].Received != 0 {
		t.Fatalf("first delivery: %s %+v", status, got)
	}
	if order[0].Received != 0 {
		t.Fatal("receive changed the order it was given")
	}

	got, status = receive(got, []models.Line{{ProductID: b, Qty: 6_000}})
	if status != models.StatusReceived || got[1].Received != 6_000 {
		t.Fatalf("second delivery, over the ordered qty: %s %+v", status, got)
	}
}
