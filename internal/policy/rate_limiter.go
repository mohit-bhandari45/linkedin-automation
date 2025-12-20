package policy

import (
	"errors"
	"time"
)

type RateLimiter struct {
	MaxPerDay int
	CountToday int
	LastActionAt time.Time
	CoolDown time.Duration
	Day int
}

func NewRateLimiter(maxPerDay int, coolDown time.Duration) *RateLimiter {
	return &RateLimiter{
		MaxPerDay: maxPerDay,
		CoolDown: coolDown,
		Day: time.Now().Day(),
	}
}

func (r *RateLimiter) Allow() error {
	now := time.Now()

	if now.Day() != r.Day {
		r.Day = now.Day()
		r.CountToday = 0
	}

	if r.CountToday >= r.MaxPerDay {
		return errors.New("daily limit reached")
	}

	if !r.LastActionAt.IsZero() && now.Sub(r.LastActionAt) < r.CoolDown {
		return errors.New("cooldown active")
	}

	// Don't increment here - wait for RecordAction() after success
	return nil
}

// RecordAction records that an action was successfully completed
func (r *RateLimiter) RecordAction() {
	now := time.Now()
	r.CountToday++
	r.LastActionAt = now
}