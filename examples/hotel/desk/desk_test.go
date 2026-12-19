package desk_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	"hotel/desk"
	"hotel/models"
)

// hotel is a house with one kind of room, and two people who work there.
type hotel struct {
	t        *testing.T
	ctx      context.Context
	kind     models.RoomType
	rooms    []models.Room
	ada, ben int64
}

// open makes one on a real database, so that many may act on it at once.
func open(t *testing.T, rooms int) *hotel {
	t.Helper()
	url := os.Getenv("HOTEL_TEST_DATABASE_URL")
	if url == "" {
		url = "sqlite:" + filepath.ToSlash(filepath.Join(t.TempDir(), "hotel.sqlite"))
	}
	client := laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver, postgres.Driver}, Migrations: database.Migrations},
		laraveltest.Env(map[string]string{"DATABASE_URL": url}))
	client.Command("migrate:fresh --force").AssertSuccessful()
	h := &hotel{t: t, ctx: client.Context()}
	house := models.Hotel{Name: "Test", Slug: "test"}
	h.must(model.Create(h.ctx, &house))
	h.kind = models.RoomType{HotelID: house.ID, Name: "Double", Slug: "double", Sleeps: 2, Price: 15000, Published: true}
	h.must(model.Create(h.ctx, &h.kind))
	h.must(model.Create(h.ctx, &models.RatePlan{HotelID: house.ID, Name: "Flexible", Refundable: true, Published: true}))
	for i := range rooms {
		r := models.Room{HotelID: house.ID, RoomTypeID: h.kind.ID, Number: fmt.Sprint(101 + i), InService: true, State: models.RoomReady}
		h.must(model.Create(h.ctx, &r))
		h.rooms = append(h.rooms, r)
	}
	for i, id := range []*int64{&h.ada, &h.ben} {
		u := models.User{Name: "Staff", Email: fmt.Sprintf("staff%d@example.com", i), Password: "x", Role: models.Desk}
		h.must(model.Create(h.ctx, &u))
		*id = u.ID
	}
	return h
}

func (h *hotel) must(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
}

// book sells a stay from the day so many days from now.
func (h *hotel) book(in, nights int, who string) models.Reservation {
	h.t.Helper()
	from := date.Today(h.ctx).AddDays(in)
	res, err := booking.Book(h.ctx, booking.Request{RoomType: h.kind, Arrival: from, Departure: from.AddDays(nights), Guests: 2, Source: models.FromDesk, Name: who, Email: who + "@example.com"})
	h.must(err)
	return res
}

func (h *hotel) stay(id int64) models.Reservation {
	h.t.Helper()
	res, err := model.Find[models.Reservation](h.ctx, id)
	h.must(err)
	return res
}

func (h *hotel) room(id int64) models.Room {
	h.t.Helper()
	r, err := model.Find[models.Room](h.ctx, id)
	h.must(err)
	return r
}

// tasks are the cleanings of a room that are not done.
func (h *hotel) tasks(room int64) []models.Cleaning {
	h.t.Helper()
	all, err := model.Query[models.Cleaning]().WhereEq("room_id", room).WhereNe("state", models.CleaningDone).Get(h.ctx)
	h.must(err)
	return all
}

func (h *hotel) refused(want error, got error) {
	h.t.Helper()
	if !errors.Is(got, want) {
		h.t.Errorf("got %v, want %v", got, want)
	}
}

// together runs fn for 0 to n-1 at the same moment and returns their errors.
func together(n int, fn func(i int) error) []error {
	errs := make([]error, n)
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-gate
			errs[i] = fn(i)
		})
	}
	close(gate)
	wg.Wait()
	return errs
}

// fine counts the calls that went through; the others must have been
// refused in words, not failed.
func (h *hotel) fine(errs []error) int {
	h.t.Helper()
	n := 0
	for _, err := range errs {
		var refusal booking.Refusal
		switch {
		case err == nil:
			n++
		case !errors.As(err, &refusal):
			h.t.Errorf("failed instead of refusing: %v", err)
		}
	}
	return n
}

