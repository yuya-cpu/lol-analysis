package riot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

type Client struct {
	APIKey     string
	HTTPClient *http.Client
}

type Account struct {
	PUUID    string `json:"puuid"`
	GameName string `json:"gameName"`
	TagLine  string `json:"tagLine"`
}

type APIError struct {
	StatusCode int
	RetryAfter string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error: %d, retry after: %s", e.StatusCode, e.RetryAfter)
}

func NewClient() *Client {
	return &Client{
		APIKey: os.Getenv("RIOT_API_KEY"),
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetAccount はRiot IDからアカウント情報を取得する
func (c *Client) GetAccount(gameName, tagLine string) (*Account, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("RIOT_API_KEY is not set")
	}

	endpoint := fmt.Sprintf(
		"https://asia.api.riotgames.com/riot/account/v1/accounts/by-riot-id/%s/%s",
		url.PathEscape(gameName),
		url.PathEscape(tagLine),
	)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Riot-Token", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("riot API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}

	var account Account
	if err := json.NewDecoder(resp.Body).Decode(&account); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &account, nil
}

// GetMatchIDs は PUUID から試合 ID を新しい順に取得する。
// start は先頭から飛ばす件数。count は 1 から 100。Riot の上限が 100。
func (c *Client) GetMatchIDs(puuid string, start, count int) ([]string, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("RIOT_API_KEY is not set")
	}
	if puuid == "" {
		return nil, fmt.Errorf("puuid is required")
	}
	if start < 0 {
		return nil, fmt.Errorf("start must be 0 or greater")
	}
	if count < 1 || count > 100 {
		return nil, fmt.Errorf("count must be between 1 and 100")
	}

	endpoint := fmt.Sprintf(
		"https://asia.api.riotgames.com/lol/match/v5/matches/by-puuid/%s/ids?start=%d&count=%d",
		url.PathEscape(puuid),
		start,
		count,
	)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Riot-Token", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("riot API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}

	var matchIDs []string
	if err := json.NewDecoder(resp.Body).Decode(&matchIDs); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return matchIDs, nil
}

// MatchDetail は試合詳細から、保存前に確認する項目だけを抜いたものです。
type MatchDetail struct {
	MatchID      string             `json:"matchId"`
	GameMode     string             `json:"gameMode"`
	GameVersion  string             `json:"gameVersion"`
	Duration     int                `json:"duration"`
	PlayedAt     time.Time          `json:"playedAt"`
	Participants []MatchParticipant `json:"participants"`
}

// MatchParticipant は参加者1人分です。
type MatchParticipant struct {
	PUUID        string    `json:"puuid"`
	ChampionID   int       `json:"championId"`
	ChampionName string    `json:"championName"`
	Position     string    `json:"position"`
	Win          bool      `json:"win"`
	Kills        int       `json:"kills"`
	Deaths       int       `json:"deaths"`
	Assists      int       `json:"assists"`
	Rune         MatchRune `json:"rune"`
	FinalItems   []string  `json:"finalItems"`
}

// MatchRune は ParticipantRune に保存するルーンIDです。
type MatchRune struct {
	PrimaryStyleID    int `json:"primaryStyleId"`
	SecondaryStyleID  int `json:"secondaryStyleId"`
	KeystoneID        int `json:"keystoneId"`
	PrimaryRune1ID    int `json:"primaryRune1Id"`
	PrimaryRune2ID    int `json:"primaryRune2Id"`
	PrimaryRune3ID    int `json:"primaryRune3Id"`
	SecondaryRune1ID  int `json:"secondaryRune1Id"`
	SecondaryRune2ID  int `json:"secondaryRune2Id"`
	StatPerkOffenseID int `json:"statPerkOffenseId"`
	StatPerkFlexID    int `json:"statPerkFlexId"`
	StatPerkDefenseID int `json:"statPerkDefenseId"`
}

// matchResponse は Riot の試合詳細 JSON のうち、使う項目だけを受け取る型です。
// 書いていない項目は読み飛ばされます。
type matchResponse struct {
	Metadata struct {
		MatchID string `json:"matchId"`
	} `json:"metadata"`
	Info struct {
		GameDuration       int    `json:"gameDuration"`
		GameMode           string `json:"gameMode"`
		GameVersion        string `json:"gameVersion"`
		GameStartTimestamp int64  `json:"gameStartTimestamp"`
		Participants       []struct {
			PUUID        string    `json:"puuid"`
			ChampionID   int       `json:"championId"`
			ChampionName string    `json:"championName"`
			TeamPosition string    `json:"teamPosition"`
			Win          bool      `json:"win"`
			Kills        int       `json:"kills"`
			Deaths       int       `json:"deaths"`
			Assists      int       `json:"assists"`
			Perks        riotPerks `json:"perks"`
			Item0        int       `json:"item0"`
			Item1        int       `json:"item1"`
			Item2        int       `json:"item2"`
			Item3        int       `json:"item3"`
			Item4        int       `json:"item4"`
			Item5        int       `json:"item5"`
			Item6        int       `json:"item6"`
		} `json:"participants"`
	} `json:"info"`
}

