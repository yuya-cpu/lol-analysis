package service

import (
	"gorm.io/gorm"

	"lol-analysis/internal/model"
)

func displayChampionName(name, nameJa string) string {
	if nameJa != "" {
		return nameJa
	}
	return name
}

// DisplayChampion は英語名か日本語名から、表示用の日本語名を返す。
// 未登録のときは、渡された文字列をそのまま返す。
func DisplayChampion(db *gorm.DB, query string) (string, error) {
	if query == "" {
		return "", nil
	}
	var champions []model.Champion
	err := db.Where("name = ? OR name_ja = ?", query, query).Limit(1).Find(&champions).Error
	if err != nil {
		return "", err
	}
	if len(champions) == 0 {
		return query, nil
	}
	return displayChampionName(champions[0].Name, champions[0].NameJa), nil
}
