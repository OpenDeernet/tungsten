package backup

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/page"
	"github.com/tungstengo/tungsten/admin/widget"
)

func (p *Plugin) page() page.Page {
	return page.New("backups", "Backups").Group("System").Icon("database").
		Description(fmt.Sprintf("Copies of the database on the %s disk, the last %d kept.", p.disk, p.keep)).
		Can(p.can).
		Blocks(
			page.Widgets(
				widget.NewStat("Last backup", p.lastStat).DownIsGood(),
				widget.NewStat("Backups kept", p.countStat),
			),
			page.Form("run", "Back up now", p.runNow).Submit("Back up now").
				Description("Copies the database now. A large one takes a while; the page waits for it."),
			page.MarkdownFunc(p.list),
			page.Markdown("**Restoring** is left to you, on purpose. Download a backup and, with the app stopped: for SQLite, delete the database file with the `-wal` and `-shm` files beside it, then unzip the backup into its place; for PostgreSQL, `pg_restore --clean --if-exists --no-owner -d <url> backup.pgdump`; for MySQL, `mysql <db> < backup.sql`."),
		)
}

func (p *Plugin) runNow(r *web.Request, _ action.Input) (action.Result, error) {
	path, err := p.Run(r)
	if err != nil {
		return action.Result{}, err
	}
	return action.Message("Backed up to %s.", path), nil
}

type backupInfo struct {
	name string
	size int64
	made time.Time
}

func (p *Plugin) infos(ctx context.Context) ([]backupInfo, error) {
	files, err := p.backups(ctx)
	if err != nil {
		return nil, err
	}
	disk := storage.Use(p.disk)
	out := make([]backupInfo, 0, len(files))
	for _, f := range files {
		meta, err := disk.Stat(ctx, f)
		if err != nil {
			return nil, err
		}
		out = append(out, backupInfo{name: path.Base(f), size: meta.Size, made: meta.LastModified})
	}
	return out, nil
}

// list is the backups as Markdown, each a link that downloads it.
func (p *Plugin) list(r *web.Request) (string, error) {
	infos, err := p.infos(r)
	if err != nil {
		return "", err
	}
	if len(infos) == 0 {
		return "**Backups**\n\nNo backup yet.", nil
	}
	// The page's data comes from {path}/api/pages/backups: the panel's own
	// path is what comes before /api/.
	base, _, _ := strings.Cut(r.URL.Path, "/api/")
	now := date.Now(r)
	// A demo account's password is on the sign-in page, so a backup, which
	// holds every visitor's data and every password hash, is not theirs to
	// download: they see the list without links.
	demo := admin.IsDemoAccount(r)
	var b strings.Builder
	b.WriteString("**Backups**\n\n")
	for _, info := range infos {
		if demo {
			fmt.Fprintf(&b, "- %s · %s · %s\n", info.name, size(info.size), ago(now, info.made))
			continue
		}
		fmt.Fprintf(&b, "- [%s](%s/plugins/backup/download?file=%s) · %s · %s\n", info.name, base, url.QueryEscape(info.name), size(info.size), ago(now, info.made))
	}
	if demo {
		b.WriteString("\nDownloads are off for demo accounts.\n")
	}
	return b.String(), nil
}

func (p *Plugin) lastStat(r *web.Request) (widget.Stat, error) {
	infos, err := p.infos(r)
	if err != nil {
		return widget.Stat{}, err
	}
	if len(infos) == 0 {
		return widget.Stat{Hint: "no backup yet"}, nil
	}
	since := date.Now(r).Sub(infos[0].made)
	if since < time.Hour {
		return widget.Stat{Value: float64(int(since.Minutes())), Hint: "minutes ago, " + size(infos[0].size)}, nil
	}
	hint := "hours ago, " + size(infos[0].size)
	if since > 26*time.Hour && p.at != "" {
		hint += ": is the scheduler running?"
	}
	return widget.Stat{Value: float64(int(since.Hours())), Hint: hint}, nil
}

func (p *Plugin) countStat(r *web.Request) (widget.Stat, error) {
	infos, err := p.infos(r)
	if err != nil {
		return widget.Stat{}, err
	}
	var total int64
	for _, b := range infos {
		total += b.size
	}
	return widget.Stat{Value: float64(len(infos)), Hint: size(total) + " in all"}, nil
}

// routes serves a backup as a download, to those who may see the page.
func (p *Plugin) routes(route *routing.Router) {
	route.Get("/download", func(r *web.Request) *web.Response {
		if err := p.can(r); err != nil {
			return web.Fail(err)
		}
		if admin.IsDemoAccount(r) {
			return web.Abort(http.StatusForbidden)
		}
		name := r.URL.Query().Get("file")
		files, err := p.backups(r)
		if err != nil {
			return web.Fail(err)
		}
		// Only a name the listing gives: no path from the request reaches
		// the disk.
		i := slices.IndexFunc(files, func(f string) bool { return path.Base(f) == name })
		if name == "" || i < 0 {
			return web.Abort(http.StatusNotFound)
		}
		return web.DiskDownload(storage.Use(p.disk), files[i], name)
	})
}

func size(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func ago(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d/time.Minute))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h ago", int(d/time.Hour))
	}
	return fmt.Sprintf("%d d ago", int(d/(24*time.Hour)))
}

// command is backup:run: a backup now, from a terminal or another cron.
type command struct{ p *Plugin }

func (*command) Name() string        { return "backup:run" }
func (*command) Description() string { return "Back up the database now and keep the last few" }

func (c *command) Run(ctx context.Context, con *console.Console) error {
	path, err := c.p.Run(ctx)
	if err != nil {
		return err
	}
	con.Successf("Backed up to %s", path)
	return nil
}
