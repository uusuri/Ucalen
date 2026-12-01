package domain

import "time"

type Subscription struct {
	ID                       uint      `json:"id" gorm:"primary key"`
	UserID                   int       `json:"userId" gorm:"foreign key"`
	Name                     string    `json:"name" gorm:"not null"`
	CreatedAt                time.Time `json:"creationTumestamp" gorm:"not null"`
	UpdatedAt                time.Time `json:"updatedAt"`
	DeletedAt                time.Time `json:"deletedAt"`
	RepeatFrequencyTimestamp time.Time `json:"repeatFrequencyTimestamp"`
	DeleteTimestamp          time.Time `json:"deleteTimestamp"`
	IsEndless                bool      `json:"isEndless"`
}
