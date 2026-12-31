package orders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/auth"
)

// DeliveredLockedMessage is the sentence the manager is shown word for word
// when a delivered order's driver would change.
const DeliveredLockedMessage = "A delivered order cannot be reassigned. Undo the delivery first."

// codeLock serialises everything that reads the highest code to hand out the
// next one or renames a code. Lock order, once: this, then the order row, then
// the driver account.
const codeLock = `SELECT pg_advisory_xact_lock(hashtext('orders.code'))`

// writable names the fields a client may send, in the order they are checked
// and reported; echoes are what the data layer sends back from a read and are
// ignored because the server owns them.
var (
	writable = []string{"code", "customer", "address", "date", "dueBy", "driverId", "items", "notes"}
	echoes   = []string{"id", "updated_at", "status", "late", "minutesPast", "driverName"}
)

// draft is an order's writable values. dueBy and driverID are nil for "none".
type draft struct {
	code, customer, address, date, items, notes string
	dueBy, driverID                             *string
}

func samePtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (d draft) same(o draft) bool {
	return d.code == o.code && d.customer == o.customer && d.address == o.address && d.date == o.date &&
		d.items == o.items && d.notes == o.notes && samePtr(d.dueBy, o.dueBy) && samePtr(d.driverID, o.driverID)
}

func draftOf(r Row) draft {
	return draft{code: r.Code, customer: r.Customer, address: r.Address, date: r.Date,
		items: r.Items, notes: r.Notes, dueBy: r.DueBy, driverID: r.DriverID}
}

// readObject reads the body as one JSON object, key by key: a key outside the
// schema is 422 UNKNOWN_FIELD (the collection-write exception), so unlike
// apikit.Decode it cannot be a typed struct.
func readObject(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, *apikit.Error) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request must be JSON (Content-Type: application/json).")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, apikit.MaxBody))
	var raw map[string]json.RawMessage
	if err := dec.Decode(&raw); err != nil || raw == nil || dec.More() {
		return nil, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request body must be one JSON object.")
	}
	return raw, nil
}

type kind int

const (
	isText kind = iota
	isNull
	isOther
)

func read(raw json.RawMessage) (string, kind) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", isNull
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", isOther
	}
	return s, isText
}

func detail(field, code, message string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: message}
}

// required checks a text that must hold 1..max characters once trimmed.
func required(field, label string, max int, raw json.RawMessage) (string, *apikit.Detail) {
	s, k := read(raw)
	switch {
	case k == isNull:
		d := detail(field, "REQUIRED", label+" is needed.")
		return "", &d
	case k == isOther:
		d := detail(field, "INVALID_TYPE", label+" must be text.")
		return "", &d
	}
	s = strings.TrimSpace(s)
	switch {
	case strings.ContainsRune(s, 0):
		d := detail(field, "INVALID_FORMAT", label+" holds a character that cannot be saved.")
		return "", &d
	case s == "":
		d := detail(field, "REQUIRED", label+" is needed.")
		return "", &d
	case utf8.RuneCountInString(s) > max:
		d := detail(field, "TOO_LONG", label+" is at most "+strconv.Itoa(max)+" characters.")
		return "", &d
	}
	return s, nil
}

// optionalText checks a text that may be empty: null is the wrong type.
func optionalText(field, label string, max int, raw json.RawMessage) (string, *apikit.Detail) {
	s, k := read(raw)
	if k != isText {
		d := detail(field, "INVALID_TYPE", label+" must be text.")
		return "", &d
	}
	s = strings.TrimSpace(s)
	switch {
	case strings.ContainsRune(s, 0):
		d := detail(field, "INVALID_FORMAT", label+" holds a character that cannot be saved.")
		return "", &d
	case utf8.RuneCountInString(s) > max:
		d := detail(field, "TOO_LONG", label+" is at most "+strconv.Itoa(max)+" characters.")
		return "", &d
	}
	return s, nil
}

