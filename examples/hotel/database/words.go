package database

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"hotel/models"
)

// said is a review's words before a guest signs them.
type said struct {
	rating      int64
	title, text string
}

// letters are what guests of each house wrote: most of them glad, some
// not, a few cross. The house answers some.
var letters = map[string][]said{
	"pilot": {
		{5, "We watched the boats go out at five", "The room looks straight down the harbour. We left the curtains open and woke to the pilot boat leaving, lights still on. Breakfast was smoked fish and a pot of coffee that never ran out."},
		{5, "The quietest night in years", "Thick walls, a heavy bed and only the foghorn now and then. Ask for a room on the top floor: you can see the whole bay from the bath."},
		{4, "Lovely, but bring a jumper", "Everything we hoped for. The sea wind finds its way in through the old windows, so the extra blanket in the wardrobe was welcome. Dinner was the best fish of our trip."},
		{5, "The desk knew the tides", "We wanted to walk out to the rocks and the woman at the desk wrote the low tide on a card for us. Small things like that, all weekend."},
		{4, "Good, the stairs less so", "There is no lift, which you are told, and the stairs are steep. Our room was worth the climb; my mother's knee did not think so."},
		{3, "Fine room, slow dinner", "The room was lovely and very clean. On Saturday the dining room was full and we waited forty minutes for the main course."},
		{5, "Like sleeping inside a lighthouse", "My children talked about it for weeks. They were allowed up to the old lookout and shown the signal book from 1931."},
		{2, "Noisy on a Friday", "A wedding party in the bar until after one. The staff were kind about it, but we came for the quiet."},
	},
	"press": {
		{5, "Ink on the walls, in the best way", "The old type cases are still in the hall and the rooms smell faintly of paper. We found a book of poems printed downstairs in 1898 on the bedside table."},
		{5, "The town at our door", "Two minutes to the old square, five to the tram, and still quiet at night. The late breakfast until eleven suited us exactly."},
		{4, "A real character of a place", "Wooden floors that talk when you walk, which we loved. Light sleepers should ask for a room away from the depot side; the first tram is at 5:40."},
		{5, "The night bar", "We sat up with the night porter and a glass of the house red while he told us how the presses ran all night when the paper still came out here."},
		{3, "Small room for the price", "The double on the second floor was smaller than the photographs suggest. Comfortable, well kept, but tight for two suitcases."},
		{4, "Coffee worth the stay", "They roast it two streets away. Beds firm, showers hot, staff who actually recommend places they eat themselves."},
		{1, "Our booking was lost", "We arrived late and the room we booked was given to someone else. They found us another one, and took a night off, but it was not the evening we planned."},
		{5, "Came for a night, stayed three", "We meant to pass through. The town and this house kept us."},
	},
	"weather": {
		{5, "Above the cloud at breakfast", "The valley was full of cloud and we sat in the sun above it with porridge and cream. Nothing I write here will do it justice."},
		{5, "The telescope night", "On clear nights the old dome is opened for guests. We saw the rings of Saturn with our own eyes, then slept like stones."},
		{4, "Worth the road", "The last twenty minutes of the drive are slow and steep, and the road is closed in heavy snow, which they tell you. Up top it is another world."},
		{5, "Warm in every sense", "A storm came in on our second day. We spent it by the stove with books from the library and the staff kept bringing soup."},
		{3, "Beautiful, but remote", "There is nothing within an hour, so you eat what the kitchen makes. It was good, but the same menu three nights running felt long."},
		{4, "Thin air, thick duvets", "I had a light headache the first evening; the desk had tea for it ready. The rooms are simple and very warm."},
		{2, "Fog for three days", "Not their fault, of course, but we saw nothing. A cheaper rate for the cloudy days would have been fair."},
		{5, "The walk to the summit cross", "They pack you a lunch and a map. We were back by four, frozen and happy, and the sauna was already warm."},
	},
	"candle": {
		{5, "Dinner among the vines", "They set a table at the end of a row of vines for us with candles in jars. The wine was from the hill we were looking at."},
		{5, "The barn has been loved", "Old beams, lime walls, linen that smells of the garden. You can tell people have cared for this place for a long time."},
		{4, "Bring a torch", "The paths between the barn and the cottages are dark at night, on purpose, for the stars. A torch in the room would help."},
		{5, "The harvest week", "We came for the last week of the harvest and were allowed to pick a morning. My hands were purple for days."},
		{3, "Lovely, but the wifi", "If you need to work, this is not the place. We knew that, more or less, and it was still harder than we thought."},
		{4, "Slow in the best way", "Breakfast is when you wake up, dinner when the kitchen rings the bell. It took us a day to stop looking at our watches."},
		{5, "Our anniversary", "They had read the note on our booking: there was a bottle and two candles in the room, and a card from the kitchen."},
		{2, "Wasps at breakfast", "In late summer the terrace is lovely and full of wasps. Inside was full. Something to plan for."},
	},
}

// answers are what a house writes under a review, by its mark.
var answers = map[bool][]string{
	true: {
		"Thank you for writing. We have read it out at the staff table.",
		"We are glad. Come back in another season: the house changes with them.",
		"Thank you. The kitchen asked us to say they would make it again for you any time.",
	},
	false: {
		"Thank you for telling us, and we are sorry. We have talked about it as a team and changed how we do it.",
		"You are right, and it should not have happened. Please write to us directly next time you plan a stay.",
		"We hear you. It is not the evening we want anyone to have here.",
	},
}

