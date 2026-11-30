package service

import (
	"gorm.io/gorm"

	"lol-analysis/internal/model"
)

// ChampionStat は1人のチャンピオンとポジションの成績です。
type ChampionStat struct {
	Champion string  `json:"champion"`
	Position string  `json:"position"`
	Games    int64   `json:"games"`
	Wins     int64   `json:"wins"`
	WinRate  float64 `json:"winRate"`
}

type championPoolRow struct {
	Champion string
	NameJa   string
	Position string
	Games    int64
	Wins     int64
}

// ChampionPool は PUUID の保存済み試合を、チャンピオンとポジションごとに集計する。
// 勝率は勝利数÷試合数。
func ChampionPool(db *gorm.DB, puuid string) ([]ChampionStat, error) {
	var players []model.Player
	if err := db.Where(&model.Player{PUUID: puuid}).Limit(1).Find(&players).Error; err != nil {
		return nil, err
	}
	if len(players) == 0 {
		return []ChampionStat{}, nil
	}

	var rows []championPoolRow
	err := db.Model(&model.Participant{}).
		Select("champions.name AS champion, champions.name_ja AS name_ja, participants.position AS position, COUNT(*) AS games, COALESCE(SUM(CASE WHEN participants.win THEN 1 ELSE 0 END), 0) AS wins").
		Joins("JOIN champions ON champions.id = participants.champion_id").
		Where("participants.player_id = ?", players[0].ID).
		Group("champions.name, champions.name_ja, participants.position").
		Order("games DESC, wins DESC, champions.name_ja, champions.name").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	stats := make([]ChampionStat, 0, len(rows))
	for _, row := range rows {
		winRate := 0.0
		if row.Games > 0 {
			winRate = float64(row.Wins) / float64(row.Games)
		}
		stats = append(stats, ChampionStat{
			Champion: displayChampionName(row.Champion, row.NameJa),
			Position: row.Position,
			Games:    row.Games,
			Wins:     row.Wins,
			WinRate:  winRate,
		})
	}
	return stats, nil
}
