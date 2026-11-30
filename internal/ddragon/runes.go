package ddragon

import (
	"fmt"
	"strconv"
	"strings"
)

type Rune struct {
	RiotID   string
	Name     string
	ImageURL string
}

// Runes は指定パッチのルーン名と、ステータスシャードの日本語名を返す。
// 系統とルーン本体は Data Dragon。シャードは runesReforged に無いので Community Dragon を使う。
func Runes(patch string) ([]Rune, error) {
	c := newClient()
	version, err := c.matchVersion(patch)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf(
		"https://ddragon.leagueoflegends.com/cdn/%s/data/ja_JP/runesReforged.json",
		version,
	)
	var styles []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Icon  string `json:"icon"`
		Slots []struct {
			Runes []struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
				Icon string `json:"icon"`
			} `json:"runes"`
		} `json:"slots"`
	}
	if err := c.getJSON(endpoint, &styles); err != nil {
		return nil, err
	}

	runes := make([]Rune, 0, 80)
	seen := map[int]struct{}{}
	add := func(id int, name, imageURL string) {
		if id == 0 || name == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		runes = append(runes, Rune{
			RiotID:   strconv.Itoa(id),
			Name:     name,
			ImageURL: imageURL,
		})
	}

	for _, style := range styles {
		add(style.ID, style.Name, ddragonRuneImage(style.Icon))
		for _, slot := range style.Slots {
			for _, runePage := range slot.Runes {
				add(runePage.ID, runePage.Name, ddragonRuneImage(runePage.Icon))
			}
		}
	}

	var perks []struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		IconPath string `json:"iconPath"`
	}
	if err := c.getJSON("https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/ja_jp/v1/perks.json", &perks); err != nil {
		return nil, err
	}
	for _, perk := range perks {
		if perk.ID < 5000 || perk.ID >= 6000 {
			continue
		}
		add(perk.ID, perk.Name, statPerkImage(perk.IconPath))
	}
	return runes, nil
}

func ddragonRuneImage(icon string) string {
	if icon == "" {
		return ""
	}
	return "https://ddragon.leagueoflegends.com/cdn/img/" + icon
}

func statPerkImage(iconPath string) string {
	const prefix = "/lol-game-data/assets/"
	if !strings.HasPrefix(iconPath, prefix) {
		return ""
	}
	return "https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/" + strings.ToLower(strings.TrimPrefix(iconPath, prefix))
}
