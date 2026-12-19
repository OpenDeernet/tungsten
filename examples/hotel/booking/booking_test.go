package booking_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"hotel/booking"
	"hotel/database"
	"hotel/models"
)

// newHouse is a hotel with one kind of room and as many rooms of it as
// asked, on a real database: not inside a test's own transaction, as the
// tests below book from many goroutines at once. Set
// HOTEL_TEST_DATABASE_URL to an empty PostgreSQL database to run on it.
func newHouse(t *testing.T, rooms int) (context.Context, models.RoomType) {
	t.Helper()
	url := os.Getenv("HOTEL_TEST_DATABASE_URL")
	if url == "" {
		url = "sqlite:" + filepath.ToSlash(filepath.Join(t.TempDir(), "hotel.sqlite"))
	}
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver, postgres.Driver}, Migrations: database.Migrations,
	}, laraveltest.Env(map[string]string{"DATABASE_URL": url}))
	client.Command("migrate:fresh --force").AssertSuccessful()
	ctx := client.Context()
	hotel := models.Hotel{Name: "Test", Slug: "test"}
	must(t, model.Create(ctx, &hotel))
	kind := models.RoomType{HotelID: hotel.ID, Name: "Double", Slug: "double", Sleeps: 2, Price: 15000, Published: true}
	must(t, model.Create(ctx, &kind))
	must(t, model.Create(ctx, &models.RatePlan{HotelID: hotel.ID, Name: "Flexible", Refundable: true, Position: 1, Published: true}))
	for i := range rooms {
		must(t, model.Create(ctx, &models.Room{HotelID: hotel.ID, RoomTypeID: kind.ID, Number: fmt.Sprint(101 + i), Floor: 1, InService: true, State: models.RoomReady}))
	}
	return ctx, kind
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// stay asks for a room from the day so many days ahead.
func stay(ctx context.Context, kind models.RoomType, in, nights int, who string) booking.Request {
	from := date.Today(ctx).AddDays(in)
	return booking.Request{RoomType: kind, Arrival: from, Departure: from.AddDays(nights), Guests: 2,
		Source: models.FromSite, Name: who, Email: who + "@example.com"}
}

// Forty people want the last three rooms for the same nights at the same
// moment: three get one, the others are told it is sold out, and nothing
// is left half done.
func TestTheLastRoomsAreSoldOnce(t *testing.T) {
	ctx, kind := newHouse(t, 3)
	var (
		mu            sync.Mutex
		sold, refused int
		wg            sync.WaitGroup
	)
	start := make(chan struct{})
	for i := range 40 {
		wg.Go(func() {
			<-start
			_, err := booking.Book(ctx, stay(ctx, kind, 10, 4, fmt.Sprintf("guest%d", i)))
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				sold++
			case errors.Is(err, booking.ErrSoldOut):
				refused++
			default:
				t.Errorf("guest %d: %v", i, err)
			}
		})
	}
	close(start)
	wg.Wait()
	if sold != 3 || refused != 37 {
		t.Errorf("%d sold and %d refused, want 3 and 37", sold, refused)
	}
	checkNights(ctx, t)
}

// Stays of all lengths on overlapping dates, from many sides at once.
func TestOverlappingStaysNeverShareANight(t *testing.T) {
	ctx, kind := newHouse(t, 4)
	var wg sync.WaitGroup
	for g := range 12 {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(uint64(g), 1))
			for i := range 8 {
				_, err := booking.Book(ctx, stay(ctx, kind, rng.IntN(12), 1+rng.IntN(6), fmt.Sprintf("g%d-%d", g, i)))
				if err != nil && !errors.Is(err, booking.ErrSoldOut) {
					t.Errorf("g%d-%d: %v", g, i, err)
				}
			}
		})
	}
	wg.Wait()
	checkNights(ctx, t)
}

