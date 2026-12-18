package main

import (
	"cmp"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"hotel/booking"
	"hotel/models"
)

// newHotel is the whole app on the seeded house.
func newHotel(t *testing.T) *laraveltest.Client {
	t.Helper()
	t.Setenv("HOTEL_SEED", "small")
	return laraveltest.New(t, Options(),
		laraveltest.Env(map[string]string{"DATABASE_URL": cmp.Or(os.Getenv("HOTEL_TEST_DATABASE_URL"), "sqlite::memory:"), "APP_KEY": "base64:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="}),
		laraveltest.FakeDisk("public"), laraveltest.RefreshDatabase, laraveltest.SeedOnce())
}

func manager(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	u, err := model.Query[models.User]().WhereEq("email", "manager@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return client.ActingAs(&u)
}

// far is a stay so far ahead that the seed sold nothing there.
func far(client *laraveltest.Client, nights int) (from, to date.Date) {
	today := date.Today(client.Context())
	from = date.Date{Year: today.Year, Month: 7, Day: 20} // in the summer season, past the festival
	for today.DaysUntil(from) < 125 {
		from = from.AddYears(1)
	}
	return from, from.AddDays(nights)
}

func asked(from, to date.Date) string {
	return "?arrival=" + from.String() + "&departure=" + to.String() + "&guests=2"
}

// form is the booking form as the room's page fills it in: what it would
// send for these dates, with the guest's details typed.
func form(t *testing.T, client *laraveltest.Client, page string, also url.Values) url.Values {
	t.Helper()
	body := client.Get(page).AssertOK().Body
	part := body[strings.Index(body, `data-swap="carry"`):]
	out := url.Values{"name": {"Kim Larsen"}, "email": {"kim@example.com"}}
	for _, m := range hidden.FindAllStringSubmatch(part, -1) {
		out.Add(m[1], m[2])
	}
	for k, v := range also {
		out[k] = v
	}
	return out
}

var hidden = regexp.MustCompile(`<input type="hidden" name="([\w\[\]]+)" value="([^"]*)">`)

func TestThePagesOfTheSite(t *testing.T) {
	client := newHotel(t)
	client.Get("/").AssertOK().AssertSee("We leave")
	client.Get("/houses/pilot-station").AssertOK().AssertSee("/rooms/sea-room").AssertSee("€206")
	client.Get("/rooms").AssertOK().AssertSee("All the rooms").AssertSee("Look inside")
	client.Get("/houses/pilot-station/rooms/lamp-room").AssertOK().AssertSee("Book this room").AssertSee("Wool blankets")
	client.Get("/houses/pilot-station/rooms/no-such-room").AssertNotFound()
	client.Get("/stay/guess").AssertNotFound()
	if _, err := model.Query[models.RoomType]().WhereEq("slug", "lamp-room").Update(client.Context(), db.Values{"published": false}); err != nil {
		t.Fatal(err)
	}
	client.Get("/houses/pilot-station/rooms/lamp-room").AssertNotFound()
	client.Get("/").AssertDontSee("/houses/pilot-station/rooms/lamp-room")
}

// Dates that make no sense are said so, in the page, and never fail it.
func TestDatesThatDoNotWork(t *testing.T) {
	client := newHotel(t)
	today := date.Today(client.Context())
	client.Get("/houses/pilot-station/rooms" + asked(today.AddDays(-2), today)).AssertOK().AssertSee("The arrival is in the past.")
	client.Get("/houses/pilot-station/rooms" + asked(today.AddDays(5), today.AddDays(5))).AssertOK().AssertSee("Choose a departure after the arrival.")
	client.Get("/rooms?arrival=soon&departure=later&guests=many").AssertOK().AssertSee("All the rooms")
}

// A guest chooses, sees the price, books, opens their stay and cancels it.
func TestAGuestsWay(t *testing.T) {
	client := newHotel(t)
	from, to := far(client, 3)
	room := "/houses/pilot-station/rooms/pilots-suite"
	client.Get("/houses/pilot-station/rooms" + asked(from, to)).AssertOK().AssertSee("€1,638").AssertSee("3 left") // 420 + 30% for 3 nights
	breakfast, err := model.Query[models.Extra]().WhereEq("name", "Breakfast").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page := room + asked(from, to) + "&code=again&extras=" + strconv.FormatInt(breakfast.ID, 10)
	client.Get(page).AssertOK().AssertSee("AGAIN, 10% off").AssertSee("−€163.80").AssertSee("Breakfast × 6").AssertSee("Book for €1,582.20")
	client.From(page).Post(room+"/book", form(t, client, page, url.Values{"email": {"nobody"}})).AssertRedirect(page).AssertInvalid("email")

	client.From(page).Post(room+"/book", form(t, client, page, nil)).AssertOK().AssertSee("The room is yours").AssertSee("€163.80 with your code")
	res, err := model.Query[models.Reservation]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 158220 || res.RoomTotal != 163800 || res.ExtrasTotal != 10800 || res.Discount != 16380 || res.Nights != 3 || res.Source != models.FromSite {
		t.Errorf("booked %+v", res)
	}
	client.Get("/houses/pilot-station/rooms" + asked(from, to)).AssertSee("2 left")
	stay := "/stay/" + res.Token
	client.Get(stay).AssertOK().AssertSee(res.Reference).AssertSee("Kim Larsen").AssertHeader("Referrer-Policy", "no-referrer")
	client.Post(stay+"/cancel", nil).AssertRedirect(stay)
	client.Get(stay).AssertSee("Your stay is cancelled.")
	client.Get("/houses/pilot-station/rooms" + asked(from, to)).AssertSee("3 left")
}

// The cheaper rate is final: the page offers no cancelling, and asking for
// it all the same changes nothing.
func TestTheSettledRateIsSettled(t *testing.T) {
	client := newHotel(t)
	from, to := far(client, 2)
	plan, err := model.Query[models.RatePlan]().WhereEq("refundable", false).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page := "/houses/pilot-station/rooms/lamp-room" + asked(from, to) + "&plan=" + strconv.FormatInt(plan.ID, 10)
	client.Post("/houses/pilot-station/rooms/lamp-room/book", form(t, client, page, nil)).AssertOK().AssertSee("This rate cannot be cancelled.").AssertDontSee("Yes, cancel my stay")
	res, err := model.Query[models.Reservation]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/stay/"+res.Token+"/cancel", nil).AssertRedirect("/stay/" + res.Token)
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "status": models.Confirmed})
}

