# Changelog

Tungsten follows [semantic versioning](https://semver.org). Until 1.0 a minor release (0.x) may change the public API; every such change is listed here under **Changed** with what to write instead. Database migrations are forward-only and never renamed, so upgrading never loses data: run `migrate` after updating.

## Unreleased

First public release of the admin panel (`github.com/tungstengo/tungsten/admin`). parity, which used to live here, has [its own repository](https://github.com/tungstengo/parity).

### Admin panel

- Resources described in Go (`admin.Base[T]`): list with search, sorting, filters, tabs with counts, totals, saved views, column toggles; forms with sections, tabs, steps, repeaters, key-value pairs, rich text, uploads and galleries; detail pages with related records; bulk, row and header actions with forms; trash; CSV import and streamed CSV export; activity log; dashboard widgets.
- Own pages (`page.New`), notifications, settings, profile page, password reset, two-factor sign-in, a role matrix (`Config.Roles`), tenants (`Config.Tenancy`), plugins (`Config.Plugins`) and the `admin.RecordChanged` event.
- Every optional resource method is checked at startup, as are actions without a handler and resource slugs.
- Large tables: the list reads only its page (ids from an index, then those rows); counts, totals and widgets are cached for 15 seconds, and a user's own write makes them out of date for that user. Measured on 1,000,000 rows (`bench/README.md`).
- Money (integer cents, formatted by currency), Time and CheckboxList fields; the activity log shows them readably and no longer reports JSON values that only differ in key order as changes.
- Editable table cells (`column.X(...).Editable()`), saved through the form field with its rules and permissions.
- Excel export next to CSV: a streamed workbook with numbers, amounts and dates as real values and the header frozen; 100,000 rows in 9 s with the server at 48 MB.
- A Media field without `.Disk(...)` failed on its first upload (`storage.Use("")` panics). It now uses the `public` disk, as a File field does, and every disk lookup goes through one helper that takes "" as the app's default disk.
- An app without an authentication guard on its web routes now gets an error naming what to add on its first visit to the sign-in page, not a recovered panic at the first password.
- Plugins reach the app's own Laravel for Go registrar with `Registry.App()`, for event listeners, scheduled tasks, commands and jobs.
- `admin.Super`: the rule a page without `Can` follows (the super role with roles on, everyone the panel lets in without), for plugins' pages and endpoints.
- The impersonation plugin (`plugins/impersonate`): a "Sign in as" row action for the app's users resource, a banner with "Back to my account" while it lasts, no nesting, oneself refused, each start and return logged at warning level; the super role's by default, narrowed with `Allow`.
- `action.Redirect` sends the browser to a path on this site after an action or a page form; `Registry.Banner` and `Registry.Path` for plugins; `admin.PassedTwoFactor` for code that signs a user in on another proof.
- The backups plugin (`plugins/backup`): the database copied every day and on demand (SQLite with VACUUM INTO, PostgreSQL and MySQL with their dump tools), gzipped onto a disk, the last 7 kept, listed to download; the super role's by default.
- The log viewer plugin (`plugins/logs`): the app's warnings and errors from its server and workers, through Laravel for Go's log handler hook, buffered and written by a tick, searchable and filtered by level, kept 14 days.
- The system health plugin (`plugins/health`): the database, cache, disk, queue, scheduler and production settings checked when the page opens, with memory, uptime and the running build.
- The first official plugin, the queue monitor (`plugins/queue`): the default queue's counts, failed jobs with Retry, jobs per hour, the scheduler's heartbeat and each scheduled task's runs.
- A bar chart with more columns than room for their labels shows every few, as a line chart does.
- Uploads no save used are deleted after 24 hours: the panel notes each upload in `admin_uploads` (run `migrate`), marks it when a save puts it in a record, and an hourly scheduled task (`admin:prune-uploads` by hand) deletes the rest, after looking for the path in every File field and the media table. Files uploaded before this are never touched. One user may upload 500 MB a day (`UploadQuotaMB`, `ADMIN_UPLOAD_QUOTA_MB`).
- Exports and imports (10 a minute each) and dashboards, widgets and pages (60 a minute) are rate-limited per user and address, so one source cannot keep the database busy; people sharing an account do not use up each other's.
- The panel checks the CSRF token on every write itself, so an app that takes `ValidateCSRFToken` out of its web group no longer takes it from the panel. Failed sign-ins are now limited per address (20 a minute) and per account (30 an hour) as well as per email and address (5 a minute).
- A write that breaks a unique index (a second user with the same email, say) answers as the form's error on that field instead of the database's message. The installer's Users resource checks that the email is unique and asks for a password of at least 8 characters on create, and its next steps, like the docs, say how to get a first user.
- On a record page, a click on a picture (a Media column or a gallery) opens it large over the page instead of in a new tab: the arrow keys step through the others, Escape closes it, and the original is one link away. Other files still open in the browser.
- Second security review: `admin.CanView` also asks the resource's own `Can`; the profile page refuses `id`, the timestamps, `deleted_at` and uploads at startup, and an action's form refuses uploads; the notification bell drops a stored link that is not a same-site path or http(s); lists and the dashboard clean rich text columns, and the dashboard's latest records show a Translatable value in the user's language instead of its JSON. `SECURITY.md` says that `CountStat` and `PerDay` read the whole table and that a page's widgets follow the page's `Can`.
- Security review fixes: a translatable rich text is cleaned per language on the way to the editor and the record page; a File field takes only the record's own files and uploads its user made for it, as Media does (upload names are signed); uploads are limited to 60 a user a minute; with roles on, a dashboard widget without `VisibleTo` is the super role's (`admin.CanView` ties one to a resource); plugin endpoints send `Cache-Control: no-store`; `admin.Notify` takes only same-site paths and http(s) links; a form that would write `id`, timestamps or `deleted_at` stops the app at startup. `SECURITY.md` now says that row visibility belongs in `Query`, and what the panel relies on the app for.
- Built for Laravel for Go v0.3: `admin.TwoFactor` and `admin.PasswordReset` take a user type that implements `auth.Authenticatable`, as a new app's `User` does; an expired session's 403 (`X-CSRF-Error`) tells the user to reload instead of reporting a missing right.
- `examples/gallery`: a car dealership whose public site (a listing with filters, a page per car, a question form) and back office are one binary on the same tables; a question sent from the site lands under the staff's bell.
- `admin.MediaOfMany` reads the files of a page of records in one query, for an app's own list pages.
- The dashboard's latest records lead with a Media column's first picture, as with an Image column, instead of showing the media as the title.
- A Linux benchmark against Filament on PHP-FPM and on Octane, in the browser and under load, that anyone can run from the Actions tab (`bench/README.md`).
- `examples/shop`: an online shop's back office (orders, products, customers, coupons, a sales dashboard and report) built only from the panel and Go, with no Node; its rules (only paid orders ship, managers refund and the stock comes back, clerks never see prices) are tested.
- Widgets take `.Currency("EUR")`; tabs take `WhereLt`, `WhereLe`, `WhereGe`; one `Option` type serves fields and filters; a BelongsTo without `Display` shows the related row's name, title, label, number, code or email; each resource's table, form, filters, actions and tabs are built once at startup, so a mistake in them stops the app with the resource's name instead of failing a page; 60 more menu icons.
- User dashboards: `Config.Dashboards` lets each user build dashboards (numbers, line and bar charts, tables) from the resources they may see and share them; every widget runs the resource's own query with the viewer's rights.
- Translations: `Config.Locales` and `field.X(...).Translatable()` keep one value per language as JSON, with a language switcher on the form and each user's language in lists; existing plain values count as the default language; `admin.Translation` for app code.
- Shared tags: `field.Tags(...).Shared()` keeps tags in the panel's tables with suggestions while typing, `filter.Tags` finds records by tag, one pool per tenant; `admin.TagsOf` for app code.
- Media library: `field.Media` and `column.Media` attach files to any record in collections kept by the panel, with alt text, order and thumbnails made without extra packages; saves attach only files the session uploaded; `admin.MediaOf` and `admin.AddMedia` for app code.
- Themes: an Appearance page where each user picks a theme, light or dark mode and density, applied at once with no build. Built in: Classic, Slate, Contrast. Apps add themes with `Config.Themes`, plugins with `Registry.Themes`; `Config.Theme` and `Config.Density` set the start. Badges take meaningful colours with `Tones`. Text on accent and danger fills now reads in dark mode too.
- English and Turkish interface; light, dark and system themes.
- Fixed on PostgreSQL: shared tag suggestions failed with a bindings error; a relation filter with a value that is not an id answered 500 and now matches nothing; a search with a NUL byte or invalid UTF-8 answered 500 and now searches for the rest of the text.
- The test suite runs on PostgreSQL and MySQL as well as SQLite (`ADMIN_TEST_DATABASE_URL`), as CI does.
- Fixed: a label made from a column name that starts with a letter such as "ü" (`ürün_adı`) showed a broken character; a value of a Go number type other than int, int64 or float64 (int32 from a driver, float32) could not be saved; options given as a map came in a different order on each load when two labels were equal.
- Docs: a compatibility table (panel, Laravel for Go, Go, databases, and the panel release each official plugin needs) and a compatibility policy for plugin authors.
- A signed-in user the panel refuses sees the plugins' banners above the refusal, so an admin impersonating someone who may not use the panel finds "Back to my account" at `/admin` instead of a bare 403.
- Dashboard lines lead with a column that says something (a log's message, not its level badge) and show when the record was created.
- The installer gives each generated resource a menu icon guessed from the model's name, and names with a letter such as "Ü" are labelled right.
- System health plugin: `health.New().Skip("queue", "scheduler")` leaves out checks an app has no use for, which would otherwise fail for good.
- The hosted demo shows the system health and log viewer plugins, and keeps its cache in the database.
- A plugin starter (`examples/plugin-starter`): a small complete plugin, with its own table, a resource, a page, a dashboard widget, a setting, a banner and tests, to copy with `gonew` and rename.
- Security: with roles on, the queue monitor's page and the system health page let every role in, not only the super role as their docs say. Both now follow `admin.Super` first, and `Can` narrows it further.
- Fixed: models with embedded structs (`db:",embed"`, or embedded anonymously) map to the columns Laravel for Go uses (`total_amount`), so their columns can be form fields, table columns and filters; contract tests hold the panel's model mapping to the framework's on each database.
- CI compares the public API of the panel and of each official plugin with its last release on every change, and fails on a breaking change the changelog does not name (`scripts/apidiff.sh`).
- A nightly CI job tests every module against the newest Laravel for Go and Go on SQLite, PostgreSQL and MySQL, and opens an issue when that fails (`scripts/compat.sh` to try a version locally).
- Internal: rate limits and the sign-in calls go through `admin/internal/lg`, so a change to those Laravel for Go APIs in the beta is fixed in one place; a create and an update share one save path (fields, media, tags, links and uploads in one transaction).
- `widget.Count(label, resource)` and `widget.CountPerDay(label, resource, column, days)` count the records of a resource that the user's list shows (its `Query`, tenant and `Can`, trashed ones left out) and show only to users who may view it; the demo and examples use them. `CountStat` and `PerDay` still read the whole table.
- Sign-in: a browser that signed in as an account before skips that account's hourly count of wrong passwords, which anyone could fill to keep the owner out; filling it is logged as a warning.
- `Config.ImageSources` (`ADMIN_IMAGE_SOURCES`) limits the images the panel loads to your own site and the origins you list, instead of any https address. `DemoAccounts` set with `APP_ENV=production` log a warning at start.
- Accessibility: the faint text colour meets WCAG AA contrast (4.5:1) in every built-in theme, light and dark; the keyboard shortcuts window keeps focus inside it and gives it back when it closes.
- Tests of their own for the field, column, filter, action, page and widget packages, for `TimeBucket` on each database, and for the UI's money and content-language code.
- Fixed: a `BelongsTo` field, column or filter, an action form's field, a setting or a `Relations()` entry naming a resource that is not registered now stops the app at startup with the resource and the slug, and so does a filter on a column the model lacks, as the docs said; before, each failed only when someone opened that screen.
- AI agents: the installer and `laravel admin:skills` list the panel's skill in the app's `AGENTS.md`, which tells agents which skills to load; the skill covers the official plugins, `widget.Count`, `action.Redirect`, every field, column and setting, and common errors, and a test holds it to the code. The site serves `/llms.txt`, and the docs have a page on building with AI agents.
- Large tables: the menu's record counts come from `/api/totals`, which counts and reads no rows. Every page used to load the dashboard for them, and its latest records sort each table by `created_at`, a full scan where that column has no index (about 230 ms a page on 1,000,000 rows in SQLite, against 31 ms for the count).
- Large tables: a save no longer makes every user's counts out of date. Only its author is given counts computed after it; others see it within the cache's 15 seconds, like a write from outside the panel, and requests that need the same count at once share one query. With many people saving on a table of a million rows, every save used to cost each of them a full COUNT.
- Fixed: changing one's password on the profile page signed that browser out too, as the new hash was written as a plain column. It now goes through Laravel for Go's `auth.UpdatePassword`: that browser stays signed in, every other session and remember-me cookie ends. The access docs say how long a session lasts.
- Large tables: the dashboard's latest records are found by an integer `id`, through the primary key index, instead of sorting the table by `created_at`, which is often not indexed; a key that need not grow, such as a UUID, still goes by `created_at`.
- `admin:doctor` checks the panel against the database it runs on: every migration of the panel and its plugins has run, and every resource's table exists and has a column for each field of its model. It names each problem with what to do, exits with status 1 when it finds one (for deploy scripts), and prints JSON with `--json`.
- Public demos: a user signed in with one of `Config.DemoAccounts` may try everything but the account itself. The panel refuses their profile changes and two-factor setup and sends no reset link for a demo account's email; the backups plugin lists backups to them without download links. Plugins ask with `admin.IsDemoAccount(r)`. `demo-app` has a Dockerfile and an entrypoint that serves it from a freshly seeded database for an hour at a time.
- Fixed: a table column, detail column or form field naming a column the model lacks (a typo such as `"nmae"`) now stops the app at startup with the resource and the name, as the docs said; before, the column showed empty and the field failed on save. Layout markers, BelongsToMany, Media and shared Tags, which keep their data elsewhere, need no column.

### Changed before the first release

These names changed while the API was reviewed; code written against an earlier checkout needs them:

| Before | Now |
| --- | --- |
| `column.Relation(name, resource)` | `column.BelongsTo(name, resource)` |
| `column.X(...).Hidden()` | `.HiddenByDefault()` |
| `action.Handle(func(r, ids) (string, error))`, `HandleForm(func(r, ids, values) (string, error))` | `Handle(func(r *web.Request, in action.Input) (action.Result, error))`; ids in `in.IDs`, values in `in.Values`, `action.Message(...)` for the result |
| `page.Table(...).Columns(...)`, `page.Form(...).Fields(...)` | `.With(...)` for both |
| `page.Form(...).Confirm(question)` | `.Confirm()` or `.Confirm(question)` |
| `field.KeyValue(...).Max(n)` for the number of pairs | `.MaxItems(n)` |
| Restore and force delete asked `Can` for `OpDelete`, export for `OpView`, import for `OpCreate` | `OpRestore`, `OpForceDelete`, `OpExport`, `OpImport` |