// clearable reads a value that null or "" clears.
func clearable(field string, raw json.RawMessage, check func(string) *apikit.Detail) (*string, *apikit.Detail) {
	s, k := read(raw)
	if k == isOther {
		d := detail(field, "INVALID_TYPE", field+" must be text or null.")
		return nil, &d
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if d := check(s); d != nil {
		return nil, d
	}
	return &s, nil
}

// apply lays the body over base. Every wrong field is reported, in the order of
// writable, then the keys outside the schema. On create code is ignored and
// customer, address and date must be present.
func apply(base draft, raw map[string]json.RawMessage, create bool) (draft, []apikit.Detail) {
	d := base
	var bad []apikit.Detail
	add := func(e *apikit.Detail) {
		if e != nil {
			bad = append(bad, *e)
		}
	}
	for _, key := range writable {
		v, present := raw[key]
		if !present {
			if create && (key == "customer" || key == "address" || key == "date") {
				add(&apikit.Detail{Field: key, Code: "REQUIRED", Message: label(key) + " is needed."})
			}
			continue
		}
		var e *apikit.Detail
		switch key {
		case "code":
			if !create {
				d.code, e = required(key, "Order", 12, v)
			}
		case "customer":
			d.customer, e = required(key, "Customer", 60, v)
		case "address":
			d.address, e = required(key, "Address", 120, v)
		case "date":
			d.date, e = checkDate(v)
		case "dueBy":
			d.dueBy, e = clearable(key, v, func(s string) *apikit.Detail {
				if timeForm.MatchString(s) {
					return nil
				}
				x := detail(key, "INVALID_FORMAT", "Deliver by must be a time such as 14:30.")
				return &x
			})
		case "driverId":
			d.driverID, e = clearable(key, v, func(s string) *apikit.Detail {
				if uuidForm.MatchString(s) {
					return nil
				}
				x := detail(key, "NOT_A_DRIVER", "Choose one of the drivers.")
				return &x
			})
			if d.driverID != nil {
				lower := strings.ToLower(*d.driverID)
				d.driverID = &lower
			}
		case "items":
			d.items, e = optionalText(key, "What is in it", 80, v)
		case "notes":
			d.notes, e = optionalText(key, "Note for the driver", 200, v)
		}
		add(e)
	}
	var unknown []string
	for key := range raw {
		if !contains(writable, key) && !contains(echoes, key) {
			unknown = append(unknown, key)
		}
	}
	sort.Strings(unknown)
	for _, key := range unknown {
		add(&apikit.Detail{Field: key, Code: "UNKNOWN_FIELD", Message: key + " is not a field of an order."})
	}
	return d, bad
}

func label(key string) string {
	if key == "date" {
		return "Delivery date"
	}
	return strings.ToUpper(key[:1]) + key[1:]
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func checkDate(raw json.RawMessage) (string, *apikit.Detail) {
	s, k := read(raw)
	switch {
	case k == isNull:
		d := detail("date", "REQUIRED", "Delivery date is needed.")
		return "", &d
	case k == isOther:
		d := detail("date", "INVALID_TYPE", "Delivery date must be text.")
		return "", &d
	}
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		d := detail("date", "REQUIRED", "Delivery date is needed.")
		return "", &d
	case !isDay(s):
		d := detail("date", "INVALID_FORMAT", "Delivery date must be a date such as 2026-12-31.")
		return "", &d
	}
	return s, nil
}

func statusFor(driverID *string) string {
	if driverID == nil {
		return StatusWaiting
	}
	return StatusAssigned
}

// requireDriver holds the account's row (a share lock) so it cannot be deleted
// before the commit, and refuses one that is unknown or not a driver.
func requireDriver(ctx context.Context, tx pgx.Tx, id string) error {
	var role string
	err := tx.QueryRow(ctx, `SELECT role FROM accounts WHERE id = $1::uuid FOR SHARE`, id).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && role != auth.RoleDriver) {
		return apikit.Invalid(detail("driverId", "NOT_A_DRIVER", "Choose one of the drivers."))
	}
	return err
}

