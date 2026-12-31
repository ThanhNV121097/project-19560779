package orders

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/collections"
)

// spec is what the order list accepts (services §3.12).
var spec = collections.Spec{
	Search: []string{"code", "customer", "address", "items", "notes"},
	Sort:   []string{"code", "customer", "address", "driverId", "dueBy", "status", "date", "updated_at"},
	Filters: map[string][]string{
		"status":      {StatusWaiting, StatusAssigned, StatusDelivered},
		"late":        {"overdue", "ok"},
		"driverId":    nil,
		"date":        nil,
		"date_from":   nil,
		"date_to":     nil,
		"deliveredOn": nil,
		"code":        nil,
		"customer":    nil,
		"address":     nil,
		"items":       nil,
		"notes":       nil,
		"dueBy":       nil,
	},
}

var (
	uuidForm = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	timeForm = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

// filter is a list request that passed spec and the checks spec cannot make.
type filter struct {
	collections.Query
	deliveredFrom, deliveredTo *time.Time
	// paged is whether the request carried page and limit (the export's "these N").
	paged bool
}

func isDay(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && t.Format(time.DateOnly) == s
}

func invalidFilter(field, message string) apikit.Detail {
	return apikit.Detail{Field: field, Code: "INVALID_VALUE", Message: message}
}

// parseFilter reads the list's query string.
func parseFilter(values url.Values) (filter, *apikit.Error) {
	q, e := collections.Parse(values, spec)
	if e != nil {
		return filter{}, e
	}
	f := filter{Query: q, paged: values.Has("page") && values.Has("limit")}
	var bad []apikit.Detail
	for _, name := range []string{"date", "date_from", "date_to", "deliveredOn"} {
		for _, v := range q.Filters[name] {
			if !isDay(v) {
				bad = append(bad, invalidFilter(name, name+" must be a date such as 2026-12-31."))
				break
			}
		}
	}
	for _, v := range q.Filters["driverId"] {
		if !uuidForm.MatchString(v) {
			bad = append(bad, invalidFilter("driverId", "driverId must be an account id."))
			break
		}
	}
	for _, v := range q.Filters["dueBy"] {
		if !timeForm.MatchString(v) {
			bad = append(bad, invalidFilter("dueBy", "dueBy must be a time such as 14:30."))
			break
		}
	}
	if len(bad) > 0 {
		return filter{}, apikit.Invalid(bad...)
	}
	if day := q.Filters["deliveredOn"]; len(day) > 0 {
		from, to := dayRange(day[len(day)-1])
		f.deliveredFrom, f.deliveredTo = &from, &to
	}
	return f, nil
}

// dayRange is the business day as [start, next start), cut in the business's
// zone with calendar arithmetic, never +24h.
func dayRange(day string) (time.Time, time.Time) {
	t, _ := time.Parse(time.DateOnly, day)
	zone := bizclock.Zone()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, zone),
		time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, zone)
}

