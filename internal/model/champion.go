package model

type Champion struct {
	ID       uint   `gorm:"primaryKey"`
	RiotID   string `gorm:"not null;unique"`
	Name     string `gorm:"not null"`
	NameJa   string
	ImageURL string
}
