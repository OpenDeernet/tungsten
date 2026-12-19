package booking_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"hotel/booking"
	"hotel/models"
)

func on(month time.Month, day int) date.Date { return date.Date{Year: 2027, Month: month, Day: day} }

// A summer with a festival inside it, two plans and an extra of each kind.
var rates = booking.Rates{
	Seasons: []models.Season{
		{Name: "Summer", FirstNight: on(time.June, 15), LastNight: on(time.August, 31), Percent: 30, MinNights: 2},
		{Name: "Festival", FirstNight: on(time.July, 9), LastNight: on(time.July, 11), Percent: 60, MinNights: 3},
		{Name: "Winter", FirstNight: on(time.January, 7), LastNight: on(time.March, 15), Percent: -15, MinNights: 1},
	},
	Plans: []models.RatePlan{{ID: 1, Name: "Flexible"}, {ID: 2, Name: "Final", Percent: -12}},
	Extras: []models.Extra{
		{ID: 1, Price: 1800, Per: models.PerGuestNight}, {ID: 2, Price: 2500, Per: models.PerStay},
		{ID: 3, Price: 900, Per: models.PerNight}, {ID: 4, Price: 3200, Per: models.PerGuest},
	},
}

func TestWhatAStayCosts(t *testing.T) {
	double := models.RoomType{Price: 21000, Sleeps: 2}
	offer := &models.Offer{Code: "LAMP", Percent: 10, MinNights: 2}
	for name, c := range map[string]struct {
		in, out date.Date
		plan    int64
		extras  []int64
		offer   *models.Offer
		nights  string
		total   int64
	}{
		"an ordinary night":           {on(time.May, 3), on(time.May, 4), 1, nil, nil, "[21000]", 21000},
		"winter is cheaper":           {on(time.January, 7), on(time.January, 8), 1, nil, nil, "[17900]", 17900}, // 178.50, to the euro
		"into the summer":             {on(time.June, 14), on(time.June, 16), 1, nil, nil, "[21000 27300]", 48300},
		"the last night counts":       {on(time.August, 30), on(time.September, 2), 1, nil, nil, "[27300 27300 21000]", 75600},
		"the festival in the summer":  {on(time.July, 8), on(time.July, 10), 1, nil, nil, "[27300 33600]", 60900},
		"the final plan":              {on(time.May, 3), on(time.May, 5), 2, nil, nil, "[18500 18500]", 37000}, // 184.80
		"breakfast, boat, dog, lunch": {on(time.May, 3), on(time.May, 6), 1, []int64{1, 2, 3, 4}, nil, "[21000 21000 21000]", 63000 + 10800 + 2500 + 2700 + 6400},
		"a code is off the room only": {on(time.May, 3), on(time.May, 5), 1, []int64{2}, offer, "[21000 21000]", 42000 - 4200 + 2500},
	} {
		p, err := rates.PriceOf(booking.Request{RoomType: double, Arrival: c.in, Departure: c.out, Guests: 2, PlanID: c.plan, ExtraIDs: c.extras}, c.offer)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := fmt.Sprint(p.Nights); got != c.nights || p.Total != c.total {
			t.Errorf("%s: nights %s and total %d, want %s and %d", name, got, p.Total, c.nights, c.total)
		}
		if p.Total != p.Room-p.Discount+p.Extras {
			t.Errorf("%s: %+v does not add up", name, p)
		}
	}
	if got := rates.From(double); got != 15700 { // 210 - 15% - 12% = 157.08
		t.Errorf("from %d", got)
	}
}

func TestWhatTheRatesRefuse(t *testing.T) {
	double := models.RoomType{Price: 21000}
	ask := func(in, out date.Date) booking.Request {
		return booking.Request{RoomType: double, Arrival: in, Departure: out, Guests: 2}
	}
	short := ask(on(time.July, 9), on(time.July, 11))
	if _, err := rates.PriceOf(short, nil); err == nil || !strings.Contains(err.Error(), "Festival: stays of 3 nights") {
		t.Errorf("two nights at the festival: %v", err)
	}
	if _, err := rates.PriceOf(ask(on(time.May, 3), on(time.May, 4)), &models.Offer{Code: "LAMP", Percent: 10, MinNights: 2}); err == nil || !strings.Contains(err.Error(), "LAMP is for stays of 2 nights") {
		t.Errorf("a code for longer stays: %v", err)
	}
	gone := ask(on(time.May, 3), on(time.May, 4))
	gone.PlanID = 9
	if _, err := rates.PriceOf(gone, nil); !errors.Is(err, booking.ErrPlan) {
		t.Errorf("a plan that is not sold: %v", err)
	}
	gone.PlanID, gone.ExtraIDs = 1, []int64{9}
	if _, err := rates.PriceOf(gone, nil); !errors.Is(err, booking.ErrExtra) {
		t.Errorf("an extra that is not sold: %v", err)
	}
}