// A guest's stay from the door to the invoice, and the next guest's wait
// for the room.
func TestADayAtTheDesk(t *testing.T) {
	h := open(t, 1)
	ada := h.book(0, 2, "ada")
	h.refused(desk.ErrNotInHouse, func() error { _, err := desk.CheckOut(h.ctx, ada.ID); return err }())
	h.must(desk.CheckIn(h.ctx, ada.ID))
	h.refused(desk.ErrNotDue, desk.CheckIn(h.ctx, ada.ID))

	_, err := desk.CheckOut(h.ctx, ada.ID)
	if err == nil || err.Error() != "€300.00 is still to pay." {
		t.Errorf("left without paying: %v", err)
	}
	_, err = desk.Pay(h.ctx, ada.ID, 10000, models.ByCash, "", h.ada)
	h.must(err)
	if _, err := desk.Pay(h.ctx, ada.ID, 20001, models.ByCard, "", h.ada); err == nil || err.Error() != "Only €200.00 is left to pay." {
		t.Errorf("paid too much: %v", err)
	}
	p, err := desk.Pay(h.ctx, ada.ID, 0, models.ByCard, "T-551", h.ada)
	h.must(err)
	if p.Amount != 20000 {
		t.Errorf("the rest is %d", p.Amount)
	}
	_, err = desk.Pay(h.ctx, ada.ID, 0, models.ByCard, "", h.ada)
	h.refused(desk.ErrNothingOwed, err)

	// She leaves a day early: the night is sold again, the room is dirty.
	invoice, err := desk.CheckOut(h.ctx, ada.ID)
	h.must(err)
	if invoice.Number != 1 || invoice.Total != 30000 {
		t.Errorf("invoice %+v", invoice)
	}
	bo := h.book(0, 2, "bo")
	h.refused(desk.ErrNotReady, desk.CheckIn(h.ctx, bo.ID))
	todo := h.tasks(h.rooms[0].ID)
	if len(todo) != 1 || !todo[0].Urgent || todo[0].Kind != models.AfterGuest {
		t.Fatalf("the room somebody waits for: %+v", todo)
	}
	h.must(desk.StartCleaning(h.ctx, todo[0].ID, h.ben))
	h.refused(desk.ErrTaskTaken, desk.StartCleaning(h.ctx, todo[0].ID, h.ada))
	h.refused(desk.ErrTaskTaken, desk.FinishCleaning(h.ctx, todo[0].ID, h.ada))
	h.must(desk.FinishCleaning(h.ctx, todo[0].ID, h.ben))
	h.refused(desk.ErrTaskDone, desk.FinishCleaning(h.ctx, todo[0].ID, h.ben))
	h.must(desk.CheckIn(h.ctx, bo.ID))
}

// Nobody walks in on a guest who has not left.
func TestTheLastGuestIsStillThere(t *testing.T) {
	h := open(t, 1)
	ada := h.book(0, 1, "ada")
	h.must(desk.CheckIn(h.ctx, ada.ID))
	// A day later she should have gone; her stay is moved back to play that.
	_, err := model.Query[models.Reservation]().WhereEq("id", ada.ID).Update(h.ctx, db.Values{"arrival": date.Today(h.ctx).AddDays(-1), "departure": date.Today(h.ctx)})
	h.must(err)
	_, err = db.Table("room_nights").WhereEq("reservation_id", ada.ID).Update(h.ctx, db.Values{"night": date.Today(h.ctx).AddDays(-1)})
	h.must(err)
	h.refused(desk.ErrStillHere, desk.CheckIn(h.ctx, h.book(0, 1, "bo").ID))
}

// Ten clerks take the same €300 at the same moment: it is taken once.
func TestAPaymentIsTakenOnce(t *testing.T) {
	h := open(t, 1)
	res := h.book(0, 2, "ada")
	if n := h.fine(together(10, func(int) error { _, err := desk.Pay(h.ctx, res.ID, 30000, models.ByCard, "", h.ada); return err })); n != 1 {
		t.Errorf("%d payments taken", n)
	}
	h.books(res.ID, 30000)
	// And given back once.
	if n := h.fine(together(10, func(int) error { return desk.Refund(h.ctx, res.ID, 20000, models.ByCard, "a leak", h.ben) })); n != 1 {
		t.Errorf("%d refunds given", n)
	}
	h.books(res.ID, 10000)
	if err := desk.Refund(h.ctx, res.ID, 10001, models.ByCash, "", h.ben); err == nil || err.Error() != "Only €100.00 has been paid." {
		t.Errorf("gave back more than was paid: %v", err)
	}
	h.refused(desk.ErrAmount, desk.Refund(h.ctx, res.ID, 0, models.ByCash, "", h.ben))
	h.refused(desk.ErrAmount, desk.Refund(h.ctx, res.ID, -500, models.ByCash, "", h.ben))
	_, err := desk.Pay(h.ctx, res.ID, -500, models.ByCash, "", h.ben)
	h.refused(desk.ErrAmount, err)
}

// books checks that what a stay says is paid is what its payments add up to.
func (h *hotel) books(id, want int64) {
	h.t.Helper()
	all, err := model.Query[models.Payment]().WhereEq("reservation_id", id).Get(h.ctx)
	h.must(err)
	sum := int64(0)
	for _, p := range all {
		sum += p.Amount
	}
	if got := h.stay(id).Paid; got != want || sum != want {
		h.t.Errorf("paid %d, payments add up to %d, want %d", got, sum, want)
	}
}

