package lg

import (
	"context"
	"errors"

	"go.laravel.com/rate"
)

// Limit is how many attempts a span of time allows.
type Limit = rate.Limit

// PerMinute, PerHour and PerDay are limits of max attempts in that span.
func PerMinute(max int) Limit { return rate.PerMinute(max) }
func PerHour(max int) Limit   { return rate.PerHour(max) }
func PerDay(max int) Limit    { return rate.PerDay(max) }

// Wait is how many whole seconds key must wait under limit before another
// attempt, or 0 when it may try now. It counts nothing.
func Wait(ctx context.Context, key string, limit Limit) (int, error) {
	if _, err := rate.Check(ctx, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return int(tooMany.RetryAfter.Seconds() + 0.999), nil
		}
		return 0, err
	}
	return 0, nil
}

// Left is how many attempts key has left under limit now.
func Left(ctx context.Context, key string, limit Limit) (int, error) {
	q, err := rate.Check(ctx, key, limit)
	if _, full := errors.AsType[*rate.TooManyAttemptsError](err); full {
		return 0, nil
	}
	return q.Remaining, err
}

// Hit counts one attempt of key under limit.
func Hit(ctx context.Context, key string, limit Limit) error { return rate.Hit(ctx, key, limit) }

// Clear forgets key's attempts.
func Clear(ctx context.Context, key string) error { return rate.Clear(ctx, key) }

// Throttle counts one attempt of key and fails past limit with an error
// that web.Fail answers as 429 with Retry-After.
func Throttle(ctx context.Context, key string, limit Limit) error {
	_, err := rate.Attempt(ctx, key, limit)
	return err
}
