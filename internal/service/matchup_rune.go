package service

import (
	"strconv"

	"gorm.io/gorm"

	"lol-analysis/internal/model"
)

// RuneStat は対面試合で使われたルーン構成1件です。
type RuneStat struct {
	Position          string `json:"position" gorm:"column:position"`
	Games             int64  `json:"games" gorm:"column:games"`
	Wins              int64  `json:"wins" gorm:"column:wins"`
	PrimaryStyleID    int    `json:"primaryStyleId" gorm:"column:primary_style_id"`
	SecondaryStyleID  int    `json:"secondaryStyleId" gorm:"column:secondary_style_id"`
	KeystoneID        int    `json:"keystoneId" gorm:"column:keystone_id"`
	PrimaryRune1ID    int    `json:"primaryRune1Id" gorm:"column:primary_rune1_id"`
	PrimaryRune2ID    int    `json:"primaryRune2Id" gorm:"column:primary_rune2_id"`
	PrimaryRune3ID    int    `json:"primaryRune3Id" gorm:"column:primary_rune3_id"`
	SecondaryRune1ID  int    `json:"secondaryRune1Id" gorm:"column:secondary_rune1_id"`
	SecondaryRune2ID  int    `json:"secondaryRune2Id" gorm:"column:secondary_rune2_id"`
	StatPerkOffenseID int    `json:"statPerkOffenseId" gorm:"column:stat_perk_offense_id"`
	StatPerkFlexID    int    `json:"statPerkFlexId" gorm:"column:stat_perk_flex_id"`
	StatPerkDefenseID int    `json:"statPerkDefenseId" gorm:"column:stat_perk_defense_id"`

	PrimaryStyleName    string `json:"primaryStyleName"`
	SecondaryStyleName  string `json:"secondaryStyleName"`
	KeystoneName        string `json:"keystoneName"`
	PrimaryRune1Name    string `json:"primaryRune1Name"`
	PrimaryRune2Name    string `json:"primaryRune2Name"`
	PrimaryRune3Name    string `json:"primaryRune3Name"`
	SecondaryRune1Name  string `json:"secondaryRune1Name"`
	SecondaryRune2Name  string `json:"secondaryRune2Name"`
	StatPerkOffenseName string `json:"statPerkOffenseName"`
	StatPerkFlexName    string `json:"statPerkFlexName"`
	StatPerkDefenseName string `json:"statPerkDefenseName"`
}

// MatchupRunes は、opponent 対面で champion を使った試合のルーンを集計する。
func MatchupRunes(db *gorm.DB, puuid, opponent, champion string) ([]RuneStat, error) {
	var players []model.Player
	if err := db.Where(&model.Player{PUUID: puuid}).Limit(1).Find(&players).Error; err != nil {
		return nil, err
	}
	if len(players) == 0 {
		return []RuneStat{}, nil
	}

	var rows []RuneStat
	err := db.Table("participants AS me").
		Select(`
			me.position AS position,
			COUNT(*) AS games,
			COALESCE(SUM(CASE WHEN me.win THEN 1 ELSE 0 END), 0) AS wins,
			runes.primary_style_id AS primary_style_id,
			runes.secondary_style_id AS secondary_style_id,
			runes.keystone_id AS keystone_id,
			runes.primary_rune1_id AS primary_rune1_id,
			runes.primary_rune2_id AS primary_rune2_id,
			runes.primary_rune3_id AS primary_rune3_id,
			runes.secondary_rune1_id AS secondary_rune1_id,
			runes.secondary_rune2_id AS secondary_rune2_id,
			runes.stat_perk_offense_id AS stat_perk_offense_id,
			runes.stat_perk_flex_id AS stat_perk_flex_id,
			runes.stat_perk_defense_id AS stat_perk_defense_id
		`).
		Joins("JOIN participants AS opp ON opp.match_id = me.match_id AND opp.position = me.position AND opp.player_id <> me.player_id").
		Joins("JOIN champions AS my_champ ON my_champ.id = me.champion_id").
		Joins("JOIN champions AS opp_champ ON opp_champ.id = opp.champion_id").
		Joins("JOIN participant_runes AS runes ON runes.participant_id = me.id").
		Where("me.player_id = ? AND (opp_champ.name = ? OR opp_champ.name_ja = ?) AND (my_champ.name = ? OR my_champ.name_ja = ?) AND me.position <> ''", players[0].ID, opponent, opponent, champion, champion).
		Group(`
			me.position,
			runes.primary_style_id,
			runes.secondary_style_id,
			runes.keystone_id,
			runes.primary_rune1_id,
			runes.primary_rune2_id,
			runes.primary_rune3_id,
			runes.secondary_rune1_id,
			runes.secondary_rune2_id,
			runes.stat_perk_offense_id,
			runes.stat_perk_flex_id,
			runes.stat_perk_defense_id
		`).
		Order("games DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []RuneStat{}, nil
	}
	if err := attachRuneNames(db, rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func attachRuneNames(db *gorm.DB, rows []RuneStat) error {
	var catalog []model.Rune
	if err := db.Find(&catalog).Error; err != nil {
		return err
	}
	names := make(map[int]string, len(catalog))
	for _, row := range catalog {
		id, err := strconv.Atoi(row.RiotID)
		if err != nil {
			continue
		}
		names[id] = row.Name
	}
	for i := range rows {
		rows[i].PrimaryStyleName = names[rows[i].PrimaryStyleID]
		rows[i].SecondaryStyleName = names[rows[i].SecondaryStyleID]
		rows[i].KeystoneName = names[rows[i].KeystoneID]
		rows[i].PrimaryRune1Name = names[rows[i].PrimaryRune1ID]
		rows[i].PrimaryRune2Name = names[rows[i].PrimaryRune2ID]
		rows[i].PrimaryRune3Name = names[rows[i].PrimaryRune3ID]
		rows[i].SecondaryRune1Name = names[rows[i].SecondaryRune1ID]
		rows[i].SecondaryRune2Name = names[rows[i].SecondaryRune2ID]
		rows[i].StatPerkOffenseName = names[rows[i].StatPerkOffenseID]
		rows[i].StatPerkFlexName = names[rows[i].StatPerkFlexID]
		rows[i].StatPerkDefenseName = names[rows[i].StatPerkDefenseID]
	}
	return nil
}