// Twelve guests check out at once, four of them without having paid: eight
// invoices, numbered 1 to 8 without a gap or a double.
func TestInvoicesHaveNoGap(t *testing.T) {
	h := open(t, 12)
	var stays []int64
	for i := range 12 {
		res := h.book(0, 1, fmt.Sprint("guest", i))
		h.must(desk.CheckIn(h.ctx, res.ID))
		if i%3 != 0 {
			_, err := desk.Pay(h.ctx, res.ID, 0, models.ByCard, "", h.ada)
			h.must(err)
		}
		stays = append(stays, res.ID)
	}
	if n := h.fine(together(12, func(i int) error { _, err := desk.CheckOut(h.ctx, stays[i]); return err })); n != 8 {
		t.Errorf("%d checked out", n)
	}
	numbers, err := model.Query[models.Invoice]().OrderBy("number").Pluck[int64](h.ctx, "number")
	h.must(err)
	if !slices.Equal(numbers, []int64{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Errorf("invoice numbers %v", numbers)
	}
}

// Two clicks on Check out make one invoice and one room to clean.
func TestCheckingOutTwice(t *testing.T) {
	h := open(t, 1)
	res := h.book(0, 1, "ada")
	h.must(desk.CheckIn(h.ctx, res.ID))
	_, err := desk.Pay(h.ctx, res.ID, 0, models.ByCard, "", h.ada)
	h.must(err)
	if n := h.fine(together(6, func(int) error { _, err := desk.CheckOut(h.ctx, res.ID); return err })); n != 1 {
		t.Errorf("checked out %d times", n)
	}
	if n := len(h.tasks(h.rooms[0].ID)); n != 1 {
		t.Errorf("%d tasks for the room", n)
	}
}

func TestMovingAGuest(t *testing.T) {
	h := open(t, 3)
	ada, bo := h.book(0, 3, "ada"), h.book(1, 1, "bo")
	h.must(desk.CheckIn(h.ctx, ada.ID))
	h.refused(desk.ErrSameRoom, desk.Move(h.ctx, ada.ID, ada.RoomID))
	if ada.RoomID == bo.RoomID {
		t.Fatal("both in one room")
	}
	h.refused(desk.ErrRoomTaken, desk.Move(h.ctx, ada.ID, bo.RoomID)) // bo has it tomorrow
	third := h.rooms[2].ID
	h.must(desk.Move(h.ctx, ada.ID, third))
	n, err := model.Query[models.RoomNight]().WhereEq("reservation_id", ada.ID).WhereEq("room_id", third).Count(h.ctx)
	h.must(err)
	if got := h.stay(ada.ID); got.RoomID != third || n != 3 || got.Total != ada.Total {
		t.Errorf("moved: %+v with %d nights there", got, n)
	}
	if len(h.tasks(ada.RoomID)) != 1 || h.room(ada.RoomID).State != models.RoomToClean {
		t.Error("the room she left is not sent to housekeeping")
	}
	// A room that is not clean takes nobody who comes now, but may be
	// promised to someone who comes later.
	h.refused(desk.ErrNotReady, desk.Move(h.ctx, ada.ID, ada.RoomID))
	h.must(desk.Move(h.ctx, bo.ID, ada.RoomID))
}

// Two guests are promised the same empty room at once: one gets it.
func TestTwoMovesToOneRoom(t *testing.T) {
	h := open(t, 3)
	a, b := h.book(1, 2, "ada"), h.book(1, 2, "bo")
	ids := []int64{a.ID, b.ID}
	if n := h.fine(together(2, func(i int) error { return desk.Move(h.ctx, ids[i], h.rooms[2].ID) })); n != 1 {
		t.Errorf("%d moved into the one room", n)
	}
}

// Two guests swap rooms, one after the other by way of the empty one, while
// others are moved about: nobody ends up in a room with someone else.
func TestManyMovesAtOnce(t *testing.T) {
	h := open(t, 6)
	var ids []int64
	for i := range 4 {
		ids = append(ids, h.book(1, 3, fmt.Sprint("guest", i)).ID)
	}
	h.fine(together(24, func(i int) error { return desk.Move(h.ctx, ids[i%4], h.rooms[i%6].ID) }))
	used := map[int64]int64{}
	for _, id := range ids {
		res := h.stay(id)
		if other, ok := used[res.RoomID]; ok {
			t.Errorf("%d and %d are in one room", other, id)
		}
		used[res.RoomID] = id
		n, err := model.Query[models.RoomNight]().WhereEq("reservation_id", id).WhereEq("room_id", res.RoomID).Count(h.ctx)
		h.must(err)
		if n != 3 {
			t.Errorf("stay %d has %d of its nights in its room", id, n)
		}
	}
}

// Five housekeepers reach for one room: one has it.
func TestARoomIsCleanedByOne(t *testing.T) {
	h := open(t, 1)
	task := models.Cleaning{HotelID: h.kind.HotelID, RoomID: h.rooms[0].ID, Day: date.Today(h.ctx), Kind: models.AfterGuest, State: models.CleaningToDo}
	h.must(model.Create(h.ctx, &task))
	var people []int64
	for i := range 5 {
		u := models.User{Name: "H", Email: fmt.Sprintf("h%d@example.com", i), Password: "x", Role: models.Housekeeping}
		h.must(model.Create(h.ctx, &u))
		people = append(people, u.ID)
	}
	if n := h.fine(together(5, func(i int) error { return desk.StartCleaning(h.ctx, task.ID, people[i]) })); n != 1 {
		t.Errorf("%d started the room", n)
	}
}

// A fault that blocks a room takes it off sale until the last of them is
// repaired, and then it is cleaned before anyone sleeps there.
func TestAFaultBlocksItsRoom(t *testing.T) {
	h := open(t, 1)
	room := h.rooms[0].ID
	pipe := models.Fault{HotelID: h.kind.HotelID, RoomID: &room, UserID: h.ada, Title: "A pipe has burst", Blocks: true}
	window := models.Fault{HotelID: h.kind.HotelID, RoomID: &room, UserID: h.ada, Title: "The window will not close", Blocks: true}
	bulb := models.Fault{HotelID: h.kind.HotelID, RoomID: &room, UserID: h.ada, Title: "A bulb"}
	all := []*models.Fault{&bulb, &pipe, &window}
	if n := h.fine(together(3, func(i int) error { return desk.Report(h.ctx, all[i]) })); n != 3 {
		t.Errorf("%d reported", n)
	}
	if h.room(room).InService {
		t.Error("a room with a burst pipe is on sale")
	}
	from := date.Today(h.ctx)
	if n, err := booking.Free(h.ctx, h.kind.ID, from, from.AddDays(1)); err != nil || n != 0 {
		t.Errorf("%d rooms free (%v)", n, err)
	}
	// Both repairs at the same moment: the room must not stay blocked.
	ids := []int64{pipe.ID, window.ID}
	if n := h.fine(together(2, func(i int) error { return desk.Repair(h.ctx, ids[i]) })); n != 2 {
		t.Errorf("%d repaired", n)
	}
	h.refused(desk.ErrFixed, desk.Repair(h.ctx, pipe.ID))
	if r := h.room(room); !r.InService || r.State != models.RoomToClean || len(h.tasks(room)) != 1 {
		t.Errorf("after the plumber: %+v, %d tasks", r, len(h.tasks(room)))
	}
}

func TestTheMorning(t *testing.T) {
	h := open(t, 3)
	today := date.Today(h.ctx)
	back := func(res models.Reservation) {
		_, err := model.Query[models.Reservation]().WhereEq("id", res.ID).Update(h.ctx, db.Values{"arrival": today.AddDays(-1)})
		h.must(err)
		_, err = db.Table("room_nights").WhereEq("reservation_id", res.ID).WhereEq("night", today).Update(h.ctx, db.Values{"night": today.AddDays(-1)})
		h.must(err)
	}
	stays, late, comes := h.book(0, 3, "stays"), h.book(0, 3, "late"), h.book(0, 1, "comes")
	h.must(desk.CheckIn(h.ctx, stays.ID))
	back(stays)
	back(late)
	for i, want := range []desk.Day{{NoShows: 1, Tidy: 1}, {}} {
		if got, err := desk.Morning(h.ctx); err != nil || got != want {
			t.Errorf("run %d: %+v (%v), want %+v", i+1, got, err, want)
		}
	}
	if h.stay(late.ID).Status != models.NoShow || h.stay(comes.ID).Status != models.Confirmed {
		t.Error("the wrong guest is a no-show")
	}
	n, err := model.Query[models.RoomNight]().WhereEq("reservation_id", late.ID).Count(h.ctx)
	h.must(err)
	if n != 1 { // last night is gone; the rest is sold again
		t.Errorf("%d nights kept for a no-show", n)
	}
	// Tidying for a guest who then leaves becomes the whole room.
	_, err = desk.Pay(h.ctx, stays.ID, 0, models.ByCard, "", h.ada)
	h.must(err)
	_, err = desk.CheckOut(h.ctx, stays.ID)
	h.must(err)
	if todo := h.tasks(stays.RoomID); len(todo) != 1 || todo[0].Kind != models.AfterGuest {
		t.Errorf("after the guest left: %+v", todo)
	}
	if !strings.HasPrefix(h.stay(stays.ID).Departure.String(), today.String()) {
		t.Errorf("left on %s", h.stay(stays.ID).Departure)
	}
}
