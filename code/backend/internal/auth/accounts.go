package auth

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/collections"
)

// Account is a person as the Team page sees them. It has no field for the
// password or its hash.
type Account struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	UpdatedAt time.Time `json:"updated_at"`
}

var accountsSpec = collections.Spec{
	Search:  []string{"name", "email"},
	Sort:    []string{"name", "email", "role", "updated_at"},
	Filters: map[string][]string{"role": {RoleManager, RoleDriver}},
}

var uuidForm = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const accountCols = `id::text, name, email, role, updated_at`

// ERD Q7. $1 the text, $2 its LIKE pattern, $3/$4 whether name/email are
// searched, $5 the roles ($5 empty: any), $6 the one account a driver may see.
const accountWhere = ` WHERE ($1::text = '' OR
	($3::bool AND unaccent(name) ILIKE unaccent($2::text) ESCAPE '\') OR
	($4::bool AND unaccent(email) ILIKE unaccent($2::text) ESCAPE '\'))
	AND (cardinality($5::text[]) = 0 OR role = ANY($5::text[]))
	AND ($6::uuid IS NULL OR id = $6::uuid)`

const (
	listHead  = `SELECT ` + accountCols + ` FROM accounts` + accountWhere
	listPage  = ` LIMIT $7 OFFSET $8`
	countSQL  = `SELECT count(*) FROM accounts` + accountWhere
	selectOne = `SELECT ` + accountCols + ` FROM accounts WHERE id = $1::uuid`
)

// listSQL holds every ordering a list can have, each a whole constant: the
// column and direction come from the request's whitelist, never into the SQL.
var listSQL = map[string]string{
	"":            listHead + ` ORDER BY position, id` + listPage,
	"name":        listHead + ` ORDER BY name, id` + listPage,
	"-name":       listHead + ` ORDER BY name DESC, id` + listPage,
	"email":       listHead + ` ORDER BY email, id` + listPage,
	"-email":      listHead + ` ORDER BY email DESC, id` + listPage,
	"role":        listHead + ` ORDER BY role, id` + listPage,
	"-role":       listHead + ` ORDER BY role DESC, id` + listPage,
	"updated_at":  listHead + ` ORDER BY updated_at, id` + listPage,
	"-updated_at": listHead + ` ORDER BY updated_at DESC, id` + listPage,
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func scanAccount(row pgx.Row) (Account, error) {
	var a Account
	err := row.Scan(&a.ID, &a.Name, &a.Email, &a.Role, &a.UpdatedAt)
	return a, err
}

// listAccounts is GET /v1/accounts. A driver's scope is their own account
// whatever the parameters say.
func (s *Service) listAccounts(w http.ResponseWriter, r *http.Request) {
	p, _ := From(r.Context())
	q, e := collections.Parse(r.URL.Query(), accountsSpec)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	items, total, err := s.list(r.Context(), q, p)
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, collections.NewPage(items, total, q))
}

