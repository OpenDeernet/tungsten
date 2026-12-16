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

// Take counts one attempt of key, or answers how many whole seconds it must
// wait and counts nothing. Looking and counting are one step, so of many
// requests sent together only as many pass as limit allows. A guess takes
// its attempt before it is checked; a right one gives them back with Clear.
func Take(ctx context.Context, key string, limit Limit) (wait int, err error) {
	if _, err := rate.Attempt(ctx, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return int(tooMany.RetryAfter.Seconds() + 0.999), nil
		}
		return 0, err
	}
	return 0, nil
}

// Wait is how many whole seconds key must wait under limit before another
// attempt, or 0 when it may try now. It counts nothing: requests sent
// together all get the same answer, so a limit that rests on it alone lets a
// burst through. Guesses go through Take.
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
