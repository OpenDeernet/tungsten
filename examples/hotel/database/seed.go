package database

import (
	"context"
	"embed"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"github.com/tungstengo/tungsten/admin"

	"hotel/booking"
	"hotel/models"
)

// Seeders fill a fresh database: `go run . migrate:fresh --seed`.
var Seeders = []laravel.Seeder{{Name: "hotel", Run: seed}}

//go:embed photos
var photos embed.FS

// small makes a seed for the tests: a month of stays instead of a year, and
// one photo in the whole group, as making thumbnails is most of the time.
func small() bool { return os.Getenv("HOTEL_SEED") == "small" }

// large makes ten years of stays and twenty times the guests, to see how
// the panel holds up: hundreds of thousands of rows. It takes minutes.
func large() bool { return os.Getenv("HOTEL_SEED") == "large" }

func seed(ctx context.Context) error {
	amenities := map[string]int64{}
	ids := make([]int64, len(houses))
	for i, h := range houses {
		h.Position = int64(i + 1)
		if err := model.Create(ctx, &h.Hotel); err != nil {
			return err
		}
		rooms, err := seedRooms(ctx, h, amenities, i == 0)
		if err != nil {
			return err
		}
		if err := seedWords(ctx, h); err != nil {
			return err
		}
		if err := seedPrices(ctx, h); err != nil {
			return err
		}
		if err := seedStays(ctx, h, rooms, rand.New(rand.NewPCG(19, uint64(i)))); err != nil {
			return err
		}
		ids[i] = h.ID
	}
	if err := seedStaff(ctx, ids); err != nil {
		return err
	}
	for i, id := range ids {
		if err := seedDay(ctx, id, rand.New(rand.NewPCG(23, uint64(i)))); err != nil {
			return err
		}
		hotel, err := model.Find[models.Hotel](ctx, id)
		if err != nil {
			return err
		}
		if err := seedGuestWords(ctx, hotel, rand.New(rand.NewPCG(29, uint64(i)))); err != nil {
			return err
		}
	}
	return nil
}

// seedStaff adds the director, a manager for each house, and a desk and a
// housekeeper at the first.
func seedStaff(ctx context.Context, ids []int64) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}
	people := []struct {
		name, email, role string
		houses            []int64
	}{
		{"Maud Keeper", "director@example.com", models.Director, nil},
		{"Tomas Brandt", "desk@example.com", models.Desk, ids[:1]},
		{"Ines Duarte", "rooms@example.com", models.Housekeeping, ids[:1]},
		// Two days here, three days there.
		{"Pelle Strand", "floats@example.com", models.Desk, ids[:2]},
	}
	for i, name := range []string{"Olga Reve", "Samir Haddad", "Greta Hollin", "Luca Ferrante"} {
		people = append(people, struct {
			name, email, role string
			houses            []int64
		}{name, houses[i].manager, models.Manager, ids[i : i+1]})
	}
	for _, p := range people {
		u := models.User{Name: p.name, Email: p.email, Password: password, Role: p.role}
		if err := model.Create(ctx, &u); err != nil {
			return err
		}
		for _, h := range p.houses {
			if err := db.Table("hotel_user").Insert(ctx, db.Values{"hotel_id": h, "user_id": u.ID}); err != nil {
				return err
			}
		}
	}
	return nil
}

// door is a room with its type.
type door struct {
	models.Room
	kind models.RoomType
}