func (s *Service) list(ctx context.Context, q collections.Query, p Principal) ([]Account, int, error) {
	var scope any
	if p.Role != RoleManager {
		scope = p.ID
	}
	roles := q.Filters["role"]
	if roles == nil {
		roles = []string{} // a nil slice is NULL to the driver, and cardinality(NULL) matches nothing
	}
	args := []any{q.Q, "%" + escapeLike(q.Q) + "%", q.Searches("name"), q.Searches("email"), roles, scope}
	var total int
	if err := s.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	key := q.Sort
	if q.Desc {
		key = "-" + key
	}
	rows, err := s.pool.Query(ctx, listSQL[key], append(args, q.Limit, q.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, rows.Err()
}

// getAccount is GET /v1/accounts/{id}. Another person's id is 404 for a
// driver, as is an id that cannot exist, so existence is never revealed.
func (s *Service) getAccount(w http.ResponseWriter, r *http.Request) {
	p, _ := From(r.Context())
	id := r.PathValue("id")
	if !uuidForm.MatchString(id) || (p.Role != RoleManager && !strings.EqualFold(id, p.ID)) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	a, err := scanAccount(s.pool.QueryRow(r.Context(), selectOne, id))
	if errors.Is(err, pgx.ErrNoRows) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, a)
}

// patch is what a PUT changes; nil is "unchanged".
type patch struct{ name, email, role *string }

// readPatch reads the body of a PUT as an object, key by key: a key outside
// the schema is 422 UNKNOWN_FIELD naming it (the contract's collection-write
// exception), not 400.
func readPatch(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, *apikit.Error) {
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

func parsePatch(raw map[string]json.RawMessage) (patch, []apikit.Detail) {
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var p patch
	var bad []apikit.Detail
	for _, k := range keys {
		var text string
		isText := json.Unmarshal(raw[k], &text) == nil && string(raw[k]) != "null"
		switch k {
		case "id", "updated_at": // read-only echoes of a record the client read
		case "name", "email", "role":
			if !isText {
				bad = append(bad, apikit.Detail{Field: k, Code: "INVALID_TYPE", Message: k + " must be text."})
				continue
			}
			bad = append(bad, applyField(&p, k, text)...)
		default:
			bad = append(bad, apikit.Detail{Field: k, Code: "UNKNOWN_FIELD", Message: k + " is not a field of an account."})
		}
	}
	return p, bad
}

func applyField(p *patch, key, text string) []apikit.Detail {
	var d *apikit.Detail
	switch key {
	case "name":
		var v string
		if v, d = checkName(text); d == nil {
			p.name = &v
		}
	case "email":
		var v string
		if v, d = checkEmail(text); d == nil {
			p.email = &v
		}
	case "role":
		if text != RoleManager && text != RoleDriver {
			d = &apikit.Detail{Field: "role", Code: "INVALID_VALUE", Message: "Role is manager or driver."}
		} else {
			p.role = &text
		}
	}
	if d != nil {
		return []apikit.Detail{*d}
	}
	return nil
}

// otherManager is whether a manager who can sign in exists besides id.
func otherManager(ctx context.Context, db execer, id string) (bool, error) {
	var other bool
	err := db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'manager' AND password_hash IS NOT NULL AND id <> $1::uuid)`, id,
	).Scan(&other)
	return other, err
}

// target is the account a manager's change is about, locked for the rest of
// the transaction.
type target struct {
	Account
	signable bool
}

func lockTarget(ctx context.Context, tx pgx.Tx, id string) (target, error) {
	var t target
	err := tx.QueryRow(ctx,
		`SELECT `+accountCols+`, password_hash IS NOT NULL FROM accounts WHERE id = $1::uuid FOR UPDATE`, id,
	).Scan(&t.ID, &t.Name, &t.Email, &t.Role, &t.UpdatedAt, &t.signable)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, apikit.NotFound()
	}
	return t, err
}

// updateAccount is PUT /v1/accounts/{id}: the manager changes a name, an email
// or a role. A missing account is 404 before the body is judged.
func (s *Service) updateAccount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidForm.MatchString(id) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	raw, e := readPatch(w, r)
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	a, err := s.change(r.Context(), id, raw)
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, a)
}

func (s *Service) change(ctx context.Context, id string, raw map[string]json.RawMessage) (Account, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Account{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockRoles(ctx, tx); err != nil {
		return Account{}, err
	}
	cur, err := lockTarget(ctx, tx, id)
	if err != nil {
		return Account{}, err
	}
	p, bad := parsePatch(raw)
	if len(bad) > 0 {
		return Account{}, apikit.Invalid(bad...)
	}
	next := cur.Account
	if p.name != nil {
		next.Name = *p.name
	}
	if p.email != nil {
		next.Email = *p.email
	}
	if p.role != nil {
		next.Role = *p.role
	}
	if next == cur.Account {
		return cur.Account, nil
	}
	if cur.signable && cur.Role == RoleManager && next.Role != RoleManager {
		other, err := otherManager(ctx, tx, id)
		if err != nil {
			return Account{}, err
		}
		if !other {
			return Account{}, conflict("LAST_MANAGER", "At least one manager must be able to sign in.", "role")
		}
	}
	taken := apikit.Invalid(apikit.Detail{Field: "email", Code: "ALREADY_USED", Message: "That email already has an account."})
	if next.Email != cur.Email {
		var used bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM accounts WHERE email = $1 AND id <> $2::uuid)`, next.Email, id).Scan(&used); err != nil {
			return Account{}, err
		}
		if used {
			return Account{}, taken
		}
	}
	saved, err := scanAccount(tx.QueryRow(ctx,
		`UPDATE accounts SET name = $2, email = $3, role = $4 WHERE id = $1::uuid RETURNING `+accountCols,
		id, next.Name, next.Email, next.Role))
	if isUnique(err, "uq_accounts_email") {
		return Account{}, taken
	}
	if err != nil {
		return Account{}, err
	}
	return saved, tx.Commit(ctx)
}

// deleteAccount is DELETE /v1/accounts/{id}. The refusals are checked in the
// contract's order: your own account, the last manager, an account with orders.
func (s *Service) deleteAccount(w http.ResponseWriter, r *http.Request) {
	p, _ := From(r.Context())
	id := r.PathValue("id")
	if !uuidForm.MatchString(id) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	if err := s.remove(r.Context(), id, p.ID); err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) remove(ctx context.Context, id, caller string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockRoles(ctx, tx); err != nil {
		return err
	}
	cur, err := lockTarget(ctx, tx, id)
	if err != nil {
		return err
	}
	if strings.EqualFold(id, caller) {
		return conflict("SELF_DELETE", "You cannot delete your own account.", "")
	}
	if cur.signable && cur.Role == RoleManager {
		other, err := otherManager(ctx, tx, id)
		if err != nil {
			return err
		}
		if !other {
			return conflict("LAST_MANAGER", "At least one manager must be able to sign in.", "")
		}
	}
	hasOrders := conflict("HAS_ORDERS", "This account has orders, so it cannot be deleted. Reassign its orders first.", "")
	var owns bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orders WHERE driver_id = $1::uuid)`, id).Scan(&owns); err != nil {
		return err
	}
	if owns {
		return hasOrders
	}
	if _, err := tx.Exec(ctx, `DELETE FROM accounts WHERE id = $1::uuid`, id); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23503" {
			return hasOrders
		}
		return err
	}
	return tx.Commit(ctx)
}
