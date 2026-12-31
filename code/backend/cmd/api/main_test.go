package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthzFollowsTheDatabase(t *testing.T) {
	cases := []struct {
		name string
		ping error
		want int
	}{
		{"database answers", nil, http.StatusOK},
		{"database does not", errors.New("refused"), http.StatusServiceUnavailable},
	}
	for _, c := range cases {
		h := routes(func(context.Context) error { return c.ping }, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestAnUnknownRouteIsTheJSONNotFound(t *testing.T) {
	h := routes(func(context.Context) error { return nil }, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/nothing", nil))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"NOT_FOUND"`) {
		t.Errorf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestPortFallsBackFromPORTToAPPPORTTo8080(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if got := port(env(map[string]string{"PORT": "9000", "APP_PORT": "9100"})); got != "9000" {
		t.Errorf("PORT: %s", got)
	}
	if got := port(env(map[string]string{"APP_PORT": "9100"})); got != "9100" {
		t.Errorf("APP_PORT: %s", got)
	}
	if got := port(env(nil)); got != "8080" {
		t.Errorf("default: %s", got)
	}
}
