package orders

import (
	"context"
	"strings"
	"testing"
	"time"
)

const unknownID = "00000000-0000-4000-8000-000000000000"

func (e *env) exists(t *testing.T, id string) bool {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM orders WHERE id = $1::uuid`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestDeleteRemovesAnOpenOrderAndRefusesADeliveredOne(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priyaID := e.account(t, "Priya Nair", "driver")
	priya := e.login(t, priyaID)
	assigned := e.order(t, seeded{code: "#1", date: "2026-12-31", driver: &priyaID})
	waiting := e.order(t, seeded{code: "#2", date: "2026-12-31"})
	deliveredAt := at("2026-12-31", "08:30")
	done := e.order(t, seeded{code: "#3", date: "2026-12-31", due: ptr("09:00"), driver: &priyaID, deliveredAt: &deliveredAt})

	// The role gate answers before any lookup: a driver gets 403 for an own, a missing and a delivered id alike.
	for _, id := range []string{assigned, unknownID, done} {
		refusal(t, e.do("DELETE", "/v1/orders/"+id, "", priya), 403, "PERMISSION_DENIED")
	}
	refusal(t, e.do("DELETE", "/v1/orders/"+assigned, "", nil), 401, "UNAUTHENTICATED")
	if !e.exists(t, assigned) {
		t.Fatal("a refused delete removed the order")
	}

	for _, id := range []string{assigned, waiting} {
		rec := e.do("DELETE", "/v1/orders/"+id, "", manager)
		want(t, rec, 204)
		if rec.Body.Len() != 0 {
			t.Errorf("a 204 carries %q", rec.Body.String())
		}
		if e.exists(t, id) {
			t.Errorf("order %s is still there", id)
		}
		refusal(t, e.do("DELETE", "/v1/orders/"+id, "", manager), 404, "NOT_FOUND")
		refusal(t, e.do("GET", "/v1/orders/"+id, "", manager), 404, "NOT_FOUND")
	}

	rec := e.do("DELETE", "/v1/orders/"+done, "", manager)
	_, code := refusal(t, rec, 409, "CONFLICT")
	if code != "DELIVERED_LOCKED" || !strings.Contains(rec.Body.String(), "A delivered order stays in the records.") {
		t.Errorf("409 answer %s", rec.Body.String())
	}
	if !e.exists(t, done) {
		t.Fatal("a delivered order was deleted")
	}
	if got := object(t, e.do("GET", "/v1/orders/"+done, "", manager))["status"]; got != "delivered" {
		t.Errorf("status %v", got)
	}
}

func TestDeleteTakesNoBodyNoParameterAndOnlyAUUID(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	id := e.order(t, seeded{code: "#1", date: "2026-12-31"})

	refusal(t, e.do("DELETE", "/v1/orders/"+id, `{"force":true}`, manager), 400, "MALFORMED_REQUEST")
	field, code := refusal(t, e.do("DELETE", "/v1/orders/"+id+"?force=1", "", manager), 400, "MALFORMED_REQUEST")
	if field != "force" || code != "UNKNOWN_PARAMETER" {
		t.Errorf("names %q %q", field, code)
	}
	refusal(t, e.do("DELETE", "/v1/orders/999999999", "", manager), 404, "NOT_FOUND")
	refusal(t, e.do("DELETE", "/v1/orders/"+unknownID, "", manager), 404, "NOT_FOUND")
	if !e.exists(t, id) {
		t.Fatal("a refused delete removed the order")
	}
}

func TestTheManagerDeliversAndUndoesWithTheAssignedDriverRecorded(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priyaID := e.account(t, "Priya Nair", "driver")
	samID := e.account(t, "Sam Whitfield", "driver")
	sam := e.login(t, samID)
	// The clock reads 09:00: due 08:35 is 25 minutes past, and 15 past the 10 minutes of grace.
	id := e.order(t, seeded{code: "#1", date: "2026-12-31", due: ptr("08:35"), driver: &priyaID})
	none := e.order(t, seeded{code: "#2", date: "2026-12-31"})

	open := object(t, e.do("GET", "/v1/orders/"+id, "", manager))
	if open["late"] != "overdue" || open["minutesPast"] != float64(25) || open["driverName"] != "Priya Nair" {
		t.Errorf("open order: %v", open)
	}

	rec := e.do("POST", "/v1/orders/"+id+"/deliver", "", manager)
	want(t, rec, 200)
	got := object(t, rec)
	if got["status"] != "delivered" || got["driverId"] != priyaID || got["late"] != "overdue" || got["minutesPast"] != nil {
		t.Errorf("delivered: %v", got)
	}

	// Pressing again, or a retry after a lost answer, keeps the first delivery time.
	first := at("2026-12-31", "08:50")
	if _, err := e.pool.Exec(context.Background(), `UPDATE orders SET delivered_at = $2 WHERE id = $1::uuid`, id, first); err != nil {
		t.Fatal(err)
	}
	want(t, e.do("POST", "/v1/orders/"+id+"/deliver", "", manager), 200)
	var stored time.Time
	if err := e.pool.QueryRow(context.Background(), `SELECT delivered_at FROM orders WHERE id = $1::uuid`, id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !stored.Equal(first) {
		t.Errorf("delivery time moved to %v", stored)
	}

	// A driver cannot undo another driver's delivery; an unknown id is 404.
	refusal(t, e.do("POST", "/v1/orders/"+id+"/undo-delivery", "", sam), 403, "PERMISSION_DENIED")
	refusal(t, e.do("POST", "/v1/orders/"+id+"/undo-delivery", "", nil), 401, "UNAUTHENTICATED")
	refusal(t, e.do("POST", "/v1/orders/"+unknownID+"/undo-delivery", "", manager), 404, "NOT_FOUND")
	if got := object(t, e.do("GET", "/v1/orders/"+id, "", manager)); got["status"] != "delivered" || got["driverId"] != priyaID {
		t.Errorf("after the refused undo: %v", got)
	}

	rec = e.do("POST", "/v1/orders/"+id+"/undo-delivery", "", manager)
	want(t, rec, 200)
	back := object(t, rec)
	if back["status"] != "assigned" || back["driverId"] != priyaID || back["late"] != "overdue" || back["minutesPast"] != float64(25) {
		t.Errorf("undone: %v", back)
	}
	var leftAt *time.Time
	var leftLate bool
	if err := e.pool.QueryRow(context.Background(), `SELECT delivered_at, delivered_late FROM orders WHERE id = $1::uuid`, id).Scan(&leftAt, &leftLate); err != nil {
		t.Fatal(err)
	}
	if leftAt != nil || leftLate {
		t.Errorf("undo left delivered_at %v, delivered_late %v", leftAt, leftLate)
	}

	// No driver: refused, nothing changes. A time sent by the client is refused too.
	rec = e.do("POST", "/v1/orders/"+none+"/deliver", "", manager)
	_, code := refusal(t, rec, 409, "CONFLICT")
	if code != "NO_DRIVER" || !strings.Contains(rec.Body.String(), "A driver is needed before an order can be marked delivered.") {
		t.Errorf("409 answer %s", rec.Body.String())
	}
	if got := object(t, e.do("GET", "/v1/orders/"+none, "", manager)); got["status"] != "waiting" {
		t.Errorf("status %v", got["status"])
	}
	refusal(t, e.do("POST", "/v1/orders/"+id+"/deliver", `{"deliveredAt":"2026-12-31T08:00:00+07:00"}`, manager), 400, "MALFORMED_REQUEST")
	if got := object(t, e.do("GET", "/v1/orders/"+id, "", manager)); got["status"] != "assigned" {
		t.Errorf("a refused deliver changed the order: %v", got)
	}
}
