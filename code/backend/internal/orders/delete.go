package orders

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
)

// DeliveredStaysMessage is what the manager is shown, word for word, when
// they try to delete an order that has been delivered.
const DeliveredStaysMessage = "A delivered order stays in the records."

// remove is DELETE /v1/orders/{id}. The role gate has already run, so the
// answer for a driver never depends on whether the id exists.
func (s *Service) remove(w http.ResponseWriter, r *http.Request) {
	if e := onlyParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if e := noBody(r); e != nil {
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
	if err := s.deleteOpen(ctx, id); err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	w.WriteHeader(http.StatusNoContent)
}

// deleteOpen is one conditional statement: a delivery that commits between the
// manager's press and this delete makes the WHERE match nothing, so a delivered
// order is never lost. The follow-up read only chooses the message.
func (s *Service) deleteOpen(ctx context.Context, id string) error {
	// A second pass only when an undo landed between the delete and the read.
	for range 2 {
		var gone string
		err := s.pool.QueryRow(ctx,
			`DELETE FROM orders WHERE id = $1::uuid AND status <> 'delivered' RETURNING id::text`, id).Scan(&gone)
		if err == nil {
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var status string
		if err := s.pool.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1::uuid`, id).Scan(&status); err != nil {
			return err
		}
		if status == StatusDelivered {
			break
		}
	}
	return apikit.E(http.StatusConflict, apikit.CodeConflict, DeliveredStaysMessage,
		apikit.Detail{Code: "DELIVERED_LOCKED", Message: DeliveredStaysMessage})
}