// texts is a slice that is never nil: a nil slice is NULL to the driver, and
// cardinality(NULL) matches nothing.
func texts(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// lastOf is the last value of a filter that takes one, or nil.
func lastOf(v []string) *string {
	if len(v) == 0 {
		return nil
	}
	return &v[len(v)-1]
}

// args are the 25 values whereSQL numbers: every placeholder is always
// supplied, and an unset filter is an empty list, '' or NULL that matches all.
func (f filter) args(m Moment) []any {
	return []any{
		f.Q, "%" + escapeLike(f.Q) + "%",
		f.Searches("code"), f.Searches("customer"), f.Searches("address"), f.Searches("items"), f.Searches("notes"),
		texts(f.Filters["status"]), texts(f.Filters["driverId"]),
		strings.Join(f.Filters["late"], ""),
		texts(f.Filters["date"]), lastOf(f.Filters["date_from"]), lastOf(f.Filters["date_to"]),
		f.deliveredFrom, f.deliveredTo,
		texts(f.Filters["code"]), texts(f.Filters["customer"]), texts(f.Filters["address"]),
		texts(f.Filters["items"]), texts(f.Filters["notes"]), texts(f.Filters["dueBy"]),
		m.Today, m.NowMin, m.Rules.GraceMinutes, m.Rules.CutoffMin,
	}
}

// ERD §2.1. $1 q, $2 its LIKE pattern, $3-$7 which of code, customer, address,
// items, notes q is matched against, $8 statuses, $9 driver ids, $10 late,
// $11 dates, $12 and $13 the date range, $14 and $15 the delivery moment range,
// $16-$21 exact values of code, customer, address, items, notes, dueBy,
// $22 today, $23 the minute of the day, $24 grace, $25 cut-off minute.
const whereSQL = ` WHERE ($1::text = '' OR (
	($3::bool AND unaccent(o.code) ILIKE unaccent($2::text) ESCAPE '\')
	OR ($4::bool AND unaccent(o.customer) ILIKE unaccent($2::text) ESCAPE '\')
	OR ($5::bool AND unaccent(o.address) ILIKE unaccent($2::text) ESCAPE '\')
	OR ($6::bool AND unaccent(o.items) ILIKE unaccent($2::text) ESCAPE '\')
	OR ($7::bool AND unaccent(o.notes) ILIKE unaccent($2::text) ESCAPE '\')))
	AND (cardinality($8::text[]) = 0 OR o.status = ANY($8::text[]))
	AND (cardinality($9::text[]) = 0 OR o.driver_id = ANY($9::text[]::uuid[]))
	AND ($10::text = '' OR ($10::text = 'overdue') = (
		(o.status <> 'delivered' AND is_open_late(o.date, o.due_by, $22::text::date, $23::int, $24::int, $25::int))
		OR (o.status = 'delivered' AND o.delivered_late)))
	AND (cardinality($11::text[]) = 0 OR o.date = ANY($11::text[]::date[]))
	AND ($12::text IS NULL OR o.date >= $12::text::date)
	AND ($13::text IS NULL OR o.date <= $13::text::date)
	AND ($14::timestamptz IS NULL OR (o.delivered_at >= $14::timestamptz AND o.delivered_at < $15::timestamptz))
	AND (cardinality($16::text[]) = 0 OR o.code = ANY($16::text[]))
	AND (cardinality($17::text[]) = 0 OR o.customer = ANY($17::text[]))
	AND (cardinality($18::text[]) = 0 OR o.address = ANY($18::text[]))
	AND (cardinality($19::text[]) = 0 OR o.items = ANY($19::text[]))
	AND (cardinality($20::text[]) = 0 OR o.notes = ANY($20::text[]))
	AND (cardinality($21::text[]) = 0 OR to_char(o.due_by, 'HH24:MI') = ANY($21::text[]))`

const (
	countSQL = `SELECT count(*) FROM orders o` + whereSQL
	// $26 limit (NULL: every row), $27 offset.
	pageSQL = ` LIMIT $26 OFFSET $27`
	head    = `SELECT ` + Columns + ` FROM ` + From + whereSQL + ` ORDER BY `

	ordCode         = `CASE WHEN o.code ~ '^#[0-9]{1,10}$' THEN substring(o.code from 2)::bigint END NULLS LAST, o.code, o.id`
	ordCodeDesc     = `CASE WHEN o.code ~ '^#[0-9]{1,10}$' THEN substring(o.code from 2)::bigint END DESC NULLS LAST, o.code DESC, o.id`
	ordCustomer     = `lower(unaccent(o.customer)), o.customer, o.id`
	ordCustomerDesc = `lower(unaccent(o.customer)) DESC, o.customer DESC, o.id`
	ordAddress      = `lower(unaccent(o.address)), o.address, o.id`
	ordAddressDesc  = `lower(unaccent(o.address)) DESC, o.address DESC, o.id`
	ordDriver       = `lower(unaccent(a.name)) NULLS LAST, o.id`
	ordDriverDesc   = `lower(unaccent(a.name)) DESC NULLS LAST, o.id`
	ordDueBy        = `o.due_by NULLS LAST, o.id`
	ordDueByDesc    = `o.due_by DESC NULLS LAST, o.id`
	ordStatus       = `CASE o.status WHEN 'waiting' THEN 1 WHEN 'assigned' THEN 2 ELSE 3 END, o.id`
	ordStatusDesc   = `CASE o.status WHEN 'waiting' THEN 1 WHEN 'assigned' THEN 2 ELSE 3 END DESC, o.id`
	ordDate         = `o.date, o.position`
	ordDateDesc     = `o.date DESC, o.position DESC`
	ordUpdated      = `o.updated_at, o.id`
	ordUpdatedDesc  = `o.updated_at DESC, o.id`
	ordDefault      = `o.position, o.id`
)

// listSQL holds every ordering a list can have, each a whole constant: the
// column and direction come from the request's whitelist, never into the SQL.
var listSQL = map[string]string{
	"":            head + ordDefault + pageSQL,
	"code":        head + ordCode + pageSQL,
	"-code":       head + ordCodeDesc + pageSQL,
	"customer":    head + ordCustomer + pageSQL,
	"-customer":   head + ordCustomerDesc + pageSQL,
	"address":     head + ordAddress + pageSQL,
	"-address":    head + ordAddressDesc + pageSQL,
	"driverId":    head + ordDriver + pageSQL,
	"-driverId":   head + ordDriverDesc + pageSQL,
	"dueBy":       head + ordDueBy + pageSQL,
	"-dueBy":      head + ordDueByDesc + pageSQL,
	"status":      head + ordStatus + pageSQL,
	"-status":     head + ordStatusDesc + pageSQL,
	"date":        head + ordDate + pageSQL,
	"-date":       head + ordDateDesc + pageSQL,
	"updated_at":  head + ordUpdated + pageSQL,
	"-updated_at": head + ordUpdatedDesc + pageSQL,
}

func (f filter) sortKey() string {
	if f.Sort != "" && f.Desc {
		return "-" + f.Sort
	}
	return f.Sort
}

// noParameters refuses a query string on an endpoint that defines none.
func noParameters(r *http.Request) *apikit.Error {
	for name := range r.URL.Query() {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "This endpoint takes no query parameters.",
			apikit.Detail{Field: name, Code: "UNKNOWN_PARAMETER", Message: "This endpoint does not take " + name + "."})
	}
	return nil
}