// questions are what visitors ask before they book.
var questions = []struct{ name, email, dates, text string }{
	{"Maren Holt", "maren.h@example.net", "A weekend in May", "Can we bring our dog? He is small and very quiet."},
	{"Tomas Brandt", "tbrandt@example.org", "", "Is there a room with two separate beds on the ground floor? My father cannot manage stairs."},
	{"Ines Varga", "ines@example.com", "14 to 17 June", "We arrive on the last train, at about midnight. Is someone at the desk then?"},
	{"Paul Okafor", "paul.okafor@example.net", "", "Do you have a cot for a one-year-old, and is it extra?"},
	{"Lena Ruiz", "lena.r@example.org", "The first week of August", "We are six friends. Could we have three rooms next to each other?"},
	{"Hugo Lindqvist", "hugo.l@example.com", "", "Is breakfast gluten free if we ask in advance?"},
	{"Sanna Mäkelä", "sanna@example.net", "Around Easter", "Do you sell gift cards? I would like to give a night to my parents."},
	{"Ahmed Rahimi", "a.rahimi@example.org", "", "Can we park an electric car and charge it overnight?"},
	{"Clara Novak", "clara.novak@example.com", "12 October", "We would like to propose at dinner. Could you help us plan it?"},
	{"Jonas Weber", "jonas.w@example.net", "", "Is there a quiet room to work in during the day? I will have calls."},
}

var replies = []string{
	"Yes, told them it is free and asked them to mention it when booking.",
	"Offered the ground floor twin, 104. Sent the link to book it.",
	"Said yes, the night porter is there until seven. Noted on the booking.",
	"Told them we can arrange it. Waiting for their dates.",
}

// seedGuestWords writes the reviews of a share of the stays that ended,
// and a few questions sent from the house's page.
func seedGuestWords(ctx context.Context, hotel models.Hotel, rng *rand.Rand) error {
	type stay struct {
		ID        int64     `db:"id"`
		Departure date.Date `db:"departure"`
		Name      string    `db:"name"`
		Country   *string   `db:"country"`
	}
	today, now := date.Today(ctx), date.Now(ctx)
	stays, err := db.Table("reservations").Join("guests", "guests.id", "=", "reservations.guest_id").
		WhereEq("reservations.hotel_id", hotel.ID).WhereEq("reservations.status", models.Departed).
		OrderBy("reservations.departure").OrderBy("reservations.id").
		Select("reservations.id", "reservations.departure", "guests.name", "guests.country").Get[stay](ctx)
	if err != nil {
		return err
	}
	// The letters go round in a shuffled order, so neighbours differ.
	pool := letters[hotel.Theme]
	order, next := rng.Perm(len(pool)), 0
	var out []models.Review
	for _, s := range stays {
		if rng.IntN(100) >= 28 {
			continue
		}
		w := pool[order[next%len(order)]]
		next++
		signed := strings.Fields(s.Name + " ")[0]
		if s.Country != nil && *s.Country != "" {
			signed += ", " + *s.Country
		}
		written := s.Departure.In(time.UTC).Add(time.Duration(10+rng.IntN(6*24)) * time.Hour)
		if written.After(now) {
			written = now.Add(-time.Duration(1+rng.IntN(5)) * time.Hour)
		}
		r := models.Review{HotelID: hotel.ID, ReservationID: s.ID, Signed: signed, Rating: w.rating, Title: w.title, Text: w.text,
			State: models.ReviewWaiting, CreatedAt: written, UpdatedAt: written}
		if today.DaysUntil(s.Departure) < -5 { // read by now
			r.State = models.ReviewPublished
			if rng.IntN(40) == 0 {
				r.State = models.ReviewHidden
			}
			shown := written.Add(time.Duration(4+rng.IntN(40)) * time.Hour)
			r.PublishedAt, r.UpdatedAt = &shown, shown
			if glad := w.rating >= 4; !glad || rng.IntN(3) == 0 {
				answer := answers[glad][rng.IntN(len(answers[glad]))]
				r.Reply, r.RepliedAt = &answer, &shown
			}
		}
		out = append(out, r)
	}
	if err := insertAll(ctx, "reviews", out); err != nil {
		return err
	}
	return seedQuestions(ctx, hotel, rng)
}

func seedQuestions(ctx context.Context, hotel models.Hotel, rng *rand.Rand) error {
	type member struct {
		ID int64 `db:"user_id"`
	}
	staff, err := db.Table("hotel_user").WhereEq("hotel_id", hotel.ID).OrderBy("user_id").Select("user_id").Get[member](ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	out := make([]models.Inquiry, 0, len(questions))
	for i, q := range questions {
		at := now.Add(-time.Duration(2+i*31+rng.IntN(30)) * time.Hour)
		x := models.Inquiry{HotelID: hotel.ID, Name: q.name, Email: q.email, Message: q.text, State: models.InquiryNew, CreatedAt: at, UpdatedAt: at}
		if q.dates != "" {
			x.Dates = &q.dates
		}
		if i >= 3 && len(staff) > 0 { // the oldest are answered
			answer, by, when := replies[i%len(replies)], staff[rng.IntN(len(staff))].ID, at.Add(time.Duration(1+rng.IntN(5))*time.Hour)
			x.State, x.Answer, x.UserID, x.AnsweredAt, x.UpdatedAt = models.InquiryAnswered, &answer, &by, &when, when
		}
		out = append(out, x)
	}
	if err := insertAll(ctx, "inquiries", out); err != nil {
		return fmt.Errorf("questions: %w", err)
	}
	return nil
}
