// Package database creates the hotel's tables and fills them with a house,
// its rooms, guests and a year of stays, all made up.
package database

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/session"
)

// Migrations are forward-only; their names never change once shipped.
var Migrations = []db.Migration{
	{Name: "2026_12_17_000000_create_users_table", Run: createUsers},
	{Name: "2026_12_17_000001_create_hotel_tables", Run: createHotel},
	{Name: "2026_12_17_000002_create_price_tables", Run: createPrices},
	{Name: "2026_12_17_000003_create_reservation_tables", Run: createReservations},
	{Name: "2026_12_17_000004_create_desk_tables", Run: createDesk},
	{Name: "2026_12_17_000005_create_cache_table", Run: cache.CreateTables},
	{Name: "2026_12_18_000006_create_guest_words_tables", Run: createGuestWords},
	{Name: "2026_12_18_000007_index_lists_and_figures", Run: indexListsAndFigures},
}

// first runs the steps in order up to the first error.
func first(steps ...func() error) error {
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func createUsers(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		table.String("role")
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return session.CreateTable(ctx)
}

func createHotel(ctx context.Context) error {
	return first(
		func() error {
			return schema.Create(ctx, "hotels", func(table *schema.Blueprint) {
				table.ID()
				table.String("name")
				table.String("slug").Unique()
				table.String("theme")
				table.String("place")
				table.String("night")
				table.String("tagline")
				table.Text("intro")
				table.String("rooms_title")
				table.String("dinner_title")
				table.Text("dinner_text")
				table.String("morning_title")
				table.String("address")
				table.String("phone")
				table.String("email")
				table.String("check_in")
				table.String("check_out")
				table.Integer("position").Default(0)
				table.BigInteger("invoices").Default(0)
				table.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "hotel_user", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained().CascadeOnDelete()
				table.ForeignID("user_id").Constrained().CascadeOnDelete()
				table.Unique("user_id", "hotel_id")
			})
		},
		func() error {
			return schema.Create(ctx, "dishes", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.BigInteger("price")
				table.Integer("position").Default(0)
				table.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "ways", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("title")
				table.Text("text")
				table.Integer("position").Default(0)
				table.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "amenities", func(table *schema.Blueprint) {
				table.ID()
				table.String("name").Unique()
				table.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "room_types", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.String("slug")
				table.String("summary")
				table.Text("description")
				table.String("bed")
				table.String("view")
				table.Integer("size")
				table.Integer("sleeps")
				table.BigInteger("price")
				table.Integer("position").Default(0)
				table.Boolean("published").Default(true)
				table.Timestamps()
				table.Unique("hotel_id", "slug")
			})
		},
		func() error {
			return schema.Create(ctx, "amenity_room_type", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("amenity_id").Constrained().CascadeOnDelete()
				table.ForeignID("room_type_id").Constrained().CascadeOnDelete()
				table.Unique("room_type_id", "amenity_id")
			})
		},
		func() error {
			return schema.Create(ctx, "rooms", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("room_type_id").Constrained()
				table.String("number")
				table.Integer("floor")
				table.Boolean("in_service").Default(true)
				table.String("state").Default("ready")
				table.Timestamps()
				table.Unique("hotel_id", "number")
				table.Index("room_type_id", "in_service")
			})
		},
	)
}

func createPrices(ctx context.Context) error {
	return first(
		func() error {
			return schema.Create(ctx, "seasons", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.Date("first_night")
				table.Date("last_night")
				table.Integer("percent")
				table.Integer("min_nights").Default(1)
				table.Timestamps()
				table.Check("seasons_nights_check", "last_night >= first_night")
				table.Index("hotel_id", "first_night")
			})
		},
		func() error {
			return schema.Create(ctx, "rate_plans", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.String("summary")
				table.Integer("percent").Default(0)
				table.Boolean("refundable").Default(true)
				table.Integer("position").Default(0)
				table.Boolean("published").Default(true)
				table.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "offers", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.String("code")
				table.Integer("percent")
				table.Integer("min_nights").Default(1)
				table.Date("first_day")
				table.Date("last_day")
				table.Integer("max_uses").Nullable()
				table.Integer("uses").Default(0)
				table.Boolean("active").Default(true)
				table.Timestamps()
				table.Unique("hotel_id", "code")
			})
		},
		func() error {
			return schema.Create(ctx, "extras", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.String("summary")
				table.BigInteger("price")
				table.String("per")
				table.Integer("position").Default(0)
				table.Boolean("published").Default(true)
				table.Timestamps()
			})
		},
	)
}

