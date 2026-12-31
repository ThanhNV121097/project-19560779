package board

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"math"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
)

const (
	maxGrace  = 240
	maxIntake = 80
	ruleID    = "rules"
)

// Rules is the one late rule (services §2.7).
type Rules struct {
	ID           string `json:"id"`
	GraceMinutes int    `json:"graceMinutes"`
	DayCutoff    string `json:"dayCutoff"`
	OrderIntake  string `json:"orderIntake"`
	UpdatedAt    string `json:"updated_at"`
}

// Change is a partial write of the rule: a nil field is left as it is.
type Change struct {
	GraceMinutes *int
	DayCutoff    *string
	OrderIntake  *string
}

var cutoffForm = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// ValidateRules checks a body read as an object, key by key. It lists every
// wrong field, in the order graceMinutes, dayCutoff, orderIntake, then any key
// the contract does not define. `id` and `updated_at` are read-only echoes of
// the record the data layer read: accepted and ignored.
func ValidateRules(body map[string]json.RawMessage) (Change, []apikit.Detail) {
	var c Change
	var bad []apikit.Detail
	if raw, ok := body["graceMinutes"]; ok {
		n, d := graceMinutes(raw)
		if d != nil {
			bad = append(bad, *d)
		} else {
			c.GraceMinutes = &n
		}
	}
	if raw, ok := body["dayCutoff"]; ok {
		s, d := dayCutoff(raw)
		if d != nil {
			bad = append(bad, *d)
		} else {
			c.DayCutoff = &s
		}
	}
	if raw, ok := body["orderIntake"]; ok {
		s, d := orderIntake(raw)
		if d != nil {
			bad = append(bad, *d)
		} else {
			c.OrderIntake = &s
		}
	}
	for _, key := range slices.Sorted(maps.Keys(body)) {
		switch key {
		case "graceMinutes", "dayCutoff", "orderIntake", "id", "updated_at":
		default:
			bad = append(bad, apikit.Detail{Field: key, Code: "UNKNOWN_FIELD", Message: "This field is not part of the late rule."})
		}
	}
	return c, bad
}

func value(raw json.RawMessage) any {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return struct{}{}
	}
	return v
}

func graceMinutes(raw json.RawMessage) (int, *apikit.Detail) {
	const label = "Minutes of grace must be a whole number from 0 to 240."
	detail := func(code string) (int, *apikit.Detail) {
		return 0, &apikit.Detail{Field: "graceMinutes", Code: code, Message: label}
	}
	switch v := value(raw).(type) {
	case nil:
		return 0, &apikit.Detail{Field: "graceMinutes", Code: "REQUIRED", Message: "Minutes of grace is needed."}
	case json.Number:
		f, err := strconv.ParseFloat(v.String(), 64)
		if err != nil || math.IsInf(f, 0) {
			return detail("OUT_OF_RANGE")
		}
		if f != math.Trunc(f) {
			return detail("NOT_A_WHOLE_NUMBER")
		}
		if f < 0 || f > maxGrace {
			return detail("OUT_OF_RANGE")
		}
		return int(f), nil
	default:
		return detail("INVALID_TYPE")
	}
}

func dayCutoff(raw json.RawMessage) (string, *apikit.Detail) {
	switch v := value(raw).(type) {
	case nil:
		return "", &apikit.Detail{Field: "dayCutoff", Code: "REQUIRED", Message: "Cut-off is needed."}
	case string:
		if v == "" {
			return "", &apikit.Detail{Field: "dayCutoff", Code: "REQUIRED", Message: "Cut-off is needed."}
		}
		if !cutoffForm.MatchString(v) {
			return "", &apikit.Detail{Field: "dayCutoff", Code: "INVALID_FORMAT", Message: "Cut-off must be a time such as 18:00."}
		}
		return v, nil
	default:
		return "", &apikit.Detail{Field: "dayCutoff", Code: "INVALID_TYPE", Message: "Cut-off must be a time such as 18:00."}
	}
}

