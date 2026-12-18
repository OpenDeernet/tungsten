// Package booking sells rooms. The public site and the panel both book
// through it, and it alone writes reservations and their nights.
//
// A room is never sold twice for a night, whoever asks at the same moment:
// each night sold is a row in room_nights, where a room and a night may
// appear once. Booking looks for a room that is free, then inserts its
// nights; when someone else was faster the database refuses the insert,
// and the next free room is tried. The looking is a courtesy, the unique
// index is the rule.
package booking

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"hotel/models"
)

// What a booking may ask for.
const (
	MaxNights = 30
	// DaysAhead is how far ahead a stay may begin.
	DaysAhead = 540
)

// Refusal is why a booking is turned down, in words for the guest.
type Refusal string

func (r Refusal) Error() string { return string(r) }

// The reasons.
const (
	ErrSoldOut    Refusal = "No room of this kind is free for all of these nights. Try other dates or another room."
	ErrDates      Refusal = "Choose a departure after the arrival."
	ErrPast       Refusal = "The arrival is in the past."
	ErrTooLong    Refusal = "A stay is 30 nights at most. Please call us for a longer one."
	ErrTooFar     Refusal = "These dates are not on sale yet."
	ErrTooMany    Refusal = "This room does not sleep that many guests."
	ErrPlan       Refusal = "This rate is no longer offered. Please choose another."
	ErrExtra      Refusal = "One of the extras is no longer offered. Please choose again."
	ErrOffer      Refusal = "This code does not work, or no longer does."
	ErrOfferSpent Refusal = "This code has been used as often as it can be."
	ErrPriceMoved Refusal = "The price changed while you were here. Please look at the new total and book again."
	ErrFinal      Refusal = "This rate cannot be cancelled. Please call us."
	ErrNotActive  Refusal = "This reservation can no longer be changed."
)

// Request is a stay someone wants.
type Request struct {
	RoomType  models.RoomType
	Arrival   date.Date
	Departure date.Date
	Guests    int64
	PlanID    int64 // 0 is the first plan on sale
	ExtraIDs  []int64
	Code      string // an offer's code, or empty
	Source    string
	Note      *string
	// Seen is the total the guest was shown, or 0. A stay that costs
	// something else by now is not sold without asking again.
	Seen int64

	Name    string
	Email   string
	Phone   *string
	Country *string
}

// CheckStay says what is wrong with the dates, or nil.
func CheckStay(ctx context.Context, arrival, departure date.Date) error {
	today := date.Today(ctx)
	nights := arrival.DaysUntil(departure)
	switch {
	case arrival.IsZero() || departure.IsZero() || nights < 1:
		return ErrDates
	case arrival.Before(today):
		return ErrPast
	case nights > MaxNights:
		return ErrTooLong
	case today.DaysUntil(arrival) > DaysAhead:
		return ErrTooFar
	}
	return nil
}

// Check tells whether a stay could be booked, apart from a room being free,
// and what it costs.
func Check(ctx context.Context, req Request) (Price, error) {
	if err := CheckStay(ctx, req.Arrival, req.Departure); err != nil {
		return Price{}, err
	}
	if req.Guests < 1 || req.Guests > req.RoomType.Sleeps {
		return Price{}, ErrTooMany
	}
	rates, err := LoadRates(ctx, req.RoomType.HotelID)
	if err != nil {
		return Price{}, err
	}
	offer, err := FindOffer(ctx, req.RoomType.HotelID, req.Code)
	if err != nil {
		return Price{}, err
	}
	return rates.PriceOf(req, offer)
}

// freeRooms are the rooms of the type with none of the nights sold.
func freeRooms(roomTypeID int64, arrival, departure date.Date) *model.Builder[models.Room] {
	return model.Query[models.Room]().WhereEq("room_type_id", roomTypeID).WhereEq("in_service", true).
		WhereNotExists(db.Table("room_nights").WhereColumn("room_nights.room_id", "=", "rooms.id").
			WhereGe("night", arrival).WhereLt("night", departure))
}

// Free counts the rooms of a type that are free for the whole stay.
func Free(ctx context.Context, roomTypeID int64, arrival, departure date.Date) (int, error) {
	return freeRooms(roomTypeID, arrival, departure).Count(ctx)
}

// Book sells a room for the stay and returns the reservation.
func Book(ctx context.Context, req Request) (models.Reservation, error) {
	price, err := Check(ctx, req)
	if err != nil {
		return models.Reservation{}, err
	}
	if req.Seen != 0 && req.Seen != price.Total {
		return models.Reservation{}, ErrPriceMoved
	}
	rooms, err := freeRooms(req.RoomType.ID, req.Arrival, req.Departure).OrderBy("number").Get(ctx)
	if err != nil {
		return models.Reservation{}, err
	}
	for _, room := range rooms {
		res, err := take(ctx, req, price, room)
		if errors.Is(err, errTaken) {
			continue // sold a moment ago: the next room
		}
		return res, err
	}
	return models.Reservation{}, ErrSoldOut
}

// errTaken is a night of the room that someone else has.
var errTaken = errors.New("booking: the room is taken")

