package admin

import "go.laravel.com/db"

// TableMigrations are the panel's own tables that need nothing from the
// configuration, for the suite's shared test database: on PostgreSQL and
// MySQL it is migrated once, with the first test app's list, and a table
// only a later app turns on would be missing. The roles table is left out:
// creating it writes the configured roles' grants.
func TableMigrations() []db.Migration {
	return []db.Migration{
		{Name: ActivityMigration, Run: createActivityTable},
		{Name: SettingsMigration, Run: createSettingsTable},
		{Name: NotificationsMigration, Run: createNotificationsTable},
		{Name: ViewsMigration, Run: createViewsTable},
		{Name: TwoFactorMigration, Run: createTwoFactorTable},
		{Name: ActivityTenantMigration, Run: addActivityTenant},
		{Name: MediaMigration, Run: createMediaTable},
		{Name: TagsMigration, Run: createTagTables},
		{Name: DashboardsMigration, Run: createDashboardsTable},
		{Name: UploadsMigration, Run: createUploadsTable},
	}
}
