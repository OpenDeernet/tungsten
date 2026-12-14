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

// Attempt checks email and password against the app's users and signs the
// user in: an *web.InputError when they do not match.
func Attempt(r *web.Request, email, password string, remember bool) error {
	return auth.Attempt(r, email, password, remember)
}

// Login signs user in without a password, once another proof was given.
func Login[U auth.Authenticatable](r *web.Request, user *U, remember bool) error {
	return auth.Login(r, user, remember)
}

// Logout signs the user out and renews the session.
func Logout(r *web.Request) error { return auth.Logout(r) }

// UpdatePassword stores a new password for the signed-in user. This
// browser stays signed in; every other session and remember-me cookie of
// the user stops working.
func UpdatePassword(r *web.Request, password string) error { return auth.UpdatePassword(r, password) }

// CheckPassword reports whether password is the signed-in user's.
func CheckPassword(r *web.Request, password string) bool { return auth.CheckPassword(r, password) }
