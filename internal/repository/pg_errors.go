package repository

import (
	"github.com/jackc/pgx/v5/pgconn"
)

// isUniqueViolation checks if an error is a PostgreSQL unique constraint violation.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if pErr, ok := err.(*pgconn.PgError); ok {
		pgErr = pErr
	}
	return pgErr != nil && pgErr.Code == "23505"
}

// isForeignKeyViolation checks if an error is a PostgreSQL foreign key violation.
func isForeignKeyViolation(err error) bool {
	if pErr, ok := err.(*pgconn.PgError); ok {
		return pErr.Code == "23503"
	}
	return false
}
