# Plugins

A plugin adds a part someone else wrote: a blog, a shop's orders, an audit report, a set of themes. It is an ordinary Go package; an app adds it with `go get` and one line:

```go
c.Plugins = []admin.Plugin{blog.New()}
```

## Official plugins

| Plugin | What it adds |
| --- | --- |
| [Queue monitor](https://github.com/tungstengo/tungsten/tree/main/plugins/queue) | Jobs pending, delayed and running; failed jobs with Retry; jobs per hour; the scheduler's heartbeat and each task's runs |
| [Backups](https://github.com/tungstengo/tungsten/tree/main/plugins/backup) | The database copied every day and on demand (SQLite with VACUUM INTO, PostgreSQL and MySQL with their dump tools), the last few kept, to download |
| [Log viewer](https://github.com/tungstengo/tungsten/tree/main/plugins/logs) | The app's warnings and errors from its server and workers, searchable and filtered by level, kept 14 days |
| [System health](https://github.com/tungstengo/tungsten/tree/main/plugins/health) | Checks the database, cache, disk, queue, scheduler and production settings; memory, uptime and the running build |
| [Impersonation](https://github.com/tungstengo/tungsten/tree/main/plugins/impersonate) | "Sign in as" on your users, to see the app as one of them; a banner with the way back; each start and return logged |

```shell
go get github.com/tungstengo/tungsten/plugins/queue
go get github.com/tungstengo/tungsten/plugins/backup
go get github.com/tungstengo/tungsten/plugins/health
go get github.com/tungstengo/tungsten/plugins/logs
go get github.com/tungstengo/tungsten/plugins/impersonate
```

## Writing one

A plugin has a name and a `Register` method that adds its parts through the `Registry` it is given:

```go
package blog

type Plugin struct{}

func New() *Plugin { return &Plugin{} }

func (*Plugin) Name() string { return "blog" }

func (*Plugin) Register(r *admin.Registry) error {
    r.Resources(Posts{}, Authors{})
    r.Migrations(db.Migration{Name: "2026_12_01_000000_create_posts_table", Run: createPosts})
    r.Settings(field.Text("blog_title").Required())
    r.Widgets(widget.CountStat("Posts", "posts"))
    return nil
}
```

`Register` runs once at startup, after the app's own configuration.

| Registry method | Adds |
| --- | --- |
| `Resources(...)` | Resources, in the menu after the app's own |
| `Pages(...)` | [Pages](../pages-and-settings/) |
| `Widgets(...)` | Dashboard widgets |
| `Settings(...)` | Fields on the Settings page; name them `<plugin>_...` |
| `Migrations(...)` | The plugin's tables, run by the app's `migrate` |
| `Routes(func(*routing.Router))` | Endpoints at `{path}/plugins/{name}/`, behind the panel's sign-in and `CanAccess` |
| `Assets(fs.FS)` | Files served at `{path}/plugins/{name}/assets/` |
| `Script(file)` | One of its Assets loaded as a script, for [custom components](../custom-components/) |
| `Themes(...)` | Themes whose stylesheets are files of its Assets |
| `Banner(func(*web.Request) *admin.Banner)` | A line above every panel page while it returns one, with an optional button that POSTs to a path on this site |
| `Path()` | The panel's path, such as `/admin`, for links the plugin builds |
| `App()` | The app's own Laravel for Go registrar, for event listeners, scheduled tasks, commands and jobs; name them after the plugin |

A plugin's page or endpoint that should be the super role's, as a page without `Can` is, uses `admin.Super` as its rule.

## Rules

- **Names are unique.** A plugin's name is lowercase letters, digits and dashes. Two parts claiming one name, a resource slug, a page, a setting or a migration, stop the app with both owners named.
- **Same rules as the app.** A plugin's resources are checked at startup like the app's, answer to `Can`, `Query`, roles and tenancy, and appear in search and the activity log.
- **Stable on purpose.** The `Plugin` interface is two methods. What a plugin may add grows as new `Registry` methods, which never break a plugin already written.

## A theme pack

```go
//go:embed assets
var assets embed.FS

func (*Pack) Register(r *admin.Registry) error {
    files, _ := fs.Sub(assets, "assets")
    r.Assets(files)
    r.Themes(admin.Theme{Name: "forest", Label: "Forest", Stylesheet: "forest.css", Pack: "Woodland"})
    return nil
}
```
