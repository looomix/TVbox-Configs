package mirror

import (
	"strings"
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

func TestOrderFromStatuses(t *testing.T) {
	statuses := []model.MirrorStatus{
		{Name: "gh-proxy", OK: true, LatencyMs: 900},
		{Name: "jsDelivr CDN", OK: true, LatencyMs: 120},
		{Name: "Raw", OK: false},
		{Name: "ghproxy", OK: false},
		{Name: "ghfast", OK: true, LatencyMs: 300},
	}
	got := strings.Join(OrderFromStatuses(statuses), ",")
	want := "jsDelivr CDN,ghfast,gh-proxy,Raw,ghproxy"
	if got != want {
		t.Fatalf("OrderFromStatuses = %q, want %q", got, want)
	}
	SetOrder(OrderFromStatuses(statuses))
	defer SetOrder(defaultOrder)
	ms := List("o", "r", "main", "api/tvbox.json")
	if len(ms) == 0 || ms[0].Name != "jsDelivr CDN" || ms[0].Kind != "primary" {
		t.Fatalf("List after restoring order = %+v", ms)
	}
}
