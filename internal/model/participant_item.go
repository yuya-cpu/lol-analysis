package model

type ParticipantItem struct {
	ID            uint `gorm:"primaryKey"`
	ParticipantID uint `gorm:"not null"`

	ItemRiotID string `gorm:"not null"`

	EventType string `gorm:"not null"`
	Timestamp int
	Sequence  int
}
