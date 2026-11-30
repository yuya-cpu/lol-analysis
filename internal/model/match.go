package model

import "time"

type Match struct {
	ID          uint   `gorm:"primaryKey"`
	RiotMatchID string `gorm:"not null;unique"`
	Duration    int
	GameMode    string
	PlayedAt    time.Time

	PatchID uint  `gorm:"not null"`
	Patch   Patch `gorm:"foreignKey:PatchID"`

	Participants []Participant `gorm:"foreignKey:MatchID"`
}