// Twenty people type a code that is good for five of them, at the same
// moment, with rooms for all: five book, and a refused one keeps no room.
func TestACodeIsUsedAsOftenAsItMayBe(t *testing.T) {
	ctx, kind := newHouse(t, 20)
	today, five := date.Today(ctx), int64(5)
	offer := models.Offer{HotelID: kind.HotelID, Name: "First guests", Code: "FIRST", Percent: 20, MinNights: 1, FirstDay: today, LastDay: today, MaxUses: &five, Active: true}
	must(t, model.Create(ctx, &offer))
	var (
		mu   sync.Mutex
		ids  []int64
		wg   sync.WaitGroup
		gate = make(chan struct{})
	)
	for i := range 20 {
		wg.Go(func() {
			<-gate
			req := stay(ctx, kind, 10, 2, fmt.Sprintf("guest%d", i))
			req.Code = " first "
			res, err := booking.Book(ctx, req)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ids = append(ids, res.ID)
				if res.Discount != 6000 || res.Total != 24000 {
					t.Errorf("20%% off 300.00: %+v", res)
				}
			} else if !errors.Is(err, booking.ErrOfferSpent) {
				t.Errorf("guest %d: %v", i, err)
			}
		})
	}
	close(gate)
	wg.Wait()
	if len(ids) != 5 {
		t.Fatalf("%d booked with a code for 5", len(ids))
	}
	if n, err := model.Query[models.RoomNight]().Count(ctx); err != nil || n != 10 {
		t.Errorf("%d nights sold (%v), want the 10 of the five stays", n, err)
	}
	// A cancelled stay gives its use back.
	must(t, booking.Cancel(ctx, ids[0]))
	again := stay(ctx, kind, 10, 2, "late")
	again.Code = "FIRST"
	_, err := booking.Book(ctx, again)
	must(t, err)
}

func TestCodesThatDoNotWork(t *testing.T) {
	ctx, kind := newHouse(t, 1)
	today := date.Today(ctx)
	for _, o := range []models.Offer{
		{Code: "OLD", FirstDay: today.AddDays(-9), LastDay: today.AddDays(-1), Active: true},
		{Code: "SOON", FirstDay: today.AddDays(1), LastDay: today.AddDays(9), Active: true},
		{Code: "OFF", FirstDay: today, LastDay: today, Active: false},
	} {
		o.HotelID, o.Name, o.Percent, o.MinNights = kind.HotelID, o.Code, 10, 1
		must(t, model.Create(ctx, &o))
	}
	for _, code := range []string{"OLD", "SOON", "OFF", "NOPE", "'; drop table offers"} {
		req := stay(ctx, kind, 5, 1, "ada")
		req.Code = code
		if _, err := booking.Book(ctx, req); !errors.Is(err, booking.ErrOffer) {
			t.Errorf("%s: %v", code, err)
		}
	}
}

// A price that moved between the page and the click is asked about again,
// and what was sold keeps its price when the room's changes.
func TestThePriceIsTheOneTheGuestSaw(t *testing.T) {
	ctx, kind := newHouse(t, 2)
	req := stay(ctx, kind, 5, 2, "ada")
	req.Seen = 30000
	first, err := booking.Book(ctx, req)
	must(t, err)
	_, err = model.Query[models.RoomType]().WhereEq("id", kind.ID).Update(ctx, db.Values{"price": 20000})
	must(t, err)
	if req.RoomType, err = model.Find[models.RoomType](ctx, kind.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := booking.Book(ctx, req); !errors.Is(err, booking.ErrPriceMoved) {
		t.Errorf("booked at another price than the one shown: %v", err)
	}
	if kept, err := model.Find[models.Reservation](ctx, first.ID); err != nil || kept.Total != 30000 {
		t.Errorf("the first stay costs %d now (%v)", kept.Total, err)
	}
}

func TestAnExtraOnAStay(t *testing.T) {
	ctx, kind := newHouse(t, 1)
	breakfast := models.Extra{HotelID: kind.HotelID, Name: "Breakfast", Price: 1800, Per: models.PerGuestNight, Published: true}
	must(t, model.Create(ctx, &breakfast))
	res, err := booking.Book(ctx, stay(ctx, kind, 5, 3, "ada"))
	must(t, err)
	must(t, booking.AddExtra(ctx, res.ID, breakfast))
	got, err := model.Find[models.Reservation](ctx, res.ID)
	must(t, err)
	if got.ExtrasTotal != 10800 || got.Total != res.Total+10800 {
		t.Errorf("two guests, three breakfasts at 18.00: %+v", got)
	}
	must(t, booking.Cancel(ctx, res.ID))
	if err := booking.AddExtra(ctx, res.ID, breakfast); !errors.Is(err, booking.ErrNotActive) {
		t.Errorf("an extra on a cancelled stay: %v", err)
	}
}
