package lg_test

// Contract tests: the panel maps models to tables itself (Laravel for Go
// does not export its mapping), so these hold that mapping to the
// framework's own, on whichever database the test runs. A Laravel for Go
// release that maps differently fails here, before a form writes the
// wrong column.

import (
	"reflect"
	"regexp"
	"slices"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/tungstengo/tungsten/admin/internal/lg"
)

type ContractMoney struct {
	Amount   int64
	Currency string
}

// ContractOrder has every field shape the mapping knows.
type ContractOrder struct {
	ID          int64
	GitHubToken string
	HTMLTitle   string
	Address2    string
	Admin       bool          `db:"is_admin"`
	Notes       string        `db:"-"`
	Total       ContractMoney `db:",embed"`
	Refunded    ContractMoney `db:"refund,embed"`
	Owner       *ContractUser `model:"belongs_to"`
	OwnerID     *int64
}

func (ContractOrder) TableName() string { return "contract_orders" }

type ContractUser struct{ ID int64 }

// ContractLine embeds a struct anonymously: its columns, unprefixed.
type ContractLine struct {
	ID int64
	ContractMoney
}

var selectColumn = regexp.MustCompile("[\"`][a-z_]+[\"`]\\.[\"`]([a-z0-9_]+)[\"`]")

// frameworkColumns are the columns the model's own query selects.
func frameworkColumns[T any](t *testing.T) []string {
	t.Helper()
	sql, _, err := model.Query[T]().ToSQL(testContext(t))
	if err != nil {
		t.Fatal(err)
	}
	var cols []string
	for _, m := range selectColumn.FindAllStringSubmatch(sql, -1) {
		cols = append(cols, m[1])
	}
	slices.Sort(cols)
	if len(cols) == 0 {
		t.Fatalf("no columns in the model's query: %s", sql)
	}
	return cols
}

func TestColumnsMatchTheFramework(t *testing.T) {
	for _, c := range []struct {
		typ  reflect.Type
		want []string
	}{
		{reflect.TypeFor[ContractOrder](), frameworkColumns[ContractOrder](t)},
		{reflect.TypeFor[ContractLine](), frameworkColumns[ContractLine](t)},
	} {
		if got := lg.Columns(c.typ); !slices.Equal(got, c.want) {
			t.Errorf("%s: the panel maps %v, Laravel for Go %v", c.typ.Name(), got, c.want)
		}
	}
}

// A record written through the framework reads back through the panel's
// mapping, every value in its place, and the panel writes nested fields.
func TestMappingRoundTrip(t *testing.T) {
	ctx := testContext(t)
	if err := schema.DropIfExists(ctx, "contract_orders"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = schema.DropIfExists(ctx, "contract_orders") })
	if err := schema.Create(ctx, "contract_orders", func(b *schema.Blueprint) {
		b.ID()
		for _, c := range lg.Columns(reflect.TypeFor[ContractOrder]()) {
			switch c {
			case "id":
			case "is_admin":
				b.Boolean(c)
			case "total_amount", "refund_amount":
				b.BigInteger(c)
			case "owner_id":
				b.BigInteger(c).Nullable()
			default:
				b.String(c)
			}
		}
	}); err != nil {
		t.Fatal(err)
	}

	in := ContractOrder{GitHubToken: "tok", HTMLTitle: "Hi", Address2: "Flat 3", Admin: true,
		Total: ContractMoney{1250, "EUR"}, Refunded: ContractMoney{500, "EUR"}}
	if err := model.Create(ctx, &in); err != nil {
		t.Fatalf("the framework cannot write the columns the panel expects: %v", err)
	}
	out, err := model.Query[ContractOrder]().WhereEq("id", in.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cols := lg.Columns(reflect.TypeFor[ContractOrder]())
	got, want := lg.Values(&out, cols), lg.Values(&in, cols)
	for _, c := range cols {
		if c != "owner_id" && !reflect.DeepEqual(got[c], want[c]) {
			t.Errorf("%s: read %#v, wrote %#v", c, got[c], want[c])
		}
	}
	if got["total_amount"] != int64(1250) || got["refund_currency"] != "EUR" {
		t.Errorf("embedded columns: %v", got)
	}

	if err := lg.Set(&out, "refund_amount", "700"); err != nil || out.Refunded.Amount != 700 {
		t.Errorf("Set on an embedded column: %v, %+v", err, out.Refunded)
	}
	if lg.Table[ContractOrder](ctx) != "contract_orders" || lg.Table[ContractLine](ctx) != "contract_lines" {
		t.Errorf("tables: %q, %q", lg.Table[ContractOrder](ctx), lg.Table[ContractLine](ctx))
	}
}
