package lg

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// ErrNoAuth says what an app without an authentication guard on its web
// routes must add for the panel to sign anyone in.
var ErrNoAuth = errors.New("admin: the panel needs a signed-in user: append auth.Session[models.User]{} to the web middleware group in bootstrap/app.go, after StartSession")

// HasAuth reports whether r carries an authentication guard. Laravel for
// Go offers no question for it that does not panic, so this one asks and
// turns the panic into false, in this one place.
func HasAuth(r *web.Request) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	auth.Check(r)
	return true
}
