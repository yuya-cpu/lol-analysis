package model

type ParticipantRune struct {
	ID            uint `gorm:"primaryKey"`
	ParticipantID uint `gorm:"not null;unique"`

	PrimaryStyleID   int
	SecondaryStyleID int

	KeystoneID     int
	PrimaryRune1ID int
	PrimaryRune2ID int
	PrimaryRune3ID int

	SecondaryRune1ID int
	SecondaryRune2ID int

	StatPerkOffenseID int
	StatPerkFlexID    int
	StatPerkDefenseID int
}
