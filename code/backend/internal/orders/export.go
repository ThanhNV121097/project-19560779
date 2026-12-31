package orders

import (
	"bufio"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// exportHeader is the first line of the file, in the order of exportLine.
var exportHeader = []string{
	"Order", "Date", "Deliver by", "Customer", "Address", "What is in it", "Driver", "Status", "Late", "Note",
}

var statusLabels = map[string]string{
	StatusWaiting: "No driver", StatusAssigned: "Assigned", StatusDelivered: "Delivered",
}

// csvField quotes a value that holds a comma, a quote or a line break, and
// neutralises one a spreadsheet would run as a formula by a leading apostrophe.
func csvField(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		s = "'" + s
	}
	if strings.ContainsAny(s, ",\"\r\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func csvLine(values []string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = csvField(v)
	}
	return strings.Join(out, ",") + "\r\n"
}

func exportLine(o Order) []string {
	driver, due, late := "", "", "No"
	if o.DriverName != nil {
		driver = *o.DriverName
	}
	if o.DueBy != nil {
		due = *o.DueBy
	}
	if o.Late == "overdue" {
		late = "Yes"
	}
	return []string{o.Code, o.Date, due, o.Customer, o.Address, o.Items, driver, statusLabels[o.Status], late, o.Notes}
}

// pageOrNone refuses page without limit and limit without page.
func pageOrNone(values url.Values) *apikit.Error {
	for _, pair := range [][2]string{{"page", "limit"}, {"limit", "page"}} {
		if values.Has(pair[0]) && !values.Has(pair[1]) {
			return apikit.Invalid(detail(pair[1], "REQUIRED", pair[1]+" is needed when "+pair[0]+" is given."))
		}
	}
	return nil
}

// export is GET /v1/orders/export: the list's rows as a CSV file, with the
// screen's filters and, for "Export these N", its page. Count and rows come
// from one snapshot, so X-Row-Count is the number of data rows.
func (s *Service) export(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	f, e := parseFilter(values)
	if e == nil {
		e = pageOrNone(values)
	}
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), exportBudget)
	defer cancel()
	tx, err := s.readTx(ctx)
	if err != nil {
		fail(w, r, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	m, err := s.moment(ctx, tx)
	if err != nil {
		fail(w, r, err)
		return
	}
	args := f.args(m)
	var total int
	if err := tx.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		fail(w, r, err)
		return
	}
	var limit any
	offset, count := 0, total
	if f.paged {
		limit, offset = f.Limit, f.Offset()
		count = max(0, min(total-offset, f.Limit))
	}
	rows, err := tx.Query(ctx, listSQL[f.sortKey()], append(args, limit, offset)...)
	if err != nil {
		fail(w, r, err)
		return
	}
	defer rows.Close()

	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="orders-`+bizclock.Day(s.clock())+`.csv"`)
	h.Set("X-Row-Count", strconv.Itoa(count))
	h.Set("Cache-Control", "no-store")
	out := bufio.NewWriter(w)
	// Once a byte is out the status cannot change: a failure from here aborts
	// the connection so no truncated file is taken for a whole one.
	abort := func() { panic(http.ErrAbortHandler) }
	if _, err := out.WriteString("\uFEFF" + csvLine(exportHeader)); err != nil {
		abort()
	}
	for rows.Next() {
		row, err := scanRow(rows)
		if err != nil {
			abort()
		}
		if _, err := out.WriteString(csvLine(exportLine(m.View(row)))); err != nil {
			abort()
		}
	}
	if rows.Err() != nil || out.Flush() != nil {
		abort()
	}
}
