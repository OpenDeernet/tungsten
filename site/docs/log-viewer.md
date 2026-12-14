# Log viewer

The log viewer keeps the app's warnings and errors, from its web server and its queue workers, in the database and lists them in the panel.

![The Logs list: level badges, messages and when each was logged, with a level filter](/static/img/plugin-logs-light.webp)

## Install

```shell
go get github.com/tungstengo/tungsten/plugins/logs
```

```go
c.Plugins = []admin.Plugin{logs.New()}
```

Then `go run . migrate`, for one table, `log_entries`. **Logs** is in the menu's **System** group.

## What it shows

Each record's level, message, fields and host, newest first. Search covers the message and the fields; filters pick a level and a span of days. Open a record to read its fields, and delete what is dealt with. Nothing is written from the panel.

## How it works

- It sees every record through Laravel for Go's log handler hook and passes each one on, so the app's own channels (`stderr`, `daily`) are unchanged.
- Records at or above the level go into a buffer in memory. A tick in each `serve` and `queue:work` process writes them every 2 seconds, and once more when the process stops. Logging never waits for the database.
- A write that fails is dropped, not retried, so a database that is down cannot fill the log with errors about itself. A buffer that overflows (2,000 records) drops the oldest and then logs how many it dropped.
- Fields are kept as JSON, with groups as dotted keys (`payment.err`).
- A daily scheduled task deletes records older than the keep time, so the scheduler must run.

## Options

| Option | Default | |
| --- | --- | --- |
| `Level(slog.Level)` | `slog.LevelWarn` | The lowest level kept; `slog.LevelInfo` keeps info too, and many more rows |
| `Keep(time.Duration)` | 14 days | How long records are kept |
| `Can(func(*web.Request) error)` | none | Who may read and delete them, on top of the panel's rules |

```go
logs.New().
    Level(slog.LevelInfo).
    Keep(30 * 24 * time.Hour).
    Can(func(r *web.Request) error {
        return auth.Allow(models.CurrentUser(r).IsAdmin)
    })
```

Without `Can` the list follows the panel's rules: with [roles](../roles/) on it is in the role matrix. Logs may hold personal data, and secrets that slipped into a message, so narrow it to the people who debug the app.

## In production

- With several servers, each writes its own records; the **Host** column, hidden until you show it, names the machine.
- A message longer than 4,000 characters is cut there.
- The [impersonation](../impersonation/) plugin logs each start and return at warning level, so the viewer keeps that trail.

[Versions](../versions/#compatibility) lists the plugin's current release and the panel release it needs.
