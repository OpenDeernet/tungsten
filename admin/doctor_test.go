package admin_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"github.com/tungstengo/tungsten/admin"
)

func TestDoctorPassesAMigratedApp(t *testing.T) {
	client := newActivityApp(t)

	client.Command("admin:doctor").AssertSuccessful().
		AssertErrorOutputContains("migrations have run, and its 2 resources match their tables")
}

// A migration recorded as not run, and a column a model has but its table
// lacks, are each named with what to do; the command then fails, so a
// deploy script can stop on it.
func TestDoctorNamesWhatIsMissing(t *testing.T) {
	client := newActivityApp(t)
	ctx := client.Context()
	if _, err := db.Table("migrations").WhereEq("migration", admin.ActivityMigration).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if err := schema.Alter(ctx, "companies", func(table *schema.Blueprint) { table.DropColumn("city") }); err != nil {
		t.Fatal(err)
	}

	client.Command("admin:doctor").AssertExitCode(1).
		AssertErrorOutputContains("The migration " + admin.ActivityMigration + " has not run.").
		AssertErrorOutputContains("has a field for the column city, which the table companies lacks").
		AssertErrorOutputContains("2 problems found.")

	result := client.Command("admin:doctor --json").AssertExitCode(1)
	var report struct {
		OK       bool `json:"ok"`
		Problems []struct {
			Check, Subject string
		} `json:"problems"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, result.Stdout)
	}
	if report.OK || len(report.Problems) != 2 ||
		report.Problems[0].Check != "migration" || report.Problems[0].Subject != admin.ActivityMigration ||
		report.Problems[1].Check != "column" || report.Problems[1].Subject != "companies.city" {
		t.Errorf("report = %+v", report)
	}
}

// A plugin's migration that has not run is named with its plugin.
func TestDoctorNamesThePluginOfAMigration(t *testing.T) {
	client, err := pluginApp(t, allow, blogPlugin{name: "blog", setting: "blog_per_page"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("migrations").WhereEq("migration", "2027_01_01_000000_create_blog_posts_table").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.Command("admin:doctor").AssertExitCode(1).
		AssertErrorOutputContains("The migration 2027_01_01_000000_create_blog_posts_table of the plugin blog has not run.").
		AssertErrorOutputContains("1 problem found.")
}
