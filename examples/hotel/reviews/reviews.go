// Package reviews keeps what guests write after a stay: one review for each
// stay, by the guest who stayed, read by the house before the site shows
// it. The site and the panel both go through here.
package reviews

import (
	"context"
	"math"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"hotel/booking"
	"hotel/models"
)

// Why a review is turned down, in words for the guest.
const (
	ErrNotYet   booking.Refusal = "You can write about your stay once you have left."
	ErrWritten  booking.Refusal = "You have written about this stay already. Thank you."
	ErrTooLate  booking.Refusal = "It has been more than a year since this stay."
	ErrNotFound booking.Refusal = "This review is no longer here."
)

// Window is how long after leaving a guest may write.
const Window = 365

// Words are what the guest sends.
type Words struct {
	Signed string
	Rating int64
	Title  string
	Text   string
}

// MayWrite tells whether the stay can still be written about, apart from
// having been already.
func MayWrite(ctx context.Context, res models.Reservation) error {
	if res.Status != models.Departed {
		return ErrNotYet
	}
	if res.Departure.AddDays(Window).Before(date.Today(ctx)) {
		return ErrTooLate
	}
	return nil
}

// Write keeps a guest's review of their stay, to be read by the house.
func Write(ctx context.Context, res models.Reservation, w Words) (models.Review, error) {
	if err := MayWrite(ctx, res); err != nil {
		return models.Review{}, err
	}
	review := models.Review{
		HotelID: res.HotelID, ReservationID: res.ID, Signed: strings.TrimSpace(w.Signed), Rating: min(max(w.Rating, 1), 5),
		Title: strings.TrimSpace(w.Title), Text: strings.TrimSpace(w.Text), State: models.ReviewWaiting,
	}
	err := model.Create(ctx, &review)
	if db.FailureOf(err) == db.UniqueViolation {
		return models.Review{}, ErrWritten
	}
	return review, err
}

// Of is the stay's review, if the guest has written one.
func Of(ctx context.Context, reservation int64) (*models.Review, error) {
	found, err := model.Query[models.Review]().WhereEq("reservation_id", reservation).Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

// Publish shows reviews on the site. It keeps the day each was first shown.
func Publish(ctx context.Context, ids ...int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		if _, err := model.Query[models.Review]().WhereIn("id", ids).WhereNull("published_at").Update(ctx, db.Values{"published_at": now}); err != nil {
			return err
		}
		_, err := model.Query[models.Review]().WhereIn("id", ids).Update(ctx, db.Values{"state": models.ReviewPublished, "updated_at": now})
		return err
	})
}

// Hide takes reviews off the site; they are kept.
func Hide(ctx context.Context, ids ...int64) error {
	_, err := model.Query[models.Review]().WhereIn("id", ids).Update(ctx, db.Values{"state": models.ReviewHidden, "updated_at": date.Now(ctx)})
	return err
}

// Reply sets the house's answer, shown under the review. An empty one
// takes it away.
func Reply(ctx context.Context, id int64, text string) error {
	values := db.Values{"reply": nil, "replied_at": nil, "updated_at": date.Now(ctx)}
	if text = strings.TrimSpace(text); text != "" {
		values["reply"], values["replied_at"] = text, date.Now(ctx)
	}
	n, err := model.Query[models.Review]().WhereEq("id", id).Update(ctx, values)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// Summary is what a house's published reviews come to.
type Summary struct {
	Count   int64
	Average float64 // to one decimal
}

// Stars is the average rounded to whole stars, for drawing them.
func (s Summary) Stars() int { return int(math.Round(s.Average)) }

// Shown are a house's newest published reviews, and what all of them come to.
func Shown(ctx context.Context, hotel int64, limit int) ([]models.Review, Summary, error) {
	published := func() *db.Query {
		return db.Table("reviews").WhereEq("hotel_id", hotel).WhereEq("state", models.ReviewPublished)
	}
	var s Summary
	n, err := published().Count(ctx)
	if err != nil || n == 0 {
		return nil, s, err
	}
	sum, err := published().Sum[int64](ctx, "rating")
	if err != nil {
		return nil, s, err
	}
	s.Count, s.Average = int64(n), math.Round(float64(sum)*10/float64(n))/10
	list, err := model.Query[models.Review]().WhereEq("hotel_id", hotel).WhereEq("state", models.ReviewPublished).
		OrderByDesc("published_at").OrderByDesc("id").Limit(limit).Get(ctx)
	return list, s, err
}
