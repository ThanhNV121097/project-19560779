package demo

import (
	"log/slog"
	"maps"
	"mime"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
)

// Mount registers the three admin endpoints. guard is the manager-only
// middleware (401 without a session, 403 for a driver): the handlers never
// read the role themselves.
func Mount(mux *http.ServeMux, pool *pgxpool.Pool, guard func(http.Handler) http.Handler) {
	s := &server{pool: pool}
	mux.Handle("GET /v1/admin/demo", guard(http.HandlerFunc(s.counts)))
	mux.Handle("POST /v1/admin/demo/clear", guard(http.HandlerFunc(s.clear)))
	mux.Handle("POST /v1/admin/demo/load", guard(http.HandlerFunc(s.load)))
}

type server struct{ pool *pgxpool.Pool }

func malformed(message, field, code string) *apikit.Error {
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, message, apikit.Detail{Field: field, Code: code})
}

// noParameters refuses any query parameter: the contract defines none.
func noParameters(r *http.Request) *apikit.Error {
	names := slices.Sorted(maps.Keys(r.URL.Query()))
	if len(names) == 0 {
		return nil
	}
	return malformed("This endpoint takes no query parameters.", names[0], "UNKNOWN_PARAMETER")
}

func hasBody(r *http.Request) bool {
	return r.Body != nil && r.Body != http.NoBody && r.ContentLength != 0
}

func (s *server) counts(w http.ResponseWriter, r *http.Request) {
	if e := noParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	c, err := Count(r.Context(), s.pool)
	s.answer(w, r, c, err)
}

func (s *server) load(w http.ResponseWriter, r *http.Request) {
	if e := noParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if hasBody(r) {
		// An unknown field is named by Decode; an empty object is still a body.
		var none struct{}
		e := apikit.Decode(w, r, &none)
		if e == nil {
			e = apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "This request takes no body.")
		}
		apikit.Write(w, r, e)
		return
	}
	c, err := Load(r.Context(), s.pool)
	s.answer(w, r, c, err)
}

func (s *server) clear(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Confirm string `json:"confirm"`
	}
	// An empty body is read as {} so it answers 422 and not 400.
	if hasBody(r) {
		if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
			apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request body must be JSON."))
			return
		}
		if e := apikit.Decode(w, r, &body); e != nil {
			apikit.Write(w, r, e)
			return
		}
	}
	if body.Confirm != "CLEAR" {
		apikit.Write(w, r, apikit.Invalid(apikit.Detail{
			Field: "confirm", Code: "INVALID_VALUE", Message: "Type CLEAR to confirm.",
		}))
		return
	}
	c, err := Clear(r.Context(), s.pool)
	if err == nil {
		slog.Info("demo data cleared", "accounts", c.Accounts, "orders", c.Orders,
			"request_id", r.Header.Get(apikit.RequestIDHeader))
	}
	s.answer(w, r, c, err)
}

func (s *server) answer(w http.ResponseWriter, r *http.Request, c Counts, err error) {
	if err != nil {
		slog.Error("demo data", "error", err, "request_id", r.Header.Get(apikit.RequestIDHeader))
		apikit.Fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, c)
}
