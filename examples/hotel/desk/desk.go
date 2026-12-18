// Package desk is a day at the hotel: guests come and go, pay, and change
// rooms; rooms are cleaned and repaired. The panel's buttons call it, and it
// alone changes where a stay, a room or a payment stands.
//
// Two people often do the same thing at once: two clerks take the same
// payment, two housekeepers start the same room. Each function first locks
// the row it is about, then looks, then writes, so the second of them sees
// what the first one did.
package desk

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"hotel/booking"
	"hotel/models"
)

// What the desk is told. The words are for staff.
const (
	ErrNotDue      booking.Refusal = "Only a confirmed stay whose dates have begun can be checked in."
	ErrNotInHouse  booking.Refusal = "This guest is not in the house."
	ErrStillHere   booking.Refusal = "The last guest has not left this room yet."
	ErrNotReady    booking.Refusal = "This room is not cleaned yet. Have it finished, or move the guest to another."
	ErrOutOfOrder  booking.Refusal = "This room is out of service. Move the guest to another."
	ErrSameRoom    booking.Refusal = "The guest is in this room already."
	ErrTooSmall    booking.Refusal = "This room does not sleep that many guests."
	ErrRoomTaken   booking.Refusal = "Someone else has this room on one of these nights."
	ErrOver        booking.Refusal = "This stay is over."
	ErrAmount      booking.Refusal = "Give an amount above zero."
	ErrNothingOwed booking.Refusal = "Nothing is left to pay."
	ErrTaskTaken   booking.Refusal = "Someone else is cleaning this room."
	ErrTaskDone    booking.Refusal = "This room is done already."
	ErrFixed       booking.Refusal = "This has been repaired already."
)

// in runs fn in a transaction, again if the database had to give way to
// another one.
func in(ctx context.Context, fn func(ctx context.Context) error) error {
	return db.TransactionWithAttempts(ctx, 8, fn)
}

