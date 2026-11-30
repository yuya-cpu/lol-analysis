package ddragon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	ItemOther = "other"
	ItemBoots = "boots"
	ItemCore  = "core"
)

type Item struct {
	RiotID    string
	Name      string
	ImageURL  string
	Category  string
	TotalGold int
}

type client struct {
	httpClient *http.Client
}

func newClient() *client {
	return &client{httpClient: &http.Client{Timeout: 20 * time.Second}}
}

// Items は指定パッチの日本語アイテム一覧を返す。
// patch は "16.23"。
func Items(patch string) ([]Item, error) {
	c := newClient()
	version, err := c.matchVersion(patch)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf(
		"https://ddragon.leagueoflegends.com/cdn/%s/data/ja_JP/item.json",
		version,
	)
	var payload struct {
		Data map[string]struct {
			Name  string   `json:"name"`
			Tags  []string `json:"tags"`
			Image struct {
				Full string `json:"full"`
			} `json:"image"`
			Gold struct {
				Total int `json:"total"`
			} `json:"gold"`
		} `json:"data"`
	}
	if err := c.getJSON(endpoint, &payload); err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(payload.Data))
	for riotID, item := range payload.Data {
		if item.Name == "" {
			continue
		}
		items = append(items, Item{
			RiotID:    riotID,
			Name:      item.Name,
			ImageURL:  fmt.Sprintf("https://ddragon.leagueoflegends.com/cdn/%s/img/item/%s", version, item.Image.Full),
			Category:  itemCategory(item.Tags, item.Gold.Total),
			TotalGold: item.Gold.Total,
		})
	}
	return items, nil
}

// itemCategory は完成した靴とコアアイテムを分ける。
// 靴は Boots タグで、合計金額が 700 以上。ブーツ（1001）は 300 なので除く。
// コアは消耗品・トリンケット・靴以外で、合計金額が 2200 以上。
func itemCategory(tags []string, totalGold int) string {
	if hasTag(tags, "Consumable") || hasTag(tags, "Trinket") {
		return ItemOther
	}
	if hasTag(tags, "Boots") {
		if totalGold >= 700 {
			return ItemBoots
		}
		return ItemOther
	}
	if totalGold >= 2200 {
		return ItemCore
	}
	return ItemOther
}

func hasTag(tags []string, want string) bool {
	for _, tag := range tags {
		if tag == want {
			return true
		}
	}
	return false
}

func (c *client) matchVersion(patch string) (string, error) {
	var versions []string
	if err := c.getJSON("https://ddragon.leagueoflegends.com/api/versions.json", &versions); err != nil {
		return "", err
	}
	for _, version := range versions {
		if version == patch || strings.HasPrefix(version, patch+".") {
			return version, nil
		}
	}
	return "", fmt.Errorf("ddragon version not found for patch %s", patch)
}

func (c *client) getJSON(endpoint string, dest any) error {
	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return fmt.Errorf("ddragon request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ddragon status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dest); err != nil {
		return fmt.Errorf("failed to decode ddragon response: %w", err)
	}
	return nil
}
