package handler

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type errorResponse struct {
	Error string `json:"error"`
}

// isForeignKeyViolation reports whether err is a Postgres FK-violation
// error (SQLSTATE 23503) — used to turn a raw DB error into a friendly 409
// instead of a generic 500 when deleting a subscription that still has
// delivery history pointing at it.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503"
	}
	return false
}