// take books one room, all of its nights or none.
func take(ctx context.Context, req Request, price Price, room models.Room) (models.Reservation, error) {
	return db.TransactionValueWithAttempts(ctx, 5, func(ctx context.Context) (models.Reservation, error) {
		guest, err := guestFor(ctx, req)
		if err != nil {
			return models.Reservation{}, err
		}
		res := models.Reservation{
			HotelID: req.RoomType.HotelID, GuestID: guest.ID, RoomTypeID: req.RoomType.ID, RoomID: room.ID,
			Reference: reference(), Token: rand.Text(),
			Arrival: req.Arrival, Departure: req.Departure, Nights: int64(req.Arrival.DaysUntil(req.Departure)),
			Guests: req.Guests, Status: models.Confirmed, Source: req.Source,
			RatePlanID: price.Plan.ID, RoomTotal: price.Room, Discount: price.Discount, ExtrasTotal: price.Extras, Total: price.Total,
			Note: req.Note,
		}
		if price.Offer != nil {
			res.OfferID = &price.Offer.ID
		}
		if err := model.Create(ctx, &res); err != nil {
			return models.Reservation{}, err
		}
		if err := sellNights(ctx, res, price.Nights); err != nil {
			return models.Reservation{}, err
		}
		for _, line := range price.Lines {
			if err := addLine(ctx, res, line); err != nil {
				return models.Reservation{}, err
			}
		}
		if res.Arrival == date.Today(ctx) { // housekeeping is told that somebody waits
			if _, err := model.Query[models.Cleaning]().WhereEq("room_id", room.ID).WhereNe("state", models.CleaningDone).
				Update(ctx, db.Values{"urgent": true}); err != nil {
				return models.Reservation{}, err
			}
		}
		// Last, as a popular code is one row that everyone waits for.
		return res, useOffer(ctx, price.Offer)
	})
}

// sellNights writes a row for each night. The nights go in date order, so
// two stays that overlap wait for each other instead of locking up.
func sellNights(ctx context.Context, res models.Reservation, prices []int64) error {
	rows := make([]db.Values, 0, res.Nights)
	for i, price := range prices {
		rows = append(rows, db.Values{
			"hotel_id": res.HotelID, "room_id": res.RoomID, "room_type_id": res.RoomTypeID,
			"reservation_id": res.ID, "night": res.Arrival.AddDays(i), "price": price,
		})
	}
	err := db.Table("room_nights").Insert(ctx, rows...)
	if db.FailureOf(err) == db.UniqueViolation {
		return errTaken
	}
	return err
}

func addLine(ctx context.Context, res models.Reservation, line Line) error {
	return model.Create(ctx, &models.ReservationExtra{HotelID: res.HotelID, ReservationID: res.ID, ExtraID: line.Extra.ID,
		Name: line.Extra.Name, Quantity: line.Quantity, Price: line.Extra.Price, Total: line.Total})
}

// useOffer counts a use of the code, if one is left: the count and its
// limit are compared in the database, in the same breath.
func useOffer(ctx context.Context, offer *models.Offer) error {
	if offer == nil {
		return nil
	}
	n, err := model.Query[models.Offer]().WhereEq("id", offer.ID).
		WhereRaw("(max_uses is null or uses < max_uses)").Update(ctx, db.Values{"uses": db.Raw("uses + 1")})
	if err == nil && n == 0 {
		return ErrOfferSpent
	}
	return err
}

// AddExtra puts an extra on a stay that is to come or under way.
func AddExtra(ctx context.Context, id int64, extra models.Extra) error {
	return db.TransactionWithAttempts(ctx, 5, func(ctx context.Context) error {
		res, err := model.Query[models.Reservation]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if res.Status != models.Confirmed && res.Status != models.InHouse {
			return ErrNotActive
		}
		line := LineOf(extra, res.Nights, res.Guests)
		if err := addLine(ctx, res, line); err != nil {
			return err
		}
		return model.Update(ctx, &res, db.Values{"extras_total": res.ExtrasTotal + line.Total, "total": res.Total + line.Total})
	})
}

// guestFor finds the guest by email or adds them. A known guest's details
// stay as they are: anyone can type anyone's address on the site.
func guestFor(ctx context.Context, req Request) (models.Guest, error) {
	guest, _, err := model.FirstOrCreate[models.Guest](ctx,
		db.Values{"hotel_id": req.RoomType.HotelID, "email": strings.ToLower(strings.TrimSpace(req.Email))},
		db.Values{"name": req.Name, "phone": req.Phone, "country": req.Country})
	return guest, err
}

// Cancel ends a reservation that has not begun and puts its nights back on
// sale.
func Cancel(ctx context.Context, id int64) error {
	return db.TransactionWithAttempts(ctx, 5, func(ctx context.Context) error {
		res, err := model.Find[models.Reservation](ctx, id)
		if err != nil {
			return err
		}
		n, err := model.Query[models.Reservation]().WhereEq("id", id).WhereEq("status", models.Confirmed).
			Update(ctx, db.Values{"status": models.Cancelled, "cancelled_at": date.Now(ctx)})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotActive
		}
		if _, err = db.Table("room_nights").WhereEq("reservation_id", id).Delete(ctx); err != nil || res.OfferID == nil {
			return err
		}
		_, err = model.Query[models.Offer]().WhereEq("id", *res.OfferID).WhereGt("uses", 0).Update(ctx, db.Values{"uses": db.Raw("uses - 1")})
		return err
	})
}

// letters leave out what reads alike on paper and on the phone.
const letters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// reference is a code a guest can read out: "SV-7K2M9Q".
func reference() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	for i, v := range b {
		b[i] = letters[int(v)%len(letters)]
	}
	return "SV-" + string(b)
}