// checkNights compares each reservation with its nights, and looks for a
// room that two reservations hold on one night, by their own dates.
func checkNights(ctx context.Context, t *testing.T) {
	t.Helper()
	all, err := model.Query[models.Reservation]().WhereEq("status", models.Confirmed).Get(ctx)
	must(t, err)
	if len(all) == 0 {
		t.Error("nothing was booked")
	}
	holder := map[string]int64{}
	for _, r := range all {
		n, err := model.Query[models.RoomNight]().WhereEq("reservation_id", r.ID).WhereEq("room_id", r.RoomID).Count(ctx)
		must(t, err)
		if int64(n) != r.Nights {
			t.Errorf("reservation %d has %d nights sold of %d", r.ID, n, r.Nights)
		}
		for d := r.Arrival; d.Before(r.Departure); d = d.AddDays(1) {
			key := fmt.Sprint(r.RoomID, " on ", d)
			if other, ok := holder[key]; ok {
				t.Errorf("room %s is sold to both %d and %d", key, other, r.ID)
			}
			holder[key] = r.ID
		}
	}
}

// One guest leaves in the morning and another takes the room that evening.
func TestARoomTurnsOverOnTheSameDay(t *testing.T) {
	ctx, kind := newHouse(t, 1)
	_, err := booking.Book(ctx, stay(ctx, kind, 5, 2, "ada"))
	must(t, err)
	_, err = booking.Book(ctx, stay(ctx, kind, 7, 1, "bo"))
	must(t, err)
	_, err = booking.Book(ctx, stay(ctx, kind, 4, 1, "cem"))
	must(t, err)
	if _, err := booking.Book(ctx, stay(ctx, kind, 6, 1, "dee")); !errors.Is(err, booking.ErrSoldOut) {
		t.Errorf("a night in the middle of a stay: %v", err)
	}
}

func TestCancellingPutsTheNightsBackOnSale(t *testing.T) {
	ctx, kind := newHouse(t, 1)
	res, err := booking.Book(ctx, stay(ctx, kind, 5, 3, "ada"))
	must(t, err)
	if res.Total != 45000 || res.Nights != 3 {
		t.Errorf("3 nights at 150.00: %+v", res)
	}
	must(t, booking.Cancel(ctx, res.ID))
	if n, err := booking.Free(ctx, kind.ID, res.Arrival, res.Departure); err != nil || n != 1 {
		t.Errorf("%d rooms free after cancelling (%v)", n, err)
	}
	if err := booking.Cancel(ctx, res.ID); !errors.Is(err, booking.ErrNotActive) {
		t.Errorf("cancelled twice: %v", err)
	}
	_, err = booking.Book(ctx, stay(ctx, kind, 5, 3, "bo"))
	must(t, err)
}

func TestWhatIsRefused(t *testing.T) {
	ctx, kind := newHouse(t, 1)
	for want, req := range map[error]booking.Request{
		booking.ErrDates:   stay(ctx, kind, 5, 0, "a"),
		booking.ErrPast:    stay(ctx, kind, -1, 2, "a"),
		booking.ErrTooLong: stay(ctx, kind, 5, booking.MaxNights+1, "a"),
		booking.ErrTooFar:  stay(ctx, kind, booking.DaysAhead+1, 1, "a"),
	} {
		if _, err := booking.Book(ctx, req); !errors.Is(err, want) {
			t.Errorf("got %v, want %v", err, want)
		}
	}
	crowd := stay(ctx, kind, 5, 1, "a")
	crowd.Guests = 3
	if _, err := booking.Book(ctx, crowd); !errors.Is(err, booking.ErrTooMany) {
		t.Errorf("three in a room for two: %v", err)
	}
	// A room being renovated is not sold.
	_, err := model.Query[models.Room]().WhereEq("room_type_id", kind.ID).Update(ctx, db.Values{"in_service": false})
	must(t, err)
	if _, err := booking.Book(ctx, stay(ctx, kind, 5, 1, "a")); !errors.Is(err, booking.ErrSoldOut) {
		t.Errorf("a room out of service: %v", err)
	}
}

// Typing someone else's address on the site does not change their details.
func TestAKnownGuestStaysAsTheyAre(t *testing.T) {
	ctx, kind := newHouse(t, 2)
	_, err := booking.Book(ctx, stay(ctx, kind, 5, 1, "ada"))
	must(t, err)
	again := stay(ctx, kind, 5, 1, "ada")
	again.Name, again.Email = "Someone Else", " ADA@example.com "
	_, err = booking.Book(ctx, again)
	must(t, err)
	guests, err := model.Query[models.Guest]().Get(ctx)
	must(t, err)
	if len(guests) != 1 || guests[0].Name != "ada" {
		t.Errorf("guests: %+v", guests)
	}
}
