package admin_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Exports, import checks and dashboards have a rate per user and address:
// the next one past it waits for the minute to turn, and another address
// is not held back.
func TestHeavyReadsAreRateLimited(t *testing.T) {
	client := newApp(t, allow).Freeze()
	seed(t, client, 2)

	for range 10 {
		client.Get("/admin/api/r/companies/export").AssertOK()
	}
	client.Get("/admin/api/r/companies/export").AssertTooManyRequests()
	client.WithIP("198.51.100.4").Get("/admin/api/r/companies/export").AssertOK()

	for range 60 {
		client.GetJSON("/admin/api/dashboard").AssertOK()
	}
	client.GetJSON("/admin/api/dashboard").AssertTooManyRequests()
	// Widgets share the dashboard's count.
	client.GetJSON("/admin/api/widgets").AssertTooManyRequests()

	file := "name,city\nAda,Ankara\n"
	// An import counts whatever it answers.
	for range 10 {
		if res := client.Upload("/admin/api/r/companies/import?dry_run=1", nil, csvFile(file)); res.Status == http.StatusTooManyRequests {
			t.Fatal("an import was refused before its tenth")
		}
	}
	client.Upload("/admin/api/r/companies/import?dry_run=1", nil, csvFile(file)).AssertTooManyRequests()

	client.Travel(time.Minute)
	client.Get("/admin/api/r/companies/export").AssertOK()
	client.GetJSON("/admin/api/dashboard").AssertOK()
}

// Searches share one rate, whichever box they come from: each reads every
// row it may. Opening a list without one stays free.
func TestSearchesAreRateLimited(t *testing.T) {
	client := newApp(t, allow).Freeze()
	seed(t, client, 2)

	searches := []string{
		"/admin/api/search?q=company",
		"/admin/api/r/companies?search=company",
		"/admin/api/r/companies?filter[city]=Ankara",
		"/admin/api/r/companies/options/category_id?q=ca",
	}
	for i := range 120 {
		if res := client.GetJSON(searches[i%len(searches)]); res.Status == http.StatusTooManyRequests {
			t.Fatalf("search %d was refused", i+1)
		}
	}
	for _, u := range searches {
		client.GetJSON(u).AssertTooManyRequests()
	}
	client.GetJSON("/admin/api/r/companies").AssertOK()
	client.GetJSON("/admin/api/r/companies/options/category_id").AssertOK()
	// The page itself opens, and leaves the search to the browser's request.
	if body := client.Get("/admin/r/companies?search=company").AssertOK().Body; strings.Contains(body, `"list":{`) {
		t.Error("the page ran a search past the limit")
	}
	client.WithIP("198.51.100.4").GetJSON(searches[0]).AssertOK()
	client.Travel(time.Minute)
	client.GetJSON(searches[0]).AssertOK()
}

// A search longer than anyone types is cut. SQLite refuses a pattern over
// 50,000 bytes, which was a 500.
func TestALongSearchIsCut(t *testing.T) {
	client := newApp(t, allow)
	seed(t, client, 2)
	long := strings.Repeat("a", 60_000)
	client.GetJSON("/admin/api/search?q=" + long).AssertOK()
	client.GetJSON("/admin/api/r/companies?search="+long).AssertOK().AssertJSONPath("total", 0)
	client.GetJSON("/admin/api/r/companies/options/category_id?q=" + long).AssertOK()
}