func seedRooms(ctx context.Context, h house, amenities map[string]int64, first bool) ([]door, error) {
	var out []door
	for i, k := range h.kinds {
		t := k.RoomType
		t.HotelID, t.Position, t.Published = h.ID, int64(i+1), true
		if err := model.Create(ctx, &t); err != nil {
			return nil, err
		}
		for _, name := range k.amenities {
			if amenities[name] == 0 {
				a := models.Amenity{Name: name}
				if err := model.Create(ctx, &a); err != nil {
					return nil, err
				}
				amenities[name] = a.ID
			}
			if err := db.Table("amenity_room_type").Insert(ctx, db.Values{"amenity_id": amenities[name], "room_type_id": t.ID}); err != nil {
				return nil, err
			}
		}
		for j, number := range k.doors {
			// One room of each house is being repainted.
			painting := i == len(h.kinds)-1 && j == len(k.doors)-1
			room := models.Room{HotelID: h.ID, RoomTypeID: t.ID, Number: fmt.Sprint(number), Floor: number / 100, InService: !painting, State: models.RoomReady}
			if err := model.Create(ctx, &room); err != nil {
				return nil, err
			}
			out = append(out, door{room, t})
		}
		for j, p := range k.photos {
			if small() && (!first || i > 0 || j > 0) {
				continue
			}
			if err := addPhoto(ctx, t, p); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func addPhoto(ctx context.Context, t models.RoomType, p photo) error {
	data, err := photos.ReadFile("photos/" + p.file)
	if err != nil {
		return err
	}
	path := "seed/rooms/" + p.file
	if err := storage.Use("public").Put(ctx, path, data); err != nil {
		return err
	}
	_, err = admin.AddMedia(ctx, admin.NewMedia{Resource: "room-types", RecordID: t.ID, Collection: "photos", Disk: "public", Path: path, Alt: p.alt})
	return err
}

// seedWords are the menu and the ways to get there.
func seedWords(ctx context.Context, h house) error {
	for i, d := range h.dishes {
		d.HotelID, d.Position = h.ID, int64(i+1)
		if err := model.Create(ctx, &d); err != nil {
			return err
		}
	}
	for i, w := range h.ways {
		w.HotelID, w.Position = h.ID, int64(i+1)
		if err := model.Create(ctx, &w); err != nil {
			return err
		}
	}
	return nil
}

func seedPrices(ctx context.Context, h house) error {
	today := date.Today(ctx)
	for year := today.Year - 2; year <= today.Year+2; year++ {
		for _, s := range h.seasons(year) {
			s.HotelID = h.ID
			if err := model.Create(ctx, &s); err != nil {
				return err
			}
		}
	}
	for i, p := range []models.RatePlan{
		{Name: "Flexible", Summary: "Pay at the hotel. Cancel free until the day before.", Refundable: true},
		{Name: "Settled", Summary: "Twelve percent less, and no changing your mind.", Percent: -12},
	} {
		p.HotelID, p.Position, p.Published = h.ID, int64(i+1), true
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
	}
	for i, e := range h.extras {
		e.HotelID, e.Position, e.Published = h.ID, int64(i+1), true
		if err := model.Create(ctx, &e); err != nil {
			return err
		}
	}
	for _, o := range h.offers {
		o.HotelID, o.FirstDay, o.LastDay, o.Active = h.ID, today.AddDays(o.from), today.AddDays(o.until), true
		if err := model.Create(ctx, &o.Offer); err != nil {
			return err
		}
	}
	return nil
}

var (
	given     = strings.Fields("Ada Bram Clara Dario Elif Finn Greta Hugo Ines Jonas Kaya Liv Marta Niels Olga Pavel Quinn Rosa Sami Tilda Uma Viktor Wren Yusuf Zofia Alma Boris Celia Deniz Emre")
	family    = strings.Fields("Aalto Berg Costa Dahl Ekman Faber Greco Holm Ivers Janssen Kaplan Lund Moreau Novak Okafor Petit Quist Rossi Sato Tamm Ueda Varga Weber Yilmaz Zeller")
	countries = []string{"Norway", "Denmark", "Germany", "France", "Netherlands", "Türkiye", "Italy", "Poland", "Japan", "Portugal"}
	notes     = []string{"Arrives late, after 22:00.", "Walnut allergy.", "Their tenth anniversary.", "Asked for a high floor.", "Travels with a guide dog.", "Needs an early taxi on the last day."}
)

func seedGuests(ctx context.Context, h house, rng *rand.Rand) ([]models.Guest, error) {
	var guests []models.Guest
	middles := []string{""}
	if large() { // "Ada K. Berg": twenty times the people
		for c := 'A'; c < 'U'; c++ {
			middles = append(middles, string(c)+". ")
		}
	}
	for _, first := range given {
		for _, middle := range middles {
			for _, last := range family {
				// Some names are guests of one house, some of several.
				if rng.IntN(100) >= 55 || small() && len(guests) >= 40 {
					continue
				}
				guests = append(guests, guestCalled(ctx, h, first+" "+middle+last, rng))
			}
		}
	}
	if err := insertAll(ctx, "guests", guests); err != nil {
		return nil, err
	}
	ids, err := idsBy(ctx, "guests", "email", h.ID)
	for i := range guests {
		guests[i].ID = ids[guests[i].Email]
	}
	return guests, err
}

func guestCalled(ctx context.Context, h house, name string, rng *rand.Rand) models.Guest {
	phone, country := fmt.Sprintf("+00 555 %04d", rng.IntN(10000)), countries[rng.IntN(len(countries))]
	email := strings.ToLower(strings.NewReplacer(". ", ".", " ", ".").Replace(name)) + "@example.com"
	g := models.Guest{HotelID: h.ID, Name: name, Email: email, Phone: &phone, Country: &country}
	g.CreatedAt = date.Now(ctx).AddDate(0, 0, -rng.IntN(365))
	g.UpdatedAt = g.CreatedAt
	return g
}

// seedStays fills the year behind and the months ahead. Each room is
// walked from its first day to its last, stay after stay, so no night is
// sold twice. The past is written directly: booking sells only what is
// still to come.
func seedStays(ctx context.Context, h house, rooms []door, rng *rand.Rand) error {
	today := date.Today(ctx)
	behind := 365
	switch {
	case small():
		behind = 30
	case large():
		behind = 3650
	}
	rates, err := booking.LoadRates(ctx, h.ID)
	if err != nil {
		return err
	}
	offers, err := model.Query[models.Offer]().WhereEq("hotel_id", h.ID).WhereGe("last_day", today).WhereLe("min_nights", 3).OrderBy("code").Get(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		guests, err := seedGuests(ctx, h, rng)
		if err != nil {
			return err
		}
		var stays []models.Reservation
		var prices []booking.Price
		taken := map[string]bool{}
		for _, d := range rooms {
			if !d.InService {
				continue
			}
			for day := today.AddDays(-behind); day.Before(today.AddDays(120)); {
				full := h.full[day.Month]
				if ahead := today.DaysUntil(day); ahead > 0 {
					full = full * max(10, 85-ahead*3/2) / 100 // the further ahead, the emptier
				}
				if rng.IntN(100) >= full {
					day = day.AddDays(1)
					continue
				}
				nights := 1 + min(rng.IntN(4), rng.IntN(7))
				stay := stayOf(ctx, rng, h, d, guests[rng.IntN(len(guests))], day, nights)
				for taken[stay.Reference] {
					stay.Reference = reference(h, rng)
				}
				price, ok := priced(rng, rates, offers, d, &stay)
				if !ok { // too short for the season: the night stays empty
					day = day.AddDays(1)
					continue
				}
				taken[stay.Reference] = true
				stays, prices = append(stays, stay), append(prices, price)
				day = day.AddDays(nights)
			}
		}
		if err := insertAll(ctx, "reservations", stays); err != nil {
			return err
		}
		ids, err := idsBy(ctx, "reservations", "reference", h.ID)
		if err != nil {
			return err
		}
		for i := range stays {
			stays[i].ID = ids[stays[i].Reference]
		}
		if err := seedNights(ctx, stays, prices); err != nil {
			return err
		}
		return countUses(ctx, offers)
	})
}

func stayOf(ctx context.Context, rng *rand.Rand, h house, d door, g models.Guest, day date.Date, nights int) models.Reservation {
	today := date.Today(ctx)
	r := models.Reservation{
		HotelID: d.HotelID, GuestID: g.ID, RoomTypeID: d.RoomTypeID, RoomID: d.ID,
		Reference: reference(h, rng), Token: fmt.Sprintf("seed-%016x%016x", rng.Uint64(), rng.Uint64()),
		Arrival: day, Departure: day.AddDays(nights), Nights: int64(nights), Guests: 1 + rng.Int64N(d.kind.Sleeps),
		Source: []string{models.FromSite, models.FromSite, models.FromSite, models.FromPhone, models.FromDesk}[rng.IntN(5)],
	}
	switch {
	case !r.Departure.After(today):
		r.Status = models.Departed
		// A few leave later this morning.
		if r.Departure == today && rng.IntN(2) == 0 {
			r.Status = models.InHouse
		}
	case r.Arrival.Before(today):
		r.Status = models.InHouse
	default:
		r.Status = models.Confirmed
	}
	if rng.IntN(9) == 0 {
		r.Note = &notes[rng.IntN(len(notes))]
	}
	booked := day.In(time.UTC).AddDate(0, 0, -1-rng.IntN(60)).Add(time.Duration(rng.IntN(24*60)) * time.Minute)
	if now := date.Now(ctx); booked.After(now) {
		booked = now.Add(-time.Duration(1+rng.IntN(20*24)) * time.Hour)
	}
	r.CreatedAt, r.UpdatedAt = booked, booked
	return r
}

// reference has a digit for the house, so that two never meet.
func reference(h house, rng *rand.Rand) string {
	return fmt.Sprintf("SV-%d%05X", h.Position, rng.IntN(1<<20))
}

// priced puts a price on a stay as the booking package would.
func priced(rng *rand.Rand, rates booking.Rates, offers []models.Offer, d door, stay *models.Reservation) (booking.Price, bool) {
	req := booking.Request{RoomType: d.kind, Arrival: stay.Arrival, Departure: stay.Departure, Guests: stay.Guests, PlanID: rates.Plans[0].ID}
	if rng.IntN(3) == 0 {
		req.PlanID = rates.Plans[1].ID
	}
	for i, e := range rates.Extras {
		if rng.IntN([]int{2, 9, 12, 8}[i%4]) == 0 {
			req.ExtraIDs = append(req.ExtraIDs, e.ID)
		}
	}
	var offer *models.Offer
	if o := &offers[rng.IntN(len(offers))]; rng.IntN(6) == 0 && !date.Of(stay.CreatedAt).Before(o.FirstDay) && stay.Nights >= o.MinNights && (o.MaxUses == nil || o.Uses < 31) {
		offer = o
	}
	price, err := rates.PriceOf(req, offer)
	if err != nil {
		return price, false
	}
	stay.RatePlanID, stay.RoomTotal, stay.Discount, stay.ExtrasTotal, stay.Total = price.Plan.ID, price.Room, price.Discount, price.Extras, price.Total
	if offer != nil {
		stay.OfferID = &offer.ID
		offer.Uses++
	}
	return price, true
}

func countUses(ctx context.Context, offers []models.Offer) error {
	for _, o := range offers {
		if _, err := model.Query[models.Offer]().WhereEq("id", o.ID).Update(ctx, db.Values{"uses": o.Uses}); err != nil {
			return err
		}
	}
	return nil
}

func seedNights(ctx context.Context, stays []models.Reservation, prices []booking.Price) error {
	var extras []models.ReservationExtra
	var rows []db.Values
	flush := func() error {
		if len(rows) == 0 {
			return nil
		}
		err := db.Table("room_nights").Insert(ctx, rows...)
		rows = rows[:0]
		return err
	}
	for i, s := range stays {
		for _, l := range prices[i].Lines {
			extras = append(extras, models.ReservationExtra{HotelID: s.HotelID, ReservationID: s.ID, ExtraID: l.Extra.ID, Name: l.Extra.Name,
				Quantity: l.Quantity, Price: l.Extra.Price, Total: l.Total, CreatedAt: s.CreatedAt, UpdatedAt: s.CreatedAt})
		}
		for n, price := range prices[i].Nights {
			rows = append(rows, db.Values{"hotel_id": s.HotelID, "room_id": s.RoomID, "room_type_id": s.RoomTypeID, "reservation_id": s.ID, "night": s.Arrival.AddDays(n), "price": price})
			if len(rows) == 500 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	return insertAll(ctx, "reservation_extras", extras)
}

// seedDay settles the past (what was paid, the invoices) and sets up this
// morning: rooms left and not cleaned yet, guests who stay on, a few faults.
func seedDay(ctx context.Context, hotel int64, rng *rand.Rand) error {
	clerk, err := model.Query[models.User]().WhereEq("email", "desk@example.com").First(ctx)
	if err != nil {
		return err
	}
	today, now := date.Today(ctx), date.Now(ctx)
	stays, err := model.Query[models.Reservation]().WhereEq("hotel_id", hotel).WhereIn("status", []string{models.Departed, models.InHouse}).
		OrderBy("departure").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	var payments []models.Payment
	var invoices []models.Invoice
	var paid []int64
	dirty := map[int64]bool{}
	for _, s := range stays {
		left := s.Status == models.Departed
		if left || rng.IntN(3) == 0 {
			at := s.Departure.In(time.UTC).Add(time.Duration(420+rng.IntN(220)) * time.Minute)
			if !left {
				at = s.Arrival.In(time.UTC).Add(time.Duration(900+rng.IntN(300)) * time.Minute)
			}
			if at.After(now) {
				at = now
			}
			how := []string{models.ByCard, models.ByCard, models.ByCard, models.ByCash, models.ByTransfer}[rng.IntN(5)]
			ref := ""
			if how == models.ByCard {
				ref = fmt.Sprintf("T-%05d", rng.IntN(100000))
			}
			payments = append(payments, models.Payment{HotelID: hotel, ReservationID: s.ID, UserID: clerk.ID, Amount: s.Total, Method: how, Reference: ref, CreatedAt: at, UpdatedAt: at})
			paid = append(paid, s.ID)
		}
		if left {
			invoices = append(invoices, models.Invoice{HotelID: hotel, ReservationID: s.ID, Number: int64(len(invoices) + 1), Day: s.Departure, Total: s.Total})
			dirty[s.RoomID] = s.Departure == today
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := insertAll(ctx, "payments", payments); err != nil {
			return err
		}
		if err := insertAll(ctx, "invoices", invoices); err != nil {
			return err
		}
		for start := 0; start < len(paid); start += 500 {
			if _, err := model.Query[models.Reservation]().WhereIn("id", paid[start:min(start+500, len(paid))]).Update(ctx, db.Values{"paid": db.Raw("total")}); err != nil {
				return err
			}
		}
		if _, err := model.Query[models.Hotel]().WhereEq("id", hotel).Update(ctx, db.Values{"invoices": len(invoices)}); err != nil {
			return err
		}
		return seedRoomsToDo(ctx, hotel, dirty, rng, clerk.ID)
	})
}

func seedRoomsToDo(ctx context.Context, hotel int64, dirty map[int64]bool, rng *rand.Rand, clerk int64) error {
	today := date.Today(ctx)
	rooms, err := model.Query[models.Room]().WhereEq("hotel_id", hotel).OrderBy("number").Get(ctx)
	if err != nil {
		return err
	}
	inHouse, err := model.Query[models.Reservation]().WhereEq("hotel_id", hotel).WhereEq("status", models.InHouse).WhereGt("departure", today).Pluck[int64](ctx, "room_id")
	if err != nil {
		return err
	}
	waiting, err := model.Query[models.Reservation]().WhereEq("hotel_id", hotel).WhereEq("status", models.Confirmed).WhereEq("arrival", today).Pluck[int64](ctx, "room_id")
	if err != nil {
		return err
	}
	for _, room := range rooms {
		c := models.Cleaning{HotelID: hotel, RoomID: room.ID, Day: today, State: models.CleaningToDo, Urgent: slices.Contains(waiting, room.ID)}
		switch {
		case slices.Contains(inHouse, room.ID):
			c.Kind, c.Urgent = models.DuringStay, false
		case dirty[room.ID] && rng.IntN(4) > 0:
			c.Kind = models.AfterGuest
			if _, err := model.Query[models.Room]().WhereEq("id", room.ID).Update(ctx, db.Values{"state": models.RoomToClean}); err != nil {
				return err
			}
		case !room.InService:
			if err := model.Create(ctx, &models.Fault{HotelID: hotel, RoomID: &room.ID, UserID: clerk, Title: "Being repainted", Blocks: true, State: models.FaultOpen}); err != nil {
				return err
			}
			continue
		default:
			continue
		}
		if err := model.Create(ctx, &c); err != nil {
			return err
		}
	}
	small := []string{"The tap drips", "A bulb is gone by the bed", "The window sticks", "The radiator knocks at night"}
	for i := range 2 {
		room := rooms[rng.IntN(len(rooms))]
		f := models.Fault{HotelID: hotel, RoomID: &room.ID, UserID: clerk, Title: small[(i+int(hotel))%len(small)], State: models.FaultOpen}
		f.CreatedAt = date.Now(ctx).Add(-time.Duration(1+rng.IntN(70)) * time.Hour)
		f.UpdatedAt = f.CreatedAt
		if err := model.Create(ctx, &f); err != nil {
			return err
		}
	}
	return nil
}