// insertSQL allocates the code in the same statement that stores the order;
// the caller holds codeLock, so two inserts never read the same highest code.
const insertSQL = `INSERT INTO orders (code, customer, address, driver_id, due_by, date, status, items, notes)
SELECT '#' || (COALESCE(max(substring(code from 2)::bigint), 1000) + 1),
	$1::text, $2::text, $3::text::uuid, $4::text::time, $5::text::date, $6::text, $7::text, $8::text
FROM orders WHERE code ~ '^#[0-9]{1,10}$'
RETURNING id::text`

// create is POST /v1/orders.
func (s *Service) create(w http.ResponseWriter, r *http.Request) {
	raw, e := readObject(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	d, bad := apply(draft{}, raw, true)
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), listBudget)
	defer cancel()
	o, err := s.insert(ctx, d)
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	w.Header().Set("Location", "/v1/orders/"+o.ID)
	apikit.JSON(w, http.StatusCreated, o)
}

func (s *Service) insert(ctx context.Context, d draft) (Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, codeLock); err != nil {
		return Order{}, err
	}
	if d.driverID != nil {
		if err := requireDriver(ctx, tx, *d.driverID); err != nil {
			return Order{}, err
		}
	}
	var id string
	err = tx.QueryRow(ctx, insertSQL, d.customer, d.address, d.driverID, d.dueBy, d.date,
		statusFor(d.driverID), d.items, d.notes).Scan(&id)
	if err != nil {
		return Order{}, err
	}
	o, err := s.readOne(ctx, tx, id, nil)
	if err != nil {
		return Order{}, err
	}
	return o, tx.Commit(ctx)
}

// lockSQL reads the order and holds its row until the transaction ends.
const lockSQL = `SELECT ` + Columns + ` FROM ` + From + ` WHERE o.id = $1::uuid FOR UPDATE OF o`

const updateSQL = `UPDATE orders SET code = $2::text, customer = $3::text, address = $4::text,
	driver_id = $5::text::uuid, due_by = $6::text::time, date = $7::text::date, status = $8::text,
	items = $9::text, notes = $10::text WHERE id = $1::uuid`

// update is PUT /v1/orders/{id}.
func (s *Service) update(w http.ResponseWriter, r *http.Request) {
	raw, e := readObject(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	id := r.PathValue("id")
	if !uuidForm.MatchString(id) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), listBudget)
	defer cancel()
	o, err := s.change(ctx, id, raw)
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, o)
}

func (s *Service) change(ctx context.Context, id string, raw map[string]json.RawMessage) (Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, ok := raw["code"]; ok {
		if _, err := tx.Exec(ctx, codeLock); err != nil {
			return Order{}, err
		}
	}
	cur, err := scanRow(tx.QueryRow(ctx, lockSQL, id))
	if err != nil {
		return Order{}, err
	}
	base := draftOf(cur)
	next, bad := apply(base, raw, false)
	if len(bad) > 0 {
		return Order{}, apikit.Invalid(bad...)
	}
	moved := !samePtr(next.driverID, cur.DriverID)
	if moved && next.driverID != nil {
		if err := requireDriver(ctx, tx, *next.driverID); err != nil {
			return Order{}, err
		}
	}
	if moved && cur.Status == StatusDelivered {
		return Order{}, apikit.E(http.StatusConflict, apikit.CodeConflict, DeliveredLockedMessage,
			detail("driverId", "DELIVERED_LOCKED", DeliveredLockedMessage))
	}
	if !next.same(base) {
		status := statusFor(next.driverID)
		if cur.Status == StatusDelivered {
			status = StatusDelivered
		}
		_, err := tx.Exec(ctx, updateSQL, id, next.code, next.customer, next.address, next.driverID,
			next.dueBy, next.date, status, next.items, next.notes)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_orders_code" {
			return Order{}, apikit.Invalid(detail("code", "ALREADY_USED", "Another order already has this number."))
		}
		if err != nil {
			return Order{}, err
		}
	}
	o, err := s.readOne(ctx, tx, id, nil)
	if err != nil {
		return Order{}, err
	}
	return o, tx.Commit(ctx)
}
