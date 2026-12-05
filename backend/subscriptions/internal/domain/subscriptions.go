package domain

import "time"

type Subscription struct {
	ID           uint
	UserID       int
	Name         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    time.Time
	DisplayUntil time.Time
	RepeatInDays uint
	IsEndless    bool
}
