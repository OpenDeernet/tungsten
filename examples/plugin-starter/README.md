# Plugin starter for the Tungsten admin panel

A small but complete [Tungsten](https://tungstengo.com) plugin to copy when you write your own. It adds team announcements to the panel, and each file shows one part a plugin usually has:

| File | What it shows |
| --- | --- |
| `announcements.go` | The plugin type, `New`, an option (`Can`), `Name` and `Register`; a dashboard widget, a setting and a banner |
| `migration.go` | The plugin's own table, created by the app's `migrate` |
| `resource.go` | A resource: list, form with rules, filter and `Can` |
| `page.go` | A page every panel user may read, computed on each load |
| `announcements_test.go` | Tests that run the plugin inside a real app on SQLite, roles included |

## Start from it

Copy it into a module of your own with [gonew](https://go.dev/blog/gonew), which rewrites the module path:

```shell
go run golang.org/x/tools/cmd/gonew@latest github.com/tungstengo/tungsten/examples/plugin-starter example.com/you/yourplugin
cd yourplugin
go test ./...
```

Then make it yours. Every name below has to be unique in an app, so rename all of them:

- the package name (`announcements`) and `Name`;
- the table, the model and the migration's name, with today's date in it;
- the resource's slug and the page's slug;
- the setting, which must start with the plugin's name, dashes written as underscores, and an underscore (`my-plugin` takes `my_plugin_...`).

The app adds it with `c.Plugins = []admin.Plugin{yourplugin.New()}` and runs `migrate`.

## Before you publish

- **Require the oldest panel release you need.** `go.mod` names the panel release whose features you use; Go then gives each app the newer of its own and yours.
- **Test against the current panel too:** `go get github.com/tungstengo/tungsten/admin@latest`, then `go test ./...`.
- **Never edit a released migration.** A change is a new migration, so apps upgrade without losing data.
- **Say who may use it.** With roles on, a resource is in the role matrix and a page without `Can` is the super role's. A page with a `Can` of its own skips that default, so a page that takes an option and is meant for the super role checks `admin.Super` first.
- **Tag releases** as `vX.Y.Z` in your own repository, and say in the notes which panel release you need.

The [plugins page](https://tungstengo.com/docs/plugins/) lists every `Registry` method and what a plugin author can count on. The official plugins in [`plugins/`](../../plugins) are fuller examples.