func orderIntake(raw json.RawMessage) (string, *apikit.Detail) {
	s, ok := value(raw).(string)
	if !ok {
		return "", &apikit.Detail{Field: "orderIntake", Code: "INVALID_TYPE", Message: "Where orders come from must be text."}
	}
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxIntake {
		return "", &apikit.Detail{Field: "orderIntake", Code: "TOO_LONG", Message: "Where orders come from is at most 80 characters."}
	}
	return s, nil
}

const selectRules = `SELECT id, grace_minutes, to_char(day_cutoff, 'HH24:MI'), order_intake, updated_at FROM settings WHERE id = 'rules'`

func (s *server) readRules(r *http.Request) (Rules, error) {
	var v Rules
	var updated time.Time
	err := s.pool.QueryRow(r.Context(), selectRules).Scan(&v.ID, &v.GraceMinutes, &v.DayCutoff, &v.OrderIntake, &updated)
	v.UpdatedAt = updated.UTC().Format("2006-01-02T15:04:05-07:00")
	return v, err
}

// onlyParams refuses a query parameter the endpoint does not define.
func onlyParams(r *http.Request, allowed ...string) *apikit.Error {
	for _, name := range slices.Sorted(maps.Keys(r.URL.Query())) {
		if !slices.Contains(allowed, name) {
			return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request carries a parameter this API does not take.",
				apikit.Detail{Field: name, Code: "UNKNOWN_PARAMETER"})
		}
	}
	return nil
}

func (s *server) listRules(w http.ResponseWriter, r *http.Request) {
	if e := onlyParams(r, "page", "limit"); e != nil {
		apikit.Write(w, r, e)
		return
	}
	v, err := s.readRules(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, map[string]any{"items": []Rules{v}, "total": 1, "page": 1, "limit": 20})
}

func (s *server) getRules(w http.ResponseWriter, r *http.Request) {
	if e := onlyParams(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if r.PathValue("id") != ruleID {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	v, err := s.readRules(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, v)
}

func malformed(message string) *apikit.Error {
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, message)
}

// readObject reads the body as one JSON object.
func readObject(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, *apikit.Error) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return nil, malformed("The request must be JSON (Content-Type: application/json).")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, apikit.MaxBody))
	var body map[string]json.RawMessage
	if err := dec.Decode(&body); err != nil {
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			return nil, malformed("The request body is too large.")
		case errors.Is(err, io.EOF):
			return nil, malformed("The request body is empty.")
		}
		return nil, malformed("The request body must be a JSON object.")
	}
	if body == nil || dec.More() {
		return nil, malformed("The request body must be one JSON object.")
	}
	return body, nil
}

func (s *server) putRules(w http.ResponseWriter, r *http.Request) {
	body, e := readObject(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	if r.PathValue("id") != ruleID {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	change, bad := ValidateRules(body)
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	// A nil parameter keeps the column as it is. One statement, no cache: the
	// next read of any order, the board or the report uses the new rule.
	var v Rules
	var updated time.Time
	err := s.pool.QueryRow(r.Context(), `
		UPDATE settings
		SET grace_minutes = COALESCE($1::integer, grace_minutes),
		    day_cutoff    = COALESCE($2::text::time, day_cutoff),
		    order_intake  = COALESCE($3::text, order_intake)
		WHERE id = 'rules'
		RETURNING id, grace_minutes, to_char(day_cutoff, 'HH24:MI'), order_intake, updated_at`,
		change.GraceMinutes, change.DayCutoff, change.OrderIntake,
	).Scan(&v.ID, &v.GraceMinutes, &v.DayCutoff, &v.OrderIntake, &updated)
	if err != nil {
		fail(w, r, err)
		return
	}
	v.UpdatedAt = updated.UTC().Format("2006-01-02T15:04:05-07:00")
	apikit.JSON(w, http.StatusOK, v)
}

// notAllowed is the answer to creating or deleting the rule; the guard in
// front of it has already turned away a visitor and a driver.
func notAllowed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET, PUT")
	apikit.Write(w, r, apikit.E(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "The late rule is changed, never added or deleted."))
}
