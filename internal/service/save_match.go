package service

import (
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"lol-analysis/internal/ddragon"
	"lol-analysis/internal/model"
	"lol-analysis/internal/riot"
)

// MatchExists は Riot の試合 ID が保存済みかを返す。
func MatchExists(db *gorm.DB, riotMatchID string) (bool, error) {
	var matches []model.Match
	err := db.Where("riot_match_id = ?", riotMatchID).Limit(1).Find(&matches).Error
	if err != nil {
		return false, err
	}
	return len(matches) > 0, nil
}

// SaveMatch は1試合を保存する。すでに同じ RiotMatchID があれば何もしない。
// created は、今回新しく保存したときだけ true。
func SaveMatch(db *gorm.DB, detail *riot.MatchDetail, events []riot.ItemEvent) (bool, error) {
	if detail == nil || detail.MatchID == "" {
		return false, fmt.Errorf("match detail is required")
	}

	version, err := patchVersion(detail.GameVersion)
	if err != nil {
		return false, err
	}

	created := false
	err = db.Transaction(func(tx *gorm.DB) error {
		var existing []model.Match
		if err := tx.Where("riot_match_id = ?", detail.MatchID).Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if len(existing) > 0 {
			return nil
		}

		patch, err := ensurePatch(tx, version, detail)
		if err != nil {
			return err
		}

		match := model.Match{
			RiotMatchID: detail.MatchID,
			Duration:    detail.Duration,
			GameMode:    detail.GameMode,
			PlayedAt:    detail.PlayedAt,
			PatchID:     patch.ID,
		}
		if err := tx.Create(&match).Error; err != nil {
			return err
		}

		participantIDs := make(map[string]uint, len(detail.Participants))
		for _, source := range detail.Participants {
			participant, err := createParticipant(tx, match.ID, source)
			if err != nil {
				return err
			}
			participantIDs[source.PUUID] = participant.ID
		}

		if err := createItemEvents(tx, participantIDs, events); err != nil {
			return err
		}

		created = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return created, nil
}

// patchVersion は "16.23.841.8428" からパッチ "16.23" を取り出す。
func patchVersion(gameVersion string) (string, error) {
	parts := strings.Split(gameVersion, ".")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("invalid game version: %s", gameVersion)
	}
	return parts[0] + "." + parts[1], nil
}

func ensurePatch(tx *gorm.DB, version string, detail *riot.MatchDetail) (model.Patch, error) {
	var patches []model.Patch
	if err := tx.Where("version = ?", version).Limit(1).Find(&patches).Error; err != nil {
		return model.Patch{}, err
	}
	if len(patches) > 0 {
		return patches[0], nil
	}

	major := strings.Split(version, ".")[0]
	seasonName := "Season " + major
	var seasons []model.Season
	if err := tx.Where("name = ?", seasonName).Limit(1).Find(&seasons).Error; err != nil {
		return model.Patch{}, err
	}
	var season model.Season
	if len(seasons) > 0 {
		season = seasons[0]
	} else {
		season = model.Season{
			Name:      seasonName,
			StartDate: detail.PlayedAt,
			EndDate:   detail.PlayedAt.AddDate(1, 0, 0),
		}
		if err := tx.Create(&season).Error; err != nil {
			return model.Patch{}, err
		}
	}

	patch := model.Patch{Version: version, SeasonID: season.ID}
	if err := tx.Create(&patch).Error; err != nil {
		return model.Patch{}, err
	}
	return patch, nil
}

func createParticipant(tx *gorm.DB, matchID uint, source riot.MatchParticipant) (model.Participant, error) {
	player := model.Player{PUUID: source.PUUID}
	if err := tx.Where(&model.Player{PUUID: source.PUUID}).FirstOrCreate(&player).Error; err != nil {
		return model.Participant{}, err
	}

	riotID := strconv.Itoa(source.ChampionID)
	champion := model.Champion{RiotID: riotID, Name: source.ChampionName}
	if err := tx.Where("riot_id = ?", riotID).FirstOrCreate(&champion).Error; err != nil {
		return model.Participant{}, err
	}

	participant := model.Participant{
		MatchID:    matchID,
		PlayerID:   player.ID,
		ChampionID: champion.ID,
		Position:   source.Position,
		Win:        source.Win,
		Kills:      source.Kills,
		Deaths:     source.Deaths,
		Assists:    source.Assists,
		FinalItems: strings.Join(source.FinalItems, ","),
	}
	if err := tx.Create(&participant).Error; err != nil {
		return model.Participant{}, err
	}

	runePage := model.ParticipantRune{
		ParticipantID:     participant.ID,
		PrimaryStyleID:    source.Rune.PrimaryStyleID,
		SecondaryStyleID:  source.Rune.SecondaryStyleID,
		KeystoneID:        source.Rune.KeystoneID,
		PrimaryRune1ID:    source.Rune.PrimaryRune1ID,
		PrimaryRune2ID:    source.Rune.PrimaryRune2ID,
		PrimaryRune3ID:    source.Rune.PrimaryRune3ID,
		SecondaryRune1ID:  source.Rune.SecondaryRune1ID,
		SecondaryRune2ID:  source.Rune.SecondaryRune2ID,
		StatPerkOffenseID: source.Rune.StatPerkOffenseID,
		StatPerkFlexID:    source.Rune.StatPerkFlexID,
		StatPerkDefenseID: source.Rune.StatPerkDefenseID,
	}
	if err := tx.Create(&runePage).Error; err != nil {
		return model.Participant{}, err
	}
	return participant, nil
}

func createItemEvents(tx *gorm.DB, participantIDs map[string]uint, events []riot.ItemEvent) error {
	rows := make([]model.ParticipantItem, 0, len(events))
	for _, event := range events {
		participantID, ok := participantIDs[event.PUUID]
		if !ok {
			continue
		}
		rows = append(rows, model.ParticipantItem{
			ParticipantID: participantID,
			ItemRiotID:    event.ItemID,
			EventType:     event.EventType,
			Timestamp:     event.Timestamp,
			Sequence:      event.Sequence,
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return tx.CreateInBatches(&rows, 100).Error
}

// PlayersMissingRank はランク未設定の参加者を持つプレイヤーを返す。
func PlayersMissingRank(db *gorm.DB) ([]model.Player, error) {
	var playerIDs []uint
	err := db.Model(&model.Participant{}).
		Where("rank_tier = ?", "").
		Pluck("player_id", &playerIDs).Error
	if err != nil || len(playerIDs) == 0 {
		return nil, err
	}

	seen := make(map[uint]struct{}, len(playerIDs))
	uniqueIDs := make([]uint, 0, len(playerIDs))
	for _, playerID := range playerIDs {
		if _, ok := seen[playerID]; ok {
			continue
		}
		seen[playerID] = struct{}{}
		uniqueIDs = append(uniqueIDs, playerID)
	}

	var players []model.Player
	err = db.Where("id IN ?", uniqueIDs).Find(&players).Error
	return players, err
}

// UpdateEmptyRanks は空の RankTier だけを更新する。
func UpdateEmptyRanks(db *gorm.DB, ranks map[uint]string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for playerID, rank := range ranks {
			if rank == "" {
				continue
			}
			err := tx.Model(&model.Participant{}).
				Where("player_id = ? AND rank_tier = ?", playerID, "").
				Update("rank_tier", rank).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// SaveItems はアイテム一覧を RiotID ごとに保存する。既存行は名前と画像を更新する。
func SaveItems(db *gorm.DB, items []ddragon.Item) (int, error) {
	saved := 0
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, source := range items {
			item := model.Item{RiotID: source.RiotID}
			err := tx.Where("riot_id = ?", source.RiotID).
				Assign(model.Item{
					Name:      source.Name,
					ImageURL:  source.ImageURL,
					Category:  source.Category,
					TotalGold: source.TotalGold,
				}).
				FirstOrCreate(&item).Error
			if err != nil {
				return err
			}
			saved++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return saved, nil
}

// SaveChampions はチャンピオン一覧を RiotID ごとに保存する。既存行は名前と画像を更新する。
func SaveChampions(db *gorm.DB, champions []ddragon.Champion) (int, error) {
	saved := 0
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, source := range champions {
			champion := model.Champion{RiotID: source.RiotID}
			err := tx.Where("riot_id = ?", source.RiotID).
				Assign(model.Champion{
					Name:     source.Name,
					NameJa:   source.NameJa,
					ImageURL: source.ImageURL,
				}).
				FirstOrCreate(&champion).Error
			if err != nil {
				return err
			}
			saved++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return saved, nil
}

// SaveRunes はルーン一覧を RiotID ごとに保存する。既存行は名前と画像を更新する。
func SaveRunes(db *gorm.DB, runes []ddragon.Rune) (int, error) {
	saved := 0
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, source := range runes {
			row := model.Rune{RiotID: source.RiotID}
			err := tx.Where("riot_id = ?", source.RiotID).
				Assign(model.Rune{Name: source.Name, ImageURL: source.ImageURL}).
				FirstOrCreate(&row).Error
			if err != nil {
				return err
			}
			saved++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return saved, nil
}

// SavedMatchIDs は保存済み試合の Riot 試合 ID を返す。
func SavedMatchIDs(db *gorm.DB) ([]string, error) {
	var ids []string
	err := db.Model(&model.Match{}).Order("id").Pluck("riot_match_id", &ids).Error
	return ids, err
}

// UpdateMatchLoadout は保存済み試合の最終所持品と購入操作を置き換える。
func UpdateMatchLoadout(db *gorm.DB, detail *riot.MatchDetail, events []riot.ItemEvent) error {
	if detail == nil || detail.MatchID == "" {
		return fmt.Errorf("match detail is required")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var matches []model.Match
		if err := tx.Where("riot_match_id = ?", detail.MatchID).Limit(1).Find(&matches).Error; err != nil {
			return err
		}
		if len(matches) == 0 {
			return nil
		}

		participantIDs := make(map[string]uint, len(detail.Participants))
		for _, source := range detail.Participants {
			var players []model.Player
			if err := tx.Where(&model.Player{PUUID: source.PUUID}).Limit(1).Find(&players).Error; err != nil {
				return err
			}
			if len(players) == 0 {
				continue
			}
			var participants []model.Participant
			if err := tx.Where("match_id = ? AND player_id = ?", matches[0].ID, players[0].ID).Limit(1).Find(&participants).Error; err != nil {
				return err
			}
			if len(participants) == 0 {
				continue
			}
			if err := tx.Model(&participants[0]).Update("final_items", strings.Join(source.FinalItems, ",")).Error; err != nil {
				return err
			}
			participantIDs[source.PUUID] = participants[0].ID
		}

		ids := make([]uint, 0, len(participantIDs))
		for _, id := range participantIDs {
			ids = append(ids, id)
		}
		if len(ids) > 0 {
			if err := tx.Where("participant_id IN ?", ids).Delete(&model.ParticipantItem{}).Error; err != nil {
				return err
			}
		}
		return createItemEvents(tx, participantIDs, events)
	})
}
