package admin

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/crypt"
	"go.laravel.com/web"
)

// A browser that signed in with an account's right password keeps a note
// of it: an encrypted cookie with a hash of the email. When the account's
// own count of wrong passwords is full (which anyone can fill, from any
// address, to keep the owner out), a browser with that note may still try:
// the owner signs in from their usual browser while the attacker stays
// throttled. The per-address counts still apply to it.
const (
	deviceCookie = "admin_device"
	deviceFor    = 180 * 24 * time.Hour
	// deviceMax caps how many accounts one browser remembers.
	deviceMax = 5
)

// deviceKey is how a browser remembers an account: a hash, so the cookie
// does not carry the email even to someone who decrypts it.
func deviceKey(email string) string {
	sum := sha256.Sum256([]byte("admin-device:" + strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:16])
}

// knownDevices are the accounts r's browser has signed in as.
func knownDevices(r *web.Request) []string {
	c, err := r.Cookie(deviceCookie)
	if err != nil || c.Value == "" {
		return nil
	}
	keys, err := crypt.Decrypt[[]string](r, c.Value)
	if err != nil {
		return nil
	}
	return keys
}

// knownDevice reports whether r's browser has signed in as email before.
func knownDevice(r *web.Request, email string) bool {
	return slices.Contains(knownDevices(r), deviceKey(email))
}

// rememberDevice adds email to the browser's note, the latest first.
func (p *Panel) rememberDevice(r *web.Request, res *web.Response, email string) *web.Response {
	key := deviceKey(email)
	keys := slices.DeleteFunc(knownDevices(r), func(k string) bool { return k == key })
	keys = append([]string{key}, keys...)
	if len(keys) > deviceMax {
		keys = keys[:deviceMax]
	}
	value, err := crypt.Encrypt(r, keys)
	if err != nil {
		// Without the note the owner is only as throttled as anyone.
		return res
	}
	c := cookie.New(deviceCookie, value, deviceFor)
	c.Path = p.cfg.Path
	c.SameSite = http.SameSiteLaxMode
	return res.WithCookie(c)
}
