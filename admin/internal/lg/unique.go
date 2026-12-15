package lg

import (
	"errors"
	"strings"

	"go.laravel.com/db"
)

// IsUniqueViolation reports whether a write broke a unique index, on any of
// the drivers.
func IsUniqueViolation(err error) bool { return db.IsUniqueViolation(err) }

// IsForeignKeyViolation reports whether a write broke a foreign key, on any
// of the drivers. Laravel for Go v0.3 does not classify SQLite's error for a
// RESTRICT key (code 1811), so that one is told by its text.
func IsForeignKeyViolation(err error) bool {
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return true
	}
	q, ok := errors.AsType[*db.QueryError](err)
	return ok && strings.Contains(q.Err.Error(), "FOREIGN KEY constraint failed")
}
