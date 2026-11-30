package model

type Player struct {
	ID       uint   `gorm:"primaryKey"`
	PUUID    string `gorm:"not null;unique"`
	RiotID   string
	GameName string
	TagLine  string
}
