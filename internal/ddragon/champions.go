package ddragon

import "fmt"

type Champion struct {
	RiotID   string
	Name     string
	NameJa   string
	ImageURL string
}

// Champions は指定パッチのチャンピオン一覧を返す。
// Name は英語の ID、NameJa は日本語名。
func Champions(patch string) ([]Champion, error) {
	c := newClient()
	version, err := c.matchVersion(patch)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf(
		"https://ddragon.leagueoflegends.com/cdn/%s/data/ja_JP/champion.json",
		version,
	)
	var payload struct {
		Data map[string]struct {
			ID    string `json:"id"`
			Key   string `json:"key"`
			Name  string `json:"name"`
			Image struct {
				Full string `json:"full"`
			} `json:"image"`
		} `json:"data"`
	}
	if err := c.getJSON(endpoint, &payload); err != nil {
		return nil, err
	}

	champions := make([]Champion, 0, len(payload.Data))
	for _, champion := range payload.Data {
		if champion.Key == "" || champion.ID == "" || champion.Name == "" {
			continue
		}
		champions = append(champions, Champion{
			RiotID:   champion.Key,
			Name:     champion.ID,
			NameJa:   champion.Name,
			ImageURL: fmt.Sprintf("https://ddragon.leagueoflegends.com/cdn/%s/img/champion/%s", version, champion.Image.Full),
		})
	}
	return champions, nil
}
