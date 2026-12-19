package booking

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"hotel/models"
)

// Rates are everything a price depends on, read once: the seasons, the
// plans and the extras of a hotel. Pricing a stay is then plain arithmetic,
// the same for the site, the desk and the seeder.
type Rates struct {
	Seasons []models.Season
	Plans   []models.RatePlan
	Extras  []models.Extra
}

// LoadRates reads a hotel's rates.
func LoadRates(ctx context.Context, hotelID int64) (Rates, error) {
	var r Rates
	var err error
	if r.Seasons, err = model.Query[models.Season]().WhereEq("hotel_id", hotelID).OrderBy("id").Get(ctx); err != nil {
		return r, err
	}
	if r.Plans, err = model.Query[models.RatePlan]().WhereEq("hotel_id", hotelID).WhereEq("published", true).OrderBy("position").OrderBy("id").Get(ctx); err != nil {
		return r, err
	}
	r.Extras, err = model.Query[models.Extra]().WhereEq("hotel_id", hotelID).WhereEq("published", true).OrderBy("position").OrderBy("id").Get(ctx)
	return r, err
}

// Season is the one a night falls in, or nil. Where two overlap the shorter
// wins: a festival weekend inside the summer has the festival's price.
func (r Rates) Season(night date.Date) *models.Season {
	var best *models.Season
	for i := range r.Seasons {
		s := &r.Seasons[i]
		if night.Before(s.FirstNight) || night.After(s.LastNight) {
			continue
		}
		if best == nil || s.FirstNight.DaysUntil(s.LastNight) < best.FirstNight.DaysUntil(best.LastNight) {
			best = s
		}
	}
	return best
}

// Night is what one night costs: the room's price, moved by the season and
// then by the plan, to the whole euro.
func (r Rates) Night(t models.RoomType, plan models.RatePlan, night date.Date) int64 {
	price := t.Price
	if s := r.Season(night); s != nil {
		price = percent(price, 100+s.Percent)
	}
	return wholeEuros(percent(price, 100+plan.Percent))
}

// From is the lowest price of a night in the room, for "from €130".
func (r Rates) From(t models.RoomType) int64 {
	low := t.Price
	for _, s := range r.Seasons {
		low = min(low, percent(t.Price, 100+s.Percent))
	}
	cheapest := int64(0)
	for _, p := range r.Plans {
		cheapest = min(cheapest, p.Percent)
	}
	return wholeEuros(percent(low, 100+cheapest))
}

// Plan finds a plan on sale by its id; 0 is the first.
func (r Rates) Plan(id int64) (models.RatePlan, bool) {
	for _, p := range r.Plans {
		if p.ID == id || id == 0 {
			return p, true
		}
	}
	return models.RatePlan{}, false
}

// percent takes p hundredths of an amount, halves rounded up.
func percent(cents, p int64) int64 { return (cents*p + 50) / 100 }

func wholeEuros(cents int64) int64 { return (cents + 50) / 100 * 100 }

// Line is one extra on a stay.
type Line struct {
	Extra    models.Extra
	Quantity int64
	Total    int64
}

// Price is a stay, added up.
type Price struct {
	Plan     models.RatePlan
	Nights   []int64 // each night's price, from the arrival on
	Room     int64
	Lines    []Line
	Extras   int64
	Offer    *models.Offer
	Discount int64 // off the room, never off the extras
	Total    int64
}

// PriceOf adds up a stay. It says why when the stay cannot be sold at these
// rates: a plan no longer offered, or too few nights for the season.
func (r Rates) PriceOf(req Request, offer *models.Offer) (Price, error) {
	plan, ok := r.Plan(req.PlanID)
	if !ok {
		return Price{}, ErrPlan
	}
	if err := r.longEnough(req.Arrival, req.Departure); err != nil {
		return Price{}, err
	}
	p := Price{Plan: plan, Offer: offer}
	for night := req.Arrival; night.Before(req.Departure); night = night.AddDays(1) {
		cost := r.Night(req.RoomType, plan, night)
		p.Nights = append(p.Nights, cost)
		p.Room += cost
	}
	for _, id := range req.ExtraIDs {
		extra, ok := r.extra(id)
		if !ok {
			return Price{}, ErrExtra
		}
		line := LineOf(extra, int64(len(p.Nights)), req.Guests)
		p.Lines = append(p.Lines, line)
		p.Extras += line.Total
	}
	if offer != nil {
		if int64(len(p.Nights)) < offer.MinNights {
			return Price{}, Refusal(fmt.Sprintf("The code %s is for stays of %d nights or more.", offer.Code, offer.MinNights))
		}
		p.Discount = percent(p.Room, offer.Percent)
	}
	p.Total = p.Room - p.Discount + p.Extras
	return p, nil
}

func (r Rates) extra(id int64) (models.Extra, bool) {
	for _, e := range r.Extras {
		if e.ID == id {
			return e, true
		}
	}
	return models.Extra{}, false
}

// longEnough checks the shortest stay of the season the guest arrives in.
func (r Rates) longEnough(arrival, departure date.Date) error {
	if s := r.Season(arrival); s != nil && int64(arrival.DaysUntil(departure)) < s.MinNights {
		return Refusal(fmt.Sprintf("%s: stays of %d nights or more.", s.Name, s.MinNights))
	}
	return nil
}

// LineOf is an extra for a stay of so many nights and guests.
func LineOf(e models.Extra, nights, guests int64) Line {
	quantity := int64(1)
	switch e.Per {
	case models.PerNight:
		quantity = nights
	case models.PerGuest:
		quantity = guests
	case models.PerGuestNight:
		quantity = guests * nights
	}
	return Line{Extra: e, Quantity: quantity, Total: e.Price * quantity}
}

// FindOffer finds the offer a guest typed the code of, or says that the
// code does not work. An empty code is no offer.
func FindOffer(ctx context.Context, hotelID int64, code string) (*models.Offer, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, nil
	}
	today := date.Today(ctx)
	found, err := model.Query[models.Offer]().WhereEq("hotel_id", hotelID).WhereEq("code", code).WhereEq("active", true).Limit(1).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 || today.Before(found[0].FirstDay) || today.After(found[0].LastDay) {
		return nil, ErrOffer
	}
	if o := found[0]; o.MaxUses != nil && o.Uses >= *o.MaxUses {
		return nil, ErrOfferSpent
	}
	return &found[0], nil
}
