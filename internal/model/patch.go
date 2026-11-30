package model

type Patch struct {
	ID      uint   `gorm:"primaryKey"`
	Version string `gorm:"not null"`

	SeasonID uint   `gorm:"not null"`
	Season   Season `gorm:"foreignKey:SeasonID"`
}
