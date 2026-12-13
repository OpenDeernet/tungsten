package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/internal/lg"
)

// Heavy reads have a rate of their own: an export may read a million rows,
// an import check five thousand, a dashboard or a page every widget's
// query. Counted per user and address, so one source cannot keep the
// database busy, while people sharing an account (a public demo) do not
// use up each other's.
var (
	exportRate    = lg.PerMinute(10)
	importRate    = lg.PerMinute(10)
	dashboardRate = lg.PerMinute(60)
)

// throttled answers 429, with Retry-After, once one user from one address
// has asked name limit's worth of times; otherwise it runs next. It goes
// inside guard, so a refused or signed-out request counts nothing.
func throttled(name string, limit lg.Limit, next web.Handler) web.Handler {
	return func(r *web.Request) *web.Response {
		if err := lg.Throttle(r, "admin-"+name+":"+auth.ID(r)+"|"+r.IP(), limit); err != nil {
			return web.Fail(err)
		}
		return next(r)
	}
}
