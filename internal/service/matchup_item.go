package service

import (
	"gorm.io/gorm"

	"lol-analysis/internal/model"
)

// MatchItemEvent は購入順の1操作です。
type MatchItemEvent struct {
	Sequence  int    `json:"sequence"`
	EventType string `json:"eventType"`
	ItemID    string `json:"itemId"`
	Name      string `json:"name"`
	Timestamp int    `json:"timestamp"`
}

// MatchBuild は1試合分のアイテム操作です。
type MatchBuild struct {
	MatchID string           `json:"matchId"`
	Win     bool             `json:"win"`
	Events  []MatchItemEvent `json:"events"`
}

type matchItemRow struct {
	MatchID   string `gorm:"column:match_id"`
	Win       bool   `gorm:"column:win"`
	Sequence  int    `gorm:"column:sequence"`
	EventType string `gorm:"column:event_type"`
	ItemID    string `gorm:"column:item_id"`
	Name      string `gorm:"column:item_name"`
	Timestamp int    `gorm:"column:timestamp"`
}

// MatchupItems は、opponent 対面で champion を使った試合の購入順を返す。
func MatchupItems(db *gorm.DB, puuid, opponent, champion string) ([]MatchBuild, error) {
	var players []model.Player
	if err := db.Where(&model.Player{PUUID: puuid}).Limit(1).Find(&players).Error; err != nil {
		return nil, err
	}
	if len(players) == 0 {
		return []MatchBuild{}, nil
	}

	var rows []matchItemRow
	err := db.Table("participants AS me").
		Select(`
			matches.riot_match_id AS match_id,
			me.win AS win,
			events.sequence AS sequence,
			events.event_type AS event_type,
			events.item_riot_id AS item_id,
			COALESCE(catalog.name, '') AS item_name,
			events.timestamp AS timestamp
		`).
		Joins("JOIN participants AS opp ON opp.match_id = me.match_id AND opp.position = me.position AND opp.player_id <> me.player_id").
		Joins("JOIN champions AS my_champ ON my_champ.id = me.champion_id").
		Joins("JOIN champions AS opp_champ ON opp_champ.id = opp.champion_id").
		Joins("JOIN matches ON matches.id = me.match_id").
		Joins("JOIN participant_items AS events ON events.participant_id = me.id").
		Joins("LEFT JOIN items AS catalog ON catalog.riot_id = events.item_riot_id").
		Where("me.player_id = ? AND (opp_champ.name = ? OR opp_champ.name_ja = ?) AND (my_champ.name = ? OR my_champ.name_ja = ?) AND me.position <> ''", players[0].ID, opponent, opponent, champion, champion).
		Order("matches.played_at, events.sequence").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	builds := make([]MatchBuild, 0)
	index := map[string]int{}
	for _, row := range rows {
		i, ok := index[row.MatchID]
		if !ok {
			builds = append(builds, MatchBuild{
				MatchID: row.MatchID,
				Win:     row.Win,
				Events:  []MatchItemEvent{},
			})
			i = len(builds) - 1
			index[row.MatchID] = i
		}
		builds[i].Events = append(builds[i].Events, MatchItemEvent{
			Sequence:  row.Sequence,
			EventType: row.EventType,
			ItemID:    row.ItemID,
			Name:      row.Name,
			Timestamp: row.Timestamp,
		})
	}
	return builds, nil
}
