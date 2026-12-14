// Package health is the Tungsten admin panel's system health page: it
// checks the database, the cache, the default disk, the queue and the
// scheduler as the app sees them, flags settings that do not belong in
// production, and shows the running process (Go version, uptime, memory,
// build).
//
//	c.Plugins = []admin.Plugin{health.New()}
//
// Laravel for Go's own /up says whether the app has started, for load
// balancers; this page says whether what it depends on works.
package health

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schedule"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
)

// Name is the plugin's name.
const Name = "health"

const (
	stateTable    = "health_state"
	heartbeatTask = "health-heartbeat"
)

// started is when the process began, for its uptime.
var started = time.Now()

// Plugin is the health page. Build it with New.
type Plugin struct {
	can  func(*web.Request) error
	skip []string
}

// New returns the health page. Without Can it follows the panel's rules
// for pages: with roles on it is the super role's, without them it is
// everyone's the panel lets in.
func New() *Plugin { return &Plugin{} }

// Can limits the page to the users can allows, on top of the panel's
// rules.
func (p *Plugin) Can(can func(*web.Request) error) *Plugin {
	p.can = can
	return p
}

// Skip leaves checks out, by name, case ignored: "queue" and "scheduler"
// for an app that runs no worker or scheduler, which would otherwise fail
// them for good. Without the scheduler check, the plugin schedules no
// heartbeat.
func (p *Plugin) Skip(names ...string) *Plugin {
	p.skip = append(p.skip, names...)
	return p
}

func (p *Plugin) skipped(name string) bool {
	return slices.ContainsFunc(p.skip, func(s string) bool { return strings.EqualFold(s, name) })
}

// run runs the checks not skipped, in order.
func (p *Plugin) run(r *web.Request) []Result {
	return runChecks(r, func(name string) bool { return !p.skipped(name) })
}

// Name is "health".
func (*Plugin) Name() string { return Name }

// Register adds the page, its table and the scheduler heartbeat.
func (p *Plugin) Register(r *admin.Registry) error {
	for _, name := range p.skip {
		if !slices.ContainsFunc(checks, func(c check) bool { return strings.EqualFold(c.name, name) }) {
			return fmt.Errorf("health: Skip(%q) names no check; the checks are database, cache, storage, queue, scheduler and production settings", name)
		}
	}
	r.Migrations(db.Migration{Name: "2026_12_13_000000_create_health_state_table", Run: createState})
	r.Pages(p.page())
	if app := r.App(); app != nil && !p.skipped("scheduler") {
		app.Schedule(func(_ context.Context, s *schedule.Schedule) {
			s.Call(heartbeatTask, beat).EveryMinute()
		})
	}
	return nil
}

func createState(ctx context.Context) error {
	return schema.Create(ctx, stateTable, func(t *schema.Blueprint) {
		t.String("key").Primary()
		t.Timestamp("at")
	})
}

func beat(ctx context.Context) error {
	_, err := db.Table(stateTable).Upsert(ctx, []db.Values{{"key": "scheduler", "at": date.Now(ctx).UTC()}}, []string{"key"}, []string{"at"})
	return err
}

// allowed is the page's rule: admin.Super, the rule of a page without
// Can (the page has one, so the panel does not apply it), then Can, which
// narrows it.
func (p *Plugin) allowed(r *web.Request) error {
	if err := admin.Super(r); err != nil {
		return err
	}
	if p.can == nil {
		return nil
	}
	return p.can(r)
}
