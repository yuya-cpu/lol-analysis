package model

type Participant struct {
	ID uint `gorm:"primaryKey"`

	MatchID uint  `gorm:"not null"`
	Match   Match `gorm:"foreignKey:MatchID"`

	PlayerID uint   `gorm:"not null"`
	Player   Player `gorm:"foreignKey:PlayerID"`

	ChampionID uint     `gorm:"not null"`
	Champion   Champion `gorm:"foreignKey:ChampionID"`

	Position string
	Win      bool

	Kills   int
	Deaths  int
	Assists int

	RankTier string

	FinalItems string
}
