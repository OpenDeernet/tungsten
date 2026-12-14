package admin

import (
	"testing"
	"time"

	"github.com/tungstengo/tungsten/admin/column"
)

type uuidRow struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type undatedRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type numberedRow struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type uuidRows struct{ Base[uuidRow] }

func (uuidRows) Meta() Meta             { return Meta{Slug: "uuids"} }
func (uuidRows) Table() []column.Column { return nil }

type undatedRows struct{ Base[undatedRow] }

func (undatedRows) Meta() Meta             { return Meta{Slug: "undated"} }
func (undatedRows) Table() []column.Column { return nil }

type numberedRows struct{ Base[numberedRow] }

func (numberedRows) Meta() Meta             { return Meta{Slug: "numbered"} }
func (numberedRows) Table() []column.Column { return nil }

// An integer key orders the latest records through its index; a key that
// need not grow, such as a UUID, leaves them to created_at, and a model
// with neither to its default sort.
func TestNewestFirst(t *testing.T) {
	for _, c := range []struct {
		res  Resource
		want string
	}{
		{numberedRows{}, "-id"},
		{uuidRows{}, "-created_at"},
		{undatedRows{}, ""},
	} {
		if got := newestFirst(c.res); got != c.want {
			t.Errorf("%s: %q, want %q", c.res.Meta().Slug, got, c.want)
		}
	}
}
