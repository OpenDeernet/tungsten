package admin

import (
	"context"
	"encoding/json"
	"log/slog"
)

// readStored reads a JSON value the panel stored itself. One that does not
// parse, written by hand or cut short, comes back empty, so the page still
// opens and the user can save it anew; the log says which it was.
func readStored[T any](ctx context.Context, raw, what string, id any) T {
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		slog.WarnContext(ctx, "admin: a stored value does not parse and is read as empty", "what", what, "id", id, "error", err)
		var empty T
		return empty
	}
	return v
}