func locked[T any](ctx context.Context, id int64) (T, error) {
	return model.Query[T]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// Owed is what a guest still has to pay. A stay that is cancelled or over
// owes nothing.
func Owed(res models.Reservation) int64 {
	if res.Status == models.Confirmed || res.Status == models.InHouse {
		return res.Total - res.Paid
	}
	return 0
}

// CheckIn lets a guest into their room, if it is ready for them.
func CheckIn(ctx context.Context, id int64) error {
	return in(ctx, func(ctx context.Context) error {
		res, err := locked[models.Reservation](ctx, id)
		if err != nil {
			return err
		}
		today := date.Today(ctx)
		if res.Status != models.Confirmed || res.Arrival.After(today) || !res.Departure.After(today) {
			return ErrNotDue
		}
		room, err := locked[models.Room](ctx, res.RoomID)
		if err != nil {
			return err
		}
		if err := mayEnter(ctx, room); err != nil {
			return err
		}
		return model.Update(ctx, &res, db.Values{"status": models.InHouse})
	})
}

// mayEnter says why a guest cannot have the room right now, or nil.
func mayEnter(ctx context.Context, room models.Room) error {
	if !room.InService {
		return ErrOutOfOrder
	}
	n, err := model.Query[models.Reservation]().WhereEq("room_id", room.ID).WhereEq("status", models.InHouse).Count(ctx)
	switch {
	case err != nil:
		return err
	case n > 0:
		return ErrStillHere
	case room.State != models.RoomReady:
		return ErrNotReady
	}
	return nil
}

// Move gives a guest another room for the nights that are left. What they
// pay does not change.
func Move(ctx context.Context, id, roomID int64) error {
	return in(ctx, func(ctx context.Context) error {
		res, err := locked[models.Reservation](ctx, id)
		if err != nil {
			return err
		}
		if res.Status != models.Confirmed && res.Status != models.InHouse {
			return ErrOver
		}
		room, err := locked[models.Room](ctx, roomID)
		if err != nil {
			return err
		}
		kind, err := model.Find[models.RoomType](ctx, room.RoomTypeID)
		if err != nil {
			return err
		}
		switch {
		case room.HotelID != res.HotelID:
			return ErrOutOfOrder // another house's room: the panel never offers one
		case room.ID == res.RoomID:
			return ErrSameRoom
		case !room.InService:
			return ErrOutOfOrder
		case kind.Sleeps < res.Guests:
			return ErrTooSmall
		}
		if res.Status == models.InHouse { // they carry their bags over now
			if err := mayEnter(ctx, room); err != nil {
				return err
			}
		}
		from := res.Arrival
		if today := date.Today(ctx); from.Before(today) {
			from = today
		}
		_, err = db.Table("room_nights").WhereEq("reservation_id", res.ID).WhereGe("night", from).
			Update(ctx, db.Values{"room_id": room.ID, "room_type_id": room.RoomTypeID})
		if db.FailureOf(err) == db.UniqueViolation {
			return ErrRoomTaken
		}
		if err != nil {
			return err
		}
		old := res.RoomID
		if err := model.Update(ctx, &res, db.Values{"room_id": room.ID}); err != nil {
			return err
		}
		if res.Status == models.InHouse {
			return needsCleaning(ctx, old)
		}
		return nil
	})
}

// CheckOut closes a stay that is paid: the room goes to housekeeping, the
// nights that are left go back on sale, and the guest gets an invoice.
func CheckOut(ctx context.Context, id int64) (models.Invoice, error) {
	var invoice models.Invoice
	err := in(ctx, func(ctx context.Context) error {
		res, err := locked[models.Reservation](ctx, id)
		if err != nil {
			return err
		}
		if res.Status != models.InHouse {
			return ErrNotInHouse
		}
		if owed := Owed(res); owed > 0 {
			return booking.Refusal(euros(owed) + " is still to pay.")
		}
		values := db.Values{"status": models.Departed}
		if today := date.Today(ctx); today.Before(res.Departure) {
			if _, err := db.Table("room_nights").WhereEq("reservation_id", res.ID).WhereGe("night", today).Delete(ctx); err != nil {
				return err
			}
			// A stay is a night at least, even for one who leaves at once.
			left := max(1, res.Arrival.DaysUntil(today))
			values["departure"], values["nights"] = res.Arrival.AddDays(left), left
		}
		if err := model.Update(ctx, &res, values); err != nil {
			return err
		}
		if err := needsCleaning(ctx, res.RoomID); err != nil {
			return err
		}
		invoice, err = issue(ctx, res)
		return err
	})
	return invoice, err
}

// issue gives the stay the house's next invoice number. Counting up holds
// the house's row until the end, so the numbers have no gap and no double,
// also when a check-out fails half way: its number goes back with the rest.
//
// It is an update and not a FOR UPDATE: every row that names the house
// (a room to clean, a booking) holds a light lock on it in PostgreSQL, which
// FOR UPDATE would wait for while those wait for it.
func issue(ctx context.Context, res models.Reservation) (models.Invoice, error) {
	if _, err := model.Query[models.Hotel]().WhereEq("id", res.HotelID).Update(ctx, db.Values{"invoices": db.Raw("invoices + 1")}); err != nil {
		return models.Invoice{}, err
	}
	number, err := model.Query[models.Hotel]().WhereEq("id", res.HotelID).Value[int64](ctx, "invoices")
	if err != nil {
		return models.Invoice{}, err
	}
	invoice := models.Invoice{HotelID: res.HotelID, ReservationID: res.ID, Number: number, Day: date.Today(ctx), Total: res.Total}
	return invoice, model.Create(ctx, &invoice)
}

// Pay takes a payment, all that is owed when amount is 0.
func Pay(ctx context.Context, id, amount int64, method, reference string, by int64) (models.Payment, error) {
	var p models.Payment
	err := in(ctx, func(ctx context.Context) error {
		res, err := locked[models.Reservation](ctx, id)
		if err != nil {
			return err
		}
		if res.Status != models.Confirmed && res.Status != models.InHouse {
			return ErrOver
		}
		owed := Owed(res)
		take := amount
		if take == 0 {
			take = owed
		}
		switch {
		case take < 0:
			return ErrAmount
		case owed <= 0:
			return ErrNothingOwed
		case take > owed:
			return booking.Refusal("Only " + euros(owed) + " is left to pay.")
		}
		p = models.Payment{HotelID: res.HotelID, ReservationID: res.ID, UserID: by, Amount: take, Method: method, Reference: reference}
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
		return model.Update(ctx, &res, db.Values{"paid": res.Paid + take})
	})
	return p, err
}

// Refund gives money back, never more than was paid.
func Refund(ctx context.Context, id, amount int64, method, why string, by int64) error {
	return in(ctx, func(ctx context.Context) error {
		res, err := locked[models.Reservation](ctx, id)
		if err != nil {
			return err
		}
		switch {
		case amount <= 0:
			return ErrAmount
		case amount > res.Paid:
			return booking.Refusal("Only " + euros(res.Paid) + " has been paid.")
		}
		if err := model.Create(ctx, &models.Payment{HotelID: res.HotelID, ReservationID: res.ID, UserID: by, Amount: -amount, Method: method, Reference: why}); err != nil {
			return err
		}
		return model.Update(ctx, &res, db.Values{"paid": res.Paid - amount})
	})
}

// needsCleaning sends a room someone has left to housekeeping. The room's
// row is locked, so it gets one task, not two.
func needsCleaning(ctx context.Context, roomID int64) error {
	room, err := locked[models.Room](ctx, roomID)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &room, db.Values{"state": models.RoomToClean}); err != nil {
		return err
	}
	urgent, err := arrivesToday(ctx, room.ID)
	if err != nil {
		return err
	}
	// A room being tidied for a guest who then leaves needs all of it.
	n, err := model.Query[models.Cleaning]().WhereEq("room_id", room.ID).WhereNe("state", models.CleaningDone).
		Update(ctx, db.Values{"kind": models.AfterGuest, "urgent": urgent})
	if err != nil || n > 0 {
		return err
	}
	return model.Create(ctx, &models.Cleaning{HotelID: room.HotelID, RoomID: room.ID, Day: date.Today(ctx), Kind: models.AfterGuest, State: models.CleaningToDo, Urgent: urgent})
}

