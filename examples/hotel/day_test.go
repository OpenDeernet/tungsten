package main

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"hotel/models"
)

func press(who *laraveltest.Client, resource, action string, id int64, values map[string]any) *webtest.Response {
	body := map[string]any{"ids": []any{id}}
	if values != nil {
		body["values"] = values
	}
	return who.PostJSON("/admin/api/r/"+resource+"/actions/"+action, body)
}

// A guest books on the site for tonight; the desk, housekeeping and the
// guest's own page each play their part until the invoice.
func TestADayInTheHouse(t *testing.T) {
	client := newHotel(t)
	ctx := client.Context()
	house := houseCalled(t, client, "pilot-station")
	desk, rooms := as(t, client, "desk@example.com"), as(t, client, "rooms@example.com")

	// A room of the suite that is clean and has nobody in it.
	kind, err := model.Query[models.RoomType]().WhereEq("slug", "lamp-room").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("room_nights").WhereEq("room_type_id", kind.ID).WhereGe("night", date.Today(ctx)).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Reservation]().WhereEq("room_type_id", kind.ID).WhereIn("status", []string{models.Confirmed, models.InHouse}).Update(ctx, db.Values{"status": models.NoShow}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Cleaning]().Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Room]().WhereEq("room_type_id", kind.ID).Update(ctx, db.Values{"state": models.RoomReady}); err != nil {
		t.Fatal(err)
	}
	today := date.Today(ctx)
	page := "/houses/pilot-station/rooms/lamp-room" + asked(today, today.AddDays(3))
	client.Post("/houses/pilot-station/rooms/lamp-room/book", form(t, client, page, nil)).AssertOK().AssertSee("The room is yours")
	res, err := model.Query[models.Reservation]().OrderByDesc("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	press(desk, "reservations", "check_out", res.ID, nil).AssertForbidden().AssertSee("does not apply")
	press(desk, "reservations", "check_in", res.ID, nil).AssertOK()
	press(desk, "reservations", "check_out", res.ID, nil).AssertForbidden().AssertSee("is still to pay")
	press(desk, "reservations", "pay", res.ID, map[string]any{"amount": "99999.00", "method": "card"}).AssertStatus(422).AssertJSONPath("errors.amount.0.rule", "message")
	press(desk, "reservations", "pay", res.ID, map[string]any{"amount": "100.00", "method": "cash"}).AssertOK().AssertJSONPath("message", "€100.00 taken.")
	client.Get("/stay/" + res.Token).AssertOK().AssertSee("€100")
	press(desk, "reservations", "pay", res.ID, map[string]any{"method": "card", "reference": "T-1"}).AssertOK()
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "paid": res.Total})

	// Only the manager gives money back, and not more than there was.
	back := map[string]any{"amount": "20.00", "method": "cash", "why": "A cold shower"}
	press(desk, "reservations", "refund", res.ID, back).AssertForbidden()
	boss := as(t, client, "manager@example.com")
	back["amount"] = "99999.00"
	press(boss, "reservations", "refund", res.ID, back).AssertStatus(422)

	press(desk, "reservations", "check_out", res.ID, nil).AssertOK()
	client.Get("/stay/" + res.Token).AssertOK().AssertSee("Thank you, Kim Larsen.").AssertSee("Invoice")

	// Housekeeping finds the room on its list, starts and ends it.
	rooms.GetJSON("/admin/api/r/cleanings").AssertOK().AssertJSONPath("total", 1)
	task, err := model.Query[models.Cleaning]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	press(desk, "cleanings", "start", task.ID, nil).AssertForbidden() // the desk only looks
	press(rooms, "cleanings", "start", task.ID, nil).AssertOK()
	press(rooms, "cleanings", "finish", task.ID, nil).AssertOK()
	client.AssertDatabaseHas("rooms", db.Values{"id": res.RoomID, "state": models.RoomReady})

	// And reports a broken window from the room: it is closed, the manager
	// is told, and only the manager opens it again.
	press(rooms, "rooms", "report", res.RoomID, map[string]any{"title": "The window is out", "blocks": true}).AssertOK()
	client.AssertDatabaseHas("rooms", db.Values{"id": res.RoomID, "in_service": false})
	boss.GetJSON("/admin/api/notifications").AssertOK().AssertSee("The window is out")
	fault, err := model.Query[models.Fault]().WhereEq("hotel_id", house.ID).OrderByDesc("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	press(rooms, "faults", "repaired", fault.ID, nil).AssertForbidden()
	press(boss, "faults", "repaired", fault.ID, nil).AssertOK()
	client.AssertDatabaseHas("rooms", db.Values{"id": res.RoomID, "in_service": true, "state": models.RoomToClean})

	// What is written down stays: no payment or invoice is changed by hand.
	for _, resource := range []string{"payments", "invoices", "cleanings", "faults"} {
		if r := boss.PostJSON("/admin/api/r/"+resource, map[string]any{"amount": 1}); r.Status != 403 && r.Status != 405 {
			t.Errorf("made one of %s by hand: %d", resource, r.Status)
		}
		if r := boss.DeleteJSON(fmt.Sprintf("/admin/api/r/%s/%d", resource, someID(t, client, resource, house.ID))); r.Status != 403 && r.Status != 405 {
			t.Errorf("deleted one of %s: %d", resource, r.Status)
		}
	}
}

// Housekeeping sees today's rooms and those left from before, of its own
// house, and not what was done last week.
func TestTheListOfRooms(t *testing.T) {
	client := newHotel(t)
	ctx := client.Context()
	here, there := houseCalled(t, client, "pilot-station"), houseCalled(t, client, "night-press")
	if _, err := model.Query[models.Cleaning]().Delete(ctx); err != nil {
		t.Fatal(err)
	}
	today := date.Today(ctx)
	for _, c := range []models.Cleaning{
		{HotelID: here.ID, Day: today, State: models.CleaningToDo},
		{HotelID: here.ID, Day: today, State: models.CleaningDone},
		{HotelID: here.ID, Day: today.AddDays(-1), State: models.CleaningToDo},
		{HotelID: here.ID, Day: today.AddDays(-7), State: models.CleaningDone},
		{HotelID: there.ID, Day: today, State: models.CleaningToDo},
		{HotelID: there.ID, Day: today.AddDays(-1), State: models.CleaningToDo},
	} {
		c.RoomID, c.Kind = someID(t, client, "rooms", c.HotelID), models.AfterGuest
		if err := model.Create(ctx, &c); err != nil {
			t.Fatal(err)
		}
	}
	// The rule has an OR in it: the house must still hold.
	as(t, client, "rooms@example.com").GetJSON("/admin/api/r/cleanings").AssertOK().AssertJSONPath("total", 3)
}

// The morning's work runs at five past five by itself, apart from the
// panel's own hourly clean-up at the top of the hour.
func TestTheTimetable(t *testing.T) {
	client := newHotel(t)
	ctx := client.Context()
	at := time.Date(2027, time.July, 20, 4, 5, 0, 0, date.Now(ctx).Location())
	client.TravelTo(at)
	client.Command("schedule:run").AssertSuccessful()
	open := func() int {
		n, err := model.Query[models.Reservation]().WhereEq("status", models.Confirmed).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := open()
	client.TravelTo(at.Add(time.Hour))
	client.Command("schedule:run").AssertSuccessful()
	if before == 0 || open() != 0 { // every seeded stay was to begin before then
		t.Errorf("%d expected guests before five, %d after", before, open())
	}
	client.Command("hotel:morning").AssertSuccessful()
}
