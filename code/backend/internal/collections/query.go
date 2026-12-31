// Package collections is the transport every record list shares: the query
// string of a paged list (page, limit, q, search, filters, sort) read and
// checked once, and the {items,total,page,limit} envelope it answers in. It
// holds no SQL: the package that owns a table runs the query it is given.
package collections

import (
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
)

const (
	// DefaultLimit is the page size when none is asked for.
	DefaultLimit = 20
	// MaxLimit is held whatever is asked: a larger limit is clamped to it.
	MaxLimit = 100
)

// Spec is what one collection's list accepts. Anything else is refused.
type Spec struct {
	// Search names the fields q is matched against; none asked means all.
	Search []string
	// Sort names the fields a list may be ordered by.
	Sort []string
	// Filters maps a filter parameter to the values it takes.
	Filters map[string][]string
}

// Query is a list request that passed Spec.
type Query struct {
	Page, Limit int
	// Q is the trimmed search text; "" means no search.
	Q string
	// Search is the fields Q is matched against (all of Spec.Search by default).
	Search []string
	// Filters holds the values of each filter asked for; an empty value is dropped.
	Filters map[string][]string
	// Sort is the field to order by, "" for the default order.
	Sort string
	Desc bool
}

// Offset is the number of rows before this page.
func (q Query) Offset() int { return (q.Page - 1) * q.Limit }

// Searches reports whether q is matched against field.
func (q Query) Searches(field string) bool {
	for _, f := range q.Search {
		if f == field {
			return true
		}
	}
	return false
}

// Parse reads a list request. A parameter the collection does not define is
// 400 UNKNOWN_PARAMETER; a value that breaks its rule is 422 naming it.
func Parse(values url.Values, spec Spec) (Query, *apikit.Error) {
	q := Query{Page: 1, Limit: DefaultLimit, Search: spec.Search, Filters: map[string][]string{}}
	known := map[string]bool{"page": true, "limit": true, "q": true, "search": true, "sort": true}
	for f := range spec.Filters {
		known[f] = true
	}
	var unknown []string
	for name := range values {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		details := make([]apikit.Detail, len(unknown))
		for i, name := range unknown {
			details[i] = apikit.Detail{Field: name, Code: "UNKNOWN_PARAMETER", Message: "This list does not take " + name + "."}
		}
		return q, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request carries a parameter this API does not take.", details...)
	}

	var bad []apikit.Detail
	if v := values.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			bad = append(bad, apikit.Detail{Field: "page", Code: "OUT_OF_RANGE", Message: "Page is a whole number from 1."})
		} else {
			q.Page = n
		}
	}
	if v := values.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		switch {
		case err != nil || n < 1:
			bad = append(bad, apikit.Detail{Field: "limit", Code: "OUT_OF_RANGE", Message: "Limit is a whole number from 1."})
		case n > MaxLimit:
			q.Limit = MaxLimit
		default:
			q.Limit = n
		}
	}
	q.Q = strings.TrimSpace(values.Get("q"))
	if v := strings.TrimSpace(values.Get("search")); v != "" {
		fields := strings.Split(v, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if ok := within(fields, spec.Search); ok {
			q.Search = fields
		} else {
			bad = append(bad, apikit.Detail{Field: "search", Code: "INVALID_VALUE", Message: "Search names a field this list cannot search."})
		}
	}
	if v := strings.TrimSpace(values.Get("sort")); v != "" {
		field := strings.TrimPrefix(v, "-")
		if !within([]string{field}, spec.Sort) {
			bad = append(bad, apikit.Detail{Field: "sort", Code: "INVALID_VALUE", Message: "Sort names a field this list cannot be ordered by."})
		} else {
			q.Sort, q.Desc = field, strings.HasPrefix(v, "-")
		}
	}
	for _, name := range sortedKeys(spec.Filters) {
		var kept []string
		for _, v := range values[name] {
			if v = strings.TrimSpace(v); v != "" {
				kept = append(kept, v)
			}
		}
		if allowed := spec.Filters[name]; len(allowed) > 0 && !within(kept, allowed) {
			bad = append(bad, apikit.Detail{Field: name, Code: "INVALID_VALUE", Message: "That is not a value " + name + " takes."})
			continue
		}
		if len(kept) > 0 {
			q.Filters[name] = kept
		}
	}
	if len(bad) > 0 {
		return q, apikit.Invalid(bad...)
	}
	return q, nil
}

// within reports whether every value is one of allowed.
func within(values, allowed []string) bool {
	for _, v := range values {
		found := false
		for _, a := range allowed {
			if v == a {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Page is the envelope every list answers in.
type Page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// NewPage wraps items; a nil slice is answered as [] never null.
func NewPage[T any](items []T, total int, q Query) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total, Page: q.Page, Limit: q.Limit}
}
