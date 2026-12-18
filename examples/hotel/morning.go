package main

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/schedule"

	"hotel/desk"
)

// morning is `go run . hotel:morning`: what the night clerk used to do at
// five. Running it twice does nothing more.
type morning struct{}

func (morning) Name() string { return "hotel:morning" }

func (morning) Description() string {
	return "Start the day: mark no-shows and list the rooms to tidy"
}

func (morning) Run(ctx context.Context, c *console.Console) error {
	day, err := desk.Morning(ctx)
	if err != nil {
		return err
	}
	c.Successf("%d no-shows, %d rooms to tidy.", day.NoShows, day.Tidy)
	return nil
}

// timetable runs the morning at five past five by the server's clock, the one that
// says which day it is everywhere else in the app. The scheduler itself
// counts in UTC, so it looks every hour. Five past, so it never shares a
// minute with the panel's own hourly clean-up.
func timetable(_ context.Context, s *schedule.Schedule) {
	s.Call("morning", func(ctx context.Context) error {
		_, err := desk.Morning(ctx)
		return err
	}).HourlyAt(5).When(func(ctx context.Context) (bool, error) {
		return date.Now(ctx).Hour() == 5, nil
	}).OnOneRunner()
}
