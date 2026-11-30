package service

import (
	"sort"

	"gorm.io/gorm"

	"lol-analysis/internal/model"
)

// Matchup は相手チャンピオンに対する自分の成績です。
type Matchup struct {
	Records        []ChampionStat `json:"records"`
	Recommendation *ChampionStat  `json:"recommendation"`
}

// MatchupAgainst は、同じポジションで opponent と当たった試合を集計する。
func MatchupAgainst(db *gorm.DB, puuid, opponent string) (Matchup, error) {
	result := Matchup{Records: []ChampionStat{}}

	var players []model.Player
	if err := db.Where(&model.Player{PUUID: puuid}).Limit(1).Find(&players).Error; err != nil {
		return result, err
	}
	if len(players) == 0 {
		return result, nil
	}

	var rows []championPoolRow
	err := db.Table("participants AS me").
		Select("my_champ.name AS champion, my_champ.name_ja AS name_ja, me.position AS position, COUNT(*) AS games, COALESCE(SUM(CASE WHEN me.win THEN 1 ELSE 0 END), 0) AS wins").
		Joins("JOIN participants AS opp ON opp.match_id = me.match_id AND opp.position = me.position AND opp.player_id <> me.player_id").
		Joins("JOIN champions AS my_champ ON my_champ.id = me.champion_id").
		Joins("JOIN champions AS opp_champ ON opp_champ.id = opp.champion_id").
		Where("me.player_id = ? AND (opp_champ.name = ? OR opp_champ.name_ja = ?) AND me.position <> ''", players[0].ID, opponent, opponent).
		Group("my_champ.name, my_champ.name_ja, me.position").
		Scan(&rows).Error
	if err != nil {
		return result, err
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

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].WinRate != stats[j].WinRate {
			return stats[i].WinRate > stats[j].WinRate
		}
		if stats[i].Games != stats[j].Games {
			return stats[i].Games > stats[j].Games
		}
		return stats[i].Champion < stats[j].Champion
	})

	result.Records = stats
	if len(stats) > 0 {
		best := stats[0]
		result.Recommendation = &best
	}
	return result, nil
}
