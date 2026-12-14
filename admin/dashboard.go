package admin

import (
	"sync"

	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/internal/lg"
)

// dashboardRecent is how many of each resource's latest records the
// dashboard lists.
const dashboardRecent = 5

type dashboardResource struct {
	Slug   string           `json:"slug"`
	Total  int              `json:"total"`
	Recent []map[string]any `json:"recent"`
	// Labels holds Relation columns' display values, as in a list page.
	Labels map[string]map[string]string `json:"labels,omitempty"`
}

// dashboard answers GET {path}/api/dashboard: every resource's record count
// and its latest records in the resource's default order.
func (p *Panel) dashboard(r *web.Request) *web.Response {
	visible := p.visible(r)
	out := make([]dashboardResource, 0, len(visible))
	for _, res := range visible {
		meta, table := metaFor(r, res), tableFor(r, res)
		q := listQuery{Page: 1, PerPage: dashboardRecent, Sort: meta.DefaultSort}
		if lg.HasColumn(res.modelType(), "created_at") {
			q.Order = "-created_at"
		}
		page, err := res.list(r, res, q, table, meta)
		if err != nil {
			return web.Fail(err)
		}
		labels, err := p.relationLabels(r, res, table, page.Data)
		if err != nil {
			return web.Fail(err)
		}
		// As on a list page: a Translatable value goes out as its
		// languages, for the browser to show the user's.
		p.expandTranslations(res, table, page.Data)
		cleanRichColumns(table, page.Data)
		labels = imageURLs(r, table, page.Data, labels)
		out = append(out, dashboardResource{Slug: meta.Slug, Total: page.Total, Recent: page.Data, Labels: labels})
	}
	return web.JSON(map[string]any{"resources": out})
}

type resourceTotal struct {
	Slug  string `json:"slug"`
	Total int    `json:"total"`
}

// totals answers GET {path}/api/totals: every visible resource's record
// count, for the menu's badges. Every page asks for it, so it reads no rows:
// the dashboard's latest records are ordered by created_at, which a large
// table may not index, and the menu never shows them. The counts run side
// by side and come from the panel's count cache (querycache.go).
func (p *Panel) totals(r *web.Request) *web.Response {
	visible := p.visible(r)
	out := make([]resourceTotal, len(visible))
	errs := make([]error, len(visible))
	var wg sync.WaitGroup
	for i, res := range visible {
		wg.Go(func() {
			n, err := res.countWhere(r, res, listQuery{})
			out[i], errs[i] = resourceTotal{Slug: res.Meta().Slug, Total: n}, err
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return failRecord(err)
		}
	}
	return web.JSON(map[string]any{"resources": out})
}