func createReservations(ctx context.Context) error {
	return first(
		func() error {
			return schema.Create(ctx, "guests", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.String("email")
				table.String("phone").Nullable()
				table.String("country").Nullable()
				table.Text("note").Nullable()
				table.Timestamps()
				table.Unique("hotel_id", "email")
			})
		},
		func() error {
			return schema.Create(ctx, "reservations", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("guest_id").Constrained()
				table.ForeignID("room_type_id").Constrained()
				table.ForeignID("room_id").Constrained()
				table.String("reference").Unique()
				table.String("token").Unique()
				table.Date("arrival")
				table.Date("departure")
				table.Integer("nights")
				table.Integer("guests")
				table.String("status")
				table.String("source")
				table.ForeignID("rate_plan_id").Constrained()
				table.ForeignID("offer_id").Nullable().Constrained()
				table.BigInteger("room_total")
				table.BigInteger("discount").Default(0)
				table.BigInteger("extras_total").Default(0)
				table.BigInteger("total")
				table.BigInteger("paid").Default(0)
				table.Text("note").Nullable()
				table.Timestamp("cancelled_at").Nullable()
				table.Timestamps()
				table.Check("reservations_dates_check", "departure > arrival")
				table.Check("reservations_paid_check", "paid >= 0")
				table.Index("hotel_id", "arrival")
				table.Index("hotel_id", "status", "departure")
				table.Index("guest_id")
				table.Index("room_id", "status")
			})
		},
		func() error {
			return schema.Create(ctx, "room_nights", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("room_id").Constrained()
				table.ForeignID("room_type_id").Constrained()
				table.ForeignID("reservation_id").Constrained().CascadeOnDelete()
				table.Date("night")
				table.BigInteger("price")
				// The promise: a room is sold once for a night.
				table.Unique("room_id", "night")
				table.Index("hotel_id", "night")
				table.Index("reservation_id")
			})
		},
		func() error {
			return schema.Create(ctx, "reservation_extras", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("reservation_id").Constrained().CascadeOnDelete()
				table.ForeignID("extra_id").Constrained()
				table.String("name")
				table.Integer("quantity")
				table.BigInteger("price")
				table.BigInteger("total")
				table.Timestamps()
				table.Index("reservation_id")
			})
		},
	)
}

func createDesk(ctx context.Context) error {
	return first(
		func() error {
			return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("reservation_id").Constrained()
				table.ForeignID("user_id").Constrained()
				table.BigInteger("amount")
				table.String("method")
				table.String("reference").Default("")
				table.Timestamps()
				table.Index("reservation_id")
				table.Index("hotel_id", "created_at")
			})
		},
		func() error {
			return schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("reservation_id").Unique().Constrained()
				table.BigInteger("number")
				table.Date("day")
				table.BigInteger("total")
				table.Timestamps()
				table.Unique("hotel_id", "number")
			})
		},
		func() error {
			return schema.Create(ctx, "cleanings", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("room_id").Constrained()
				table.ForeignID("user_id").Nullable().Constrained()
				table.Date("day")
				table.String("kind")
				table.String("state")
				table.Boolean("urgent").Default(false)
				table.Timestamp("started_at").Nullable()
				table.Timestamp("finished_at").Nullable()
				table.Timestamps()
				table.Index("hotel_id", "state")
				table.Index("room_id", "day")
			})
		},
		func() error {
			return schema.Create(ctx, "faults", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.ForeignID("room_id").Nullable().Constrained()
				table.ForeignID("user_id").Constrained()
				table.String("title")
				table.Text("detail").Nullable()
				table.Boolean("blocks").Default(false)
				table.String("state")
				table.Timestamp("fixed_at").Nullable()
				table.Timestamps()
				table.Index("hotel_id", "state")
			})
		},
	)
}

// createGuestWords makes what guests write: reviews after a stay, and
// questions before one.
func createGuestWords(ctx context.Context) error {
	return first(
		func() error {
			return schema.Create(ctx, "reviews", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				// One review a stay, whoever sends it twice at once.
				table.ForeignID("reservation_id").Unique().Constrained()
				table.String("signed")
				table.Integer("rating")
				table.String("title")
				table.Text("text")
				table.String("state")
				table.Text("reply").Nullable()
				table.Timestamp("replied_at").Nullable()
				table.Timestamp("published_at").Nullable()
				table.Timestamps()
				table.Check("reviews_rating_check", "rating >= 1 AND rating <= 5")
				table.Index("hotel_id", "state", "published_at")
			})
		},
		func() error {
			return schema.Create(ctx, "inquiries", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("hotel_id").Constrained()
				table.String("name")
				table.String("email")
				table.String("dates").Nullable()
				table.Text("message")
				table.String("state")
				table.Text("answer").Nullable()
				table.ForeignID("user_id").Nullable().Constrained()
				table.Timestamp("answered_at").Nullable()
				table.Timestamps()
				table.Index("hotel_id", "state", "created_at")
			})
		},
	)
}

// indexListsAndFigures lets the database walk an index in the order the
// panel's lists ask for, inside a house (the panel's own advice: one for
// each sortable column, the house first), and find the stays booked
// lately for the figures without reading them all.
func indexListsAndFigures(ctx context.Context) error {
	return first(
		func() error {
			return schema.Alter(ctx, "reservations", func(table *schema.Blueprint) {
				table.Index("hotel_id", "departure", "id")
				table.Index("hotel_id", "nights", "id")
				table.Index("hotel_id", "total", "id")
				table.Index("hotel_id", "paid", "id")
				table.Index("hotel_id", "created_at", "id")
				table.Index("created_at") // the group's figures, every house at once
			})
		},
		func() error {
			return schema.Alter(ctx, "guests", func(table *schema.Blueprint) {
				table.Index("hotel_id", "name", "id")
				table.Index("hotel_id", "created_at", "id")
			})
		},
		func() error {
			return schema.Alter(ctx, "reviews", func(table *schema.Blueprint) {
				table.Index("hotel_id", "created_at", "id")
			})
		},
	)
}
