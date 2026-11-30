package model

import "time"

type Season struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"not null"`
	StartDate time.Time `gorm:"not null"`
	EndDate   time.Time `gorm:"not null"`

	Patches []Patch `gorm:"foreignKey:SeasonID"`
}
