package model

type Item struct {
	ID        uint   `gorm:"primaryKey"`
	RiotID    string `gorm:"not null;unique"`
	Name      string `gorm:"not null"`
	ImageURL  string
	Category  string
	TotalGold int
}
