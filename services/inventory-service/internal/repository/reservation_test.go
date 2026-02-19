package repository

import (
	"reflect"
	"testing"
	"time"

	"github.com/example/go-commerce/services/inventory-service/internal/events"
)

func TestBuildReservationMap_AggregatesDuplicateSKUs(t *testing.T) {
	items := []events.OrderCreatedItem{
		{SKU: "sku-1", Qty: 2},
		{SKU: "sku-2", Qty: 1},
		{SKU: "sku-1", Qty: 3},
	}

	got := buildReservationMap(items)
	want := map[string]int{"sku-1": 5, "sku-2": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected reservation map: got=%v want=%v", got, want)
	}
}

func TestReservationItems_FromMap(t *testing.T) {
	input := map[string]int{"sku-a": 4, "sku-b": 2}
	items := reservationItems(input)

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	got := map[string]int{}
	for _, it := range items {
		got[it.SKU] = it.Qty
	}
	if !reflect.DeepEqual(got, input) {
		t.Fatalf("unexpected items conversion: got=%v want=%v", got, input)
	}
}

func TestReservationTTL_Is15Minutes(t *testing.T) {
	if reservationTTL() != 15*time.Minute {
		t.Fatalf("unexpected ttl: got=%v want=%v", reservationTTL(), 15*time.Minute)
	}
}

func TestRedisKeys_Format(t *testing.T) {
	if got := reservationRedisKey("order-1"); got != "reservation:order-1" {
		t.Fatalf("unexpected reservation redis key: %s", got)
	}
	if got := processedEventRedisKey("evt-1"); got != "processed:event:evt-1" {
		t.Fatalf("unexpected processed redis key: %s", got)
	}
}