// GetMatch は試合 ID から試合詳細を取得する。
func (c *Client) GetMatch(matchID string) (*MatchDetail, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("RIOT_API_KEY is not set")
	}
	if matchID == "" {
		return nil, fmt.Errorf("matchID is required")
	}

	endpoint := fmt.Sprintf(
		"https://asia.api.riotgames.com/lol/match/v5/matches/%s",
		url.PathEscape(matchID),
	)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Riot-Token", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("riot API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}

	var raw matchResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// gameDuration は秒、gameStartTimestamp はミリ秒。
	detail := &MatchDetail{
		MatchID:      raw.Metadata.MatchID,
		GameMode:     raw.Info.GameMode,
		GameVersion:  raw.Info.GameVersion,
		Duration:     raw.Info.GameDuration,
		PlayedAt:     time.UnixMilli(raw.Info.GameStartTimestamp),
		Participants: make([]MatchParticipant, 0, len(raw.Info.Participants)),
	}
	for _, participant := range raw.Info.Participants {
		detail.Participants = append(detail.Participants, MatchParticipant{
			PUUID:        participant.PUUID,
			ChampionID:   participant.ChampionID,
			ChampionName: participant.ChampionName,
			Position:     participant.TeamPosition,
			Win:          participant.Win,
			Kills:        participant.Kills,
			Deaths:       participant.Deaths,
			Assists:      participant.Assists,
			Rune:         toMatchRune(participant.Perks),
			FinalItems:   finalItemIDs(participant.Item0, participant.Item1, participant.Item2, participant.Item3, participant.Item4, participant.Item5, participant.Item6),
		})
	}

	return detail, nil
}

// riotPerks は試合詳細に含まれるルーン情報です。
type riotPerks struct {
	StatPerks struct {
		Defense int `json:"defense"`
		Flex    int `json:"flex"`
		Offense int `json:"offense"`
	} `json:"statPerks"`
	Styles []riotPerkStyle `json:"styles"`
}

// riotPerkStyle はメイン、またはサブルーンのまとまりです。
type riotPerkStyle struct {
	Description string              `json:"description"`
	Style       int                 `json:"style"`
	Selections  []riotPerkSelection `json:"selections"`
}

// riotPerkSelection はルーン1つです。
type riotPerkSelection struct {
	Perk int `json:"perk"`
}

// toMatchRune は Riot の perks を ParticipantRune と同じ並びへ変換する。
// primaryStyle の先頭がキーストーン、続く3つがメインルーン。
// subStyle の2つがサブルーン。
func toMatchRune(perks riotPerks) MatchRune {
	runePage := MatchRune{
		StatPerkOffenseID: perks.StatPerks.Offense,
		StatPerkFlexID:    perks.StatPerks.Flex,
		StatPerkDefenseID: perks.StatPerks.Defense,
	}

	for _, style := range perks.Styles {
		switch style.Description {
		case "primaryStyle":
			runePage.PrimaryStyleID = style.Style
			runePage.KeystoneID = perkAt(style.Selections, 0)
			runePage.PrimaryRune1ID = perkAt(style.Selections, 1)
			runePage.PrimaryRune2ID = perkAt(style.Selections, 2)
			runePage.PrimaryRune3ID = perkAt(style.Selections, 3)
		case "subStyle":
			runePage.SecondaryStyleID = style.Style
			runePage.SecondaryRune1ID = perkAt(style.Selections, 0)
			runePage.SecondaryRune2ID = perkAt(style.Selections, 1)
		}
	}

	return runePage
}

func perkAt(selections []riotPerkSelection, index int) int {
	if index < 0 || index >= len(selections) {
		return 0
	}
	return selections[index].Perk
}

// ItemEvent は1人のアイテム操作1件です。
type ItemEvent struct {
	PUUID     string `json:"puuid"`
	ItemID    string `json:"itemId"`
	EventType string `json:"eventType"`
	Timestamp int    `json:"timestamp"`
	Sequence  int    `json:"sequence"`
}

