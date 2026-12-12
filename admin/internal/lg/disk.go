package lg

import (
	"context"

	"go.laravel.com/storage"
)

// Disk is the disk named name, or the app's default disk for "": a field
// that names no disk uses the default, and storage.Use("") would panic.
func Disk(ctx context.Context, name string) *storage.Disk {
	if name == "" {
		return storage.From(ctx)
	}
	return storage.Use(name)
}
