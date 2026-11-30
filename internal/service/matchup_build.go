package service

import (
	"sort"
	"strings"

	"gorm.io/gorm"

	"lol-analysis/internal/ddragon"
	"lol-analysis/internal/model"
)

const coreRecommendLimit = 3

// ItemRecommend は勝率で並べたアイテム1件です。
type ItemRecommend struct {
	ItemID  string  `json:"itemId"`
	Name    string  `json:"name"`
	Games   int64   `json:"games"`
	Wins    int64   `json:"wins"`
	WinRate float64 `json:"winRate"`
}

// BuildRecommend は対面試合の靴とコアのおすすめです。
type BuildRecommend struct {
	Boots *ItemRecommend  `json:"boots"`
	Core  []ItemRecommend `json:"core"`
}

type finalBuildRow struct {
	ParticipantID uint   `gorm:"column:participant_id"`
	Win           bool   `gorm:"column:win"`
	FinalItems    string `gorm:"column:final_items"`
}

type itemTally struct {
	name  string
	games int64
	wins  int64
}

// MatchupBuild は、試合終了時の所持品から靴1つとコアを勝率順に返す。
// 勝率は、そのアイテムを持って試合が終わった回数のうちの勝利数÷試合数。
// 同率は試合数、その次は名前。position が空ならポジションでは絞らない。
func MatchupBuild(db *gorm.DB, puuid, opponent, champion, position string) (BuildRecommend, error) {
	result := BuildRecommend{Core: []ItemRecommend{}}

	var players []model.Player
	if err := db.Where(&model.Player{PUUID: puuid}).Limit(1).Find(&players).Error; err != nil {
		return result, err
	}
	if len(players) == 0 {
		return result, nil
	}

	query := db.Table("participants AS me").
		Select("me.id AS participant_id, me.win AS win, COALESCE(me.final_items, '') AS final_items").
		Joins("JOIN participants AS opp ON opp.match_id = me.match_id AND opp.position = me.position AND opp.player_id <> me.player_id").
		Joins("JOIN champions AS my_champ ON my_champ.id = me.champion_id").
		Joins("JOIN champions AS opp_champ ON opp_champ.id = opp.champion_id").
		Where("me.player_id = ? AND (opp_champ.name = ? OR opp_champ.name_ja = ?) AND (my_champ.name = ? OR my_champ.name_ja = ?) AND me.position <> ''", players[0].ID, opponent, opponent, champion, champion)
	if position != "" {
		query = query.Where("me.position = ?", position)
	}

	var rows []finalBuildRow
	if err := query.Scan(&rows).Error; err != nil {
		return result, err
	}

	itemIDs := map[string]struct{}{}
	for _, row := range rows {
		for _, itemID := range splitItems(row.FinalItems) {
			itemIDs[itemID] = struct{}{}
		}
	}
	catalog, err := itemCatalog(db, itemIDs)
	if err != nil {
		return result, err
	}

	boots := map[string]*itemTally{}
	core := map[string]*itemTally{}
	for _, row := range rows {
		seen := map[string]struct{}{}
		for _, itemID := range splitItems(row.FinalItems) {
			if _, ok := seen[itemID]; ok {
				continue
			}
			seen[itemID] = struct{}{}
			item, ok := catalog[itemID]
			if !ok {
				continue
			}
			switch item.Category {
			case ddragon.ItemBoots:
				addItemGame(boots, itemID, item.Name, row.Win)
			case ddragon.ItemCore:
				addItemGame(core, itemID, item.Name, row.Win)
			}
		}
	}

	result.Boots = firstItem(toRecommends(boots))
	cores := toRecommends(core)
	if len(cores) > coreRecommendLimit {
		cores = cores[:coreRecommendLimit]
	}
	result.Core = cores
	return result, nil
}

func splitItems(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" && part != "0" {
			items = append(items, part)
		}
	}
	return items
}

func itemCatalog(db *gorm.DB, itemIDs map[string]struct{}) (map[string]model.Item, error) {
	if len(itemIDs) == 0 {
		return map[string]model.Item{}, nil
	}
	ids := make([]string, 0, len(itemIDs))
	for itemID := range itemIDs {
		ids = append(ids, itemID)
	}
	var items []model.Item
	if err := db.Where("riot_id IN ?", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	catalog := make(map[string]model.Item, len(items))
	for _, item := range items {
		catalog[item.RiotID] = item
	}
	return catalog, nil
}

func addItemGame(bucket map[string]*itemTally, itemID, name string, win bool) {
	row := bucket[itemID]
	if row == nil {
		row = &itemTally{name: name}
		bucket[itemID] = row
	}
	if row.name == "" {
		row.name = name
	}
	row.games++
	if win {
		row.wins++
	}
}

func toRecommends(bucket map[string]*itemTally) []ItemRecommend {
	items := make([]ItemRecommend, 0, len(bucket))
	for itemID, row := range bucket {
		winRate := 0.0
		if row.games > 0 {
			winRate = float64(row.wins) / float64(row.games)
		}
		items = append(items, ItemRecommend{
			ItemID:  itemID,
			Name:    row.name,
			Games:   row.games,
			Wins:    row.wins,
			WinRate: winRate,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].WinRate != items[j].WinRate {
			return items[i].WinRate > items[j].WinRate
		}
		if items[i].Games != items[j].Games {
			return items[i].Games > items[j].Games
		}
		if items[i].Name != items[j].Name {
			return items[i].Name < items[j].Name
		}
		return items[i].ItemID < items[j].ItemID
	})
	return items
}

func firstItem(items []ItemRecommend) *ItemRecommend {
	if len(items) == 0 {
		return nil
	}
	best := items[0]
	return &best
}
