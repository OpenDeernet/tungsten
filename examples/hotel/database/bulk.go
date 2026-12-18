package database

import (
	"context"
	"reflect"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// insertAll writes many rows of one model in statements of a few hundred
// rows each, where model.CreateMany sends one statement a row: a year of
// stays seeds in seconds instead of half a minute. The models' fields are
// their columns in snake_case; a zero ID is left to the database, and zero
// timestamps are now. It runs no model hooks, which the hotel's models do
// not have.
func insertAll[T any](ctx context.Context, table string, items []T) error {
	const batch = 400
	now := date.Now(ctx)
	rows := make([]db.Values, 0, min(len(items), batch))
	for i := range items {
		rows = append(rows, rowOf(reflect.ValueOf(items[i]), now))
		if len(rows) == batch || i == len(items)-1 {
			if err := db.Table(table).Insert(ctx, rows...); err != nil {
				return err
			}
			rows = rows[:0]
		}
	}
	return nil
}

func rowOf(v reflect.Value, now time.Time) db.Values {
	row := db.Values{}
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, value := snake(f.Name), v.Field(i).Interface()
		switch {
		case name == "id" && v.Field(i).IsZero():
			continue
		case (name == "created_at" || name == "updated_at") && v.Field(i).IsZero():
			value = now
		}
		row[name] = value
	}
	return row
}

// snake turns a Go field name into its column: RoomTypeID → room_type_id.
func snake(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			// A new word starts at an upper case letter after a lower case
			// one, or before one ("ID" stays together, "RoomTypeID" splits).
			if i > 0 && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// idsBy reads back the ids of a house's rows by a column that is unique in
// it, for rows insertAll wrote without them.
func idsBy(ctx context.Context, table, column string, hotel int64) (map[string]int64, error) {
	type row struct {
		ID  int64  `db:"id"`
		Key string `db:"k"`
	}
	rows, err := db.Table(table).WhereEq("hotel_id", hotel).Select("id").SelectRaw(column + " as k").Get[row](ctx)
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.Key] = r.ID
	}
	return out, err
}