// arrivesToday tells whether a guest is waiting for the room.
func arrivesToday(ctx context.Context, roomID int64) (bool, error) {
	n, err := model.Query[models.Reservation]().WhereEq("room_id", roomID).WhereEq("status", models.Confirmed).WhereLe("arrival", date.Today(ctx)).Count(ctx)
	return n > 0, err
}

// StartCleaning puts a housekeeper's name on a room.
func StartCleaning(ctx context.Context, id, by int64) error {
	return in(ctx, func(ctx context.Context) error {
		task, err := locked[models.Cleaning](ctx, id)
		if err != nil {
			return err
		}
		switch {
		case task.State == models.CleaningDone:
			return ErrTaskDone
		case task.State == models.CleaningUnderWay && (task.UserID == nil || *task.UserID != by):
			return ErrTaskTaken
		case task.State == models.CleaningUnderWay:
			return nil
		}
		return model.Update(ctx, &task, db.Values{"state": models.CleaningUnderWay, "user_id": by, "started_at": date.Now(ctx)})
	})
}

// FinishCleaning marks a room done. One that a guest had left is ready for
// the next.
func FinishCleaning(ctx context.Context, id, by int64) error {
	return in(ctx, func(ctx context.Context) error {
		task, err := locked[models.Cleaning](ctx, id)
		if err != nil {
			return err
		}
		switch {
		case task.State == models.CleaningDone:
			return ErrTaskDone
		case task.State == models.CleaningUnderWay && task.UserID != nil && *task.UserID != by:
			return ErrTaskTaken
		}
		now := date.Now(ctx)
		values := db.Values{"state": models.CleaningDone, "user_id": by, "finished_at": now}
		if task.StartedAt == nil {
			values["started_at"] = now
		}
		if err := model.Update(ctx, &task, values); err != nil {
			return err
		}
		if task.Kind != models.AfterGuest {
			return nil
		}
		_, err = model.Query[models.Room]().WhereEq("id", task.RoomID).Update(ctx, db.Values{"state": models.RoomReady})
		return err
	})
}