// timelineResponse は Timeline のうち、アイテム操作に使う項目だけを受け取ります。
type timelineResponse struct {
	Metadata struct {
		Participants []string `json:"participants"`
	} `json:"metadata"`
	Info struct {
		Participants []struct {
			ParticipantID int    `json:"participantId"`
			PUUID         string `json:"puuid"`
		} `json:"participants"`
		Frames []struct {
			Events []struct {
				Type          string `json:"type"`
				Timestamp     int    `json:"timestamp"`
				ParticipantID int    `json:"participantId"`
				ItemID        int    `json:"itemId"`
				BeforeID      int    `json:"beforeId"`
			} `json:"events"`
		} `json:"frames"`
	} `json:"info"`
}

// GetItemEvents は Timeline からアイテム操作を時系列で取り出す。
func (c *Client) GetItemEvents(matchID string) ([]ItemEvent, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("RIOT_API_KEY is not set")
	}
	if matchID == "" {
		return nil, fmt.Errorf("matchID is required")
	}

	endpoint := fmt.Sprintf(
		"https://asia.api.riotgames.com/lol/match/v5/matches/%s/timeline",
		url.PathEscape(matchID),
	)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Riot-Token", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("riot API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}

	var raw timelineResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// participantId は metadata の並び順と一致しない試合がある。
	// info.participants の participantId と PUUID の対応を使う。
	puuidByID := make(map[int]string, len(raw.Info.Participants))
	for _, participant := range raw.Info.Participants {
		if participant.ParticipantID > 0 && participant.PUUID != "" {
			puuidByID[participant.ParticipantID] = participant.PUUID
		}
	}
	if len(puuidByID) == 0 {
		return nil, fmt.Errorf("timeline participants are missing")
	}

	sequence := map[string]int{}
	events := make([]ItemEvent, 0)
	for _, frame := range raw.Info.Frames {
		for _, event := range frame.Events {
			itemID, ok := itemEventID(event.Type, event.ItemID, event.BeforeID)
			if !ok {
				continue
			}
			puuid, ok := puuidByID[event.ParticipantID]
			if !ok {
				continue
			}

			sequence[puuid]++
			events = append(events, ItemEvent{
				PUUID:     puuid,
				ItemID:    strconv.Itoa(itemID),
				EventType: event.Type,
				Timestamp: event.Timestamp,
				Sequence:  sequence[puuid],
			})
		}
	}

	return events, nil
}

func finalItemIDs(itemIDs ...int) []string {
	items := make([]string, 0, len(itemIDs))
	for _, itemID := range itemIDs {
		if itemID == 0 {
			continue
		}
		items = append(items, strconv.Itoa(itemID))
	}
	return items
}

// itemEventID は保存対象のイベントだけアイテム ID を返す。
// Undo では beforeId が取り消されたアイテム。
func itemEventID(eventType string, itemID, beforeID int) (int, bool) {
	switch eventType {
	case "ITEM_PURCHASED", "ITEM_SOLD", "ITEM_DESTROYED":
		return itemID, itemID != 0
	case "ITEM_UNDO":
		return beforeID, beforeID != 0
	default:
		return 0, false
	}
}

type leagueEntry struct {
	QueueType string `json:"queueType"`
	Tier      string `json:"tier"`
	Rank      string `json:"rank"`
}

// GetSoloRank は現在のソロランクを返す。未ランクのときは空文字。
func (c *Client) GetSoloRank(puuid string) (string, error) {
	if c.APIKey == "" {
		return "", fmt.Errorf("RIOT_API_KEY is not set")
	}
	if puuid == "" {
		return "", fmt.Errorf("puuid is required")
	}

	endpoint := fmt.Sprintf(
		"https://jp1.api.riotgames.com/lol/league/v4/entries/by-puuid/%s",
		url.PathEscape(puuid),
	)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("X-Riot-Token", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("riot API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", &APIError{
			StatusCode: resp.StatusCode,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}

	var entries []leagueEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	for _, entry := range entries {
		if entry.QueueType == "RANKED_SOLO_5x5" && entry.Tier != "" {
			return formatRank(entry.Tier, entry.Rank), nil
		}
	}
	return "", nil
}

func formatRank(tier, rank string) string {
	switch tier {
	case "MASTER", "GRANDMASTER", "CHALLENGER":
		return tier
	default:
		if rank == "" {
			return tier
		}
		return tier + " " + rank
	}
}