// What cannot be booked is said on the page, and refused when sent.
func TestWhatThePageRefuses(t *testing.T) {
	client := newHotel(t)
	from, to := far(client, 2)
	room := "/houses/pilot-station/rooms/pilots-suite"
	page := room + asked(from, to)
	client.Get(page + "&code=NOPE").AssertOK().AssertSee("This code does not work").AssertSee("Book for €1,092") // the price stands without it
	client.Get(page + "&code=seven").AssertOK().AssertSee("SEVEN is for stays of 7 nights").AssertSee("Book for €1,092")
	client.Get(room + asked(from, from.AddDays(1))).AssertOK().AssertSee("Summer: stays of 2 nights or more.").AssertSee("disabled")
	client.Get("/houses/pilot-station/rooms" + asked(from, from.AddDays(1))).AssertOK().AssertSee("Summer: stays of 2 nights or more.")
	client.Get(page + "&plan=x&extras=y&extras=99&guests=2").AssertOK().AssertSee("no longer offered")

	// A total the guest did not see is not charged.
	client.From(page).Post(room+"/book", form(t, client, page, url.Values{"seen": {"100"}})).AssertRedirect(page).AssertInvalid("stay")
	for range 3 {
		client.From(page).Post(room+"/book", form(t, client, page, nil)).AssertOK().AssertSee("The room is yours")
	}
	client.Get(page).AssertOK().AssertSee("Taken on these nights.")
	client.From(page).Post(room+"/book", form(t, client, page, nil)).AssertRedirect(page).AssertInvalid("stay")
}

// No page of the site tells the secret address of someone's stay, and the
// day of arrival is too late to cancel there.
func TestAStayIsTheGuestsOwn(t *testing.T) {
	client := newHotel(t)
	res, err := model.Query[models.Reservation]().WhereEq("status", models.Confirmed).OrderBy("arrival").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	body := manager(t, client).GetJSON("/admin/api/r/reservations").Body
	if strings.Contains(body, res.Token) {
		t.Error("the panel's list sends the guests' secret addresses")
	}
	if _, err := model.Query[models.Reservation]().WhereEq("id", res.ID).Update(client.Context(), db.Values{"arrival": date.Today(client.Context()), "departure": date.Today(client.Context()).AddDays(1)}); err != nil {
		t.Fatal(err)
	}
	client.Get("/stay/" + res.Token).AssertOK().AssertDontSee("Cancel this stay")
	client.Post("/stay/"+res.Token+"/cancel", nil).AssertRedirect("/stay/" + res.Token)
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "status": models.Confirmed})
}

// The desk books through the same rule, and the panel's own form cannot
// make, change or delete a stay around it.
func TestTheDesk(t *testing.T) {
	client := newHotel(t)
	client.Get("/admin").AssertRedirect("/admin/login?next=%2Fadmin")
	desk := manager(t, client)
	desk.GetJSON("/admin/api/widgets").AssertOK().AssertJSONPath("widgets.0.label", "Arriving today").AssertJSONCount("widgets.9.data.values", 21)

	kind, err := model.Query[models.RoomType]().WhereEq("slug", "pilots-suite").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	from, to := far(client, 2)
	ask := map[string]any{"values": map[string]any{"room_type_id": kind.ID, "rate_plan_id": 1, "guests": 2, "arrival": from.String(), "departure": to.String(),
		"name": "Kim Larsen", "email": "kim@example.com", "source": "phone"}}
	for range 3 {
		desk.PostJSON("/admin/api/r/reservations/actions/book", ask).AssertOK()
	}
	desk.PostJSON("/admin/api/r/reservations/actions/book", ask).AssertStatus(422).AssertJSONPath("errors.arrival.0.value", booking.ErrSoldOut.Error())

	res, err := model.Query[models.Reservation]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]any{"ids": []any{res.ID}}
	desk.PostJSON("/admin/api/r/reservations/actions/add_extra", map[string]any{"ids": []any{res.ID}, "values": map[string]any{"extra_id": 1}}).AssertOK()
	client.AssertDatabaseHas("reservations", db.Values{"id": res.ID, "extras_total": 7200, "total": res.Total + 7200}) // two breakfasts, two mornings
	desk.GetJSON("/admin/api/r/ordered").AssertOK()
	desk.PostJSON("/admin/api/r/ordered", map[string]any{"name": "x"}).AssertStatus(405)
	desk.PostJSON("/admin/api/r/reservations/actions/check_in", ids).AssertForbidden() // months too early
	desk.PostJSON("/admin/api/r/reservations/actions/cancel", ids).AssertOK()
	client.AssertDatabaseMissing("room_nights", db.Values{"reservation_id": res.ID})
	desk.PostJSON("/admin/api/r/reservations/actions/cancel", ids).AssertForbidden()
	desk.PostJSON("/admin/api/r/reservations", map[string]any{"note": "x"}).AssertForbidden()
	desk.DeleteJSON("/admin/api/r/reservations/1").AssertForbidden()
}