// Report writes down a fault. One that blocks its room takes it off sale.
func Report(ctx context.Context, fault *models.Fault) error {
	fault.State = models.FaultOpen
	return in(ctx, func(ctx context.Context) error {
		f := *fault
		f.Blocks = f.Blocks && f.RoomID != nil
		if f.Blocks { // before the fault names the room, for the reason at issue
			room, err := locked[models.Room](ctx, *f.RoomID)
			if err != nil {
				return err
			}
			if err := model.Update(ctx, &room, db.Values{"in_service": false}); err != nil {
				return err
			}
		}
		if err := model.Create(ctx, &f); err != nil {
			return err
		}
		*fault = f
		return nil
	})
}

// Repair closes a fault. When nothing else is wrong with a blocked room it
// goes back on sale, by way of housekeeping.
func Repair(ctx context.Context, id int64) error {
	return in(ctx, func(ctx context.Context) error {
		fault, err := locked[models.Fault](ctx, id)
		if err != nil {
			return err
		}
		if fault.State == models.FaultFixed {
			return ErrFixed
		}
		if fault.RoomID != nil { // the room first, so that two repairs of it take turns
			if _, err := locked[models.Room](ctx, *fault.RoomID); err != nil {
				return err
			}
		}
		if err := model.Update(ctx, &fault, db.Values{"state": models.FaultFixed, "fixed_at": date.Now(ctx)}); err != nil {
			return err
		}
		if !fault.Blocks {
			return nil
		}
		left, err := model.Query[models.Fault]().WhereEq("room_id", *fault.RoomID).WhereEq("state", models.FaultOpen).WhereEq("blocks", true).Count(ctx)
		if err != nil || left > 0 {
			return err
		}
		if _, err := model.Query[models.Room]().WhereEq("id", *fault.RoomID).Update(ctx, db.Values{"in_service": true}); err != nil {
			return err
		}
		return needsCleaning(ctx, *fault.RoomID)
	})
}

// Day is what Morning did.
type Day struct{ NoShows, Tidy int }

// Morning starts the day in every house, once however often it runs: a
// guest who was expected before today and never came is a no-show, whose
// nights from today on are sold again, and every room whose guest stays on
// is to be tidied.
func Morning(ctx context.Context) (Day, error) {
	var done Day
	today := date.Today(ctx)
	late, err := model.Query[models.Reservation]().WhereEq("status", models.Confirmed).WhereLt("arrival", today).OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return done, err
	}
	for _, id := range late {
		err := in(ctx, func(ctx context.Context) error {
			res, err := locked[models.Reservation](ctx, id)
			if err != nil || res.Status != models.Confirmed {
				return err // they came in the meantime
			}
			if _, err := db.Table("room_nights").WhereEq("reservation_id", id).WhereGe("night", today).Delete(ctx); err != nil {
				return err
			}
			return model.Update(ctx, &res, db.Values{"status": models.NoShow})
		})
		if err != nil {
			return done, err
		}
		done.NoShows++
	}
	stays, err := model.Query[models.Reservation]().WhereEq("status", models.InHouse).WhereLt("arrival", today).WhereGt("departure", today).OrderBy("id").Get(ctx)
	if err != nil {
		return done, err
	}
	for _, res := range stays {
		err := in(ctx, func(ctx context.Context) error {
			if _, err := locked[models.Room](ctx, res.RoomID); err != nil {
				return err
			}
			n, err := model.Query[models.Cleaning]().WhereEq("room_id", res.RoomID).WhereEq("day", today).Count(ctx)
			if err != nil || n > 0 {
				return err
			}
			done.Tidy++
			return model.Create(ctx, &models.Cleaning{HotelID: res.HotelID, RoomID: res.RoomID, Day: today, Kind: models.DuringStay, State: models.CleaningToDo})
		})
		if err != nil {
			return done, err
		}
	}
	return done, nil
}

// euros writes cents as "€1,450.00".
func euros(cents int64) string {
	s := strconv.FormatInt(cents/100, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return fmt.Sprintf("€%s.%02d", s, cents%100)
}
