package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"lol-analysis/internal/ddragon"
	"lol-analysis/internal/riot"
	"lol-analysis/internal/service"
)

type RiotHandler struct {
	client *riot.Client
	db     *gorm.DB
}

func NewRiotHandler(client *riot.Client, db *gorm.DB) *RiotHandler {
	return &RiotHandler{client: client, db: db}
}

func (h *RiotHandler) GetAccount(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	if gameName == "" || tagLine == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine を指定してください",
		})
		return
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		var apiErr *riot.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "プレイヤーが見つかりません"})
			return
		}
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests {
			log.Printf("riot rate limit exceeded: retry-after=%s", apiErr.RetryAfter)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "リクエストが多すぎます。しばらく待ってから再試行してください",
			})
			return
		}

		log.Printf("riot account lookup failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "アカウント情報を取得できませんでした"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"puuid":    account.PUUID,
		"gameName": account.GameName,
		"tagLine":  account.TagLine,
	})
}

func (h *RiotHandler) GetMatchIDs(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	if gameName == "" || tagLine == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine を指定してください",
		})
		return
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	matchIDs, err := h.client.GetMatchIDs(account.PUUID, 0, 5)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"matchIds": matchIDs,
	})
}

// GetMatch は試合 ID 1件の詳細を返す。
func (h *RiotHandler) GetMatch(c *gin.Context) {
	matchID := c.Query("matchId")
	if matchID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "matchId を指定してください",
		})
		return
	}

	detail, err := h.client.GetMatch(matchID)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	c.JSON(http.StatusOK, detail)
}

// GetItemEvents は試合のアイテム操作を時系列で返す。
func (h *RiotHandler) GetItemEvents(c *gin.Context) {
	matchID := c.Query("matchId")
	if matchID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "matchId を指定してください",
		})
		return
	}

	events, err := h.client.GetItemEvents(matchID)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"matchId": matchID,
		"items":   events,
	})
}

// SaveMatch は試合1件をデータベースへ保存する。
func (h *RiotHandler) SaveMatch(c *gin.Context) {
	matchID := c.Query("matchId")
	if matchID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "matchId を指定してください",
		})
		return
	}

	detail, err := h.client.GetMatch(matchID)
	if err != nil {
		writeRiotError(c, err)
		return
	}
	events, err := h.client.GetItemEvents(matchID)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	created, err := service.SaveMatch(h.db, detail, events)
	if err != nil {
		log.Printf("save match failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "試合を保存できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"matchId": matchID,
		"created": created,
	})
}

// SaveRecentMatches は同じプレイヤーの試合を保存する。
// count の省略時は 20、最大も 20。start は先頭から飛ばす件数で、省略時は 0。
// 保存済みの試合は Riot を呼ばない。
func (h *RiotHandler) SaveRecentMatches(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	if gameName == "" || tagLine == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine を指定してください",
		})
		return
	}

	count := 20
	if raw := c.Query("count"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 20 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "count は 1 から 20 で指定してください",
			})
			return
		}
		count = parsed
	}

	start := 0
	if raw := c.Query("start"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "start は 0 以上で指定してください",
			})
			return
		}
		start = parsed
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	matchIDs, err := h.client.GetMatchIDs(account.PUUID, start, count)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	results := make([]gin.H, 0, len(matchIDs))
	for _, matchID := range matchIDs {
		exists, err := service.MatchExists(h.db, matchID)
		if err != nil {
			log.Printf("save match failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "試合を保存できませんでした",
			})
			return
		}
		if exists {
			results = append(results, gin.H{"matchId": matchID, "created": false})
			continue
		}

		detail, err := h.client.GetMatch(matchID)
		if err != nil {
			writeRiotError(c, err)
			return
		}
		events, err := h.client.GetItemEvents(matchID)
		if err != nil {
			writeRiotError(c, err)
			return
		}

		created, err := service.SaveMatch(h.db, detail, events)
		if err != nil {
			log.Printf("save match failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "試合を保存できませんでした",
			})
			return
		}
		results = append(results, gin.H{"matchId": matchID, "created": created})
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

// SaveRanks はランク未設定の参加者に、現在のソロランクを保存する。
func (h *RiotHandler) SaveRanks(c *gin.Context) {
	players, err := service.PlayersMissingRank(h.db)
	if err != nil {
		log.Printf("load players failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ランクを保存できませんでした",
		})
		return
	}

	updated := 0
	unranked := 0
	for _, player := range players {
		rank, err := h.client.GetSoloRank(player.PUUID)
		if err != nil {
			log.Printf("rank lookup failed after updated=%d: %v", updated, err)
			writeRiotError(c, err)
			return
		}
		if rank == "" {
			unranked++
			continue
		}

		if err := service.UpdateEmptyRanks(h.db, map[uint]string{player.ID: rank}); err != nil {
			log.Printf("save ranks failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "ランクを保存できませんでした",
			})
			return
		}
		updated++
	}

	c.JSON(http.StatusOK, gin.H{
		"updatedPlayers":  updated,
		"unrankedPlayers": unranked,
	})
}

// SyncItems は指定パッチのアイテム名と画像URLを保存する。
func (h *RiotHandler) SyncItems(c *gin.Context) {
	patch := c.Query("patch")
	if patch == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "patch を指定してください",
		})
		return
	}

	items, err := ddragon.Items(patch)
	if err != nil {
		log.Printf("load items failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "アイテム一覧を取得できませんでした",
		})
		return
	}

	saved, err := service.SaveItems(h.db, items)
	if err != nil {
		log.Printf("save items failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "アイテムを保存できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"patch": patch,
		"saved": saved,
	})
}

// SyncChampions は指定パッチのチャンピオン名と画像URLを保存する。
func (h *RiotHandler) SyncChampions(c *gin.Context) {
	patch := c.Query("patch")
	if patch == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "patch を指定してください",
		})
		return
	}

	champions, err := ddragon.Champions(patch)
	if err != nil {
		log.Printf("load champions failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "チャンピオン一覧を取得できませんでした",
		})
		return
	}

	saved, err := service.SaveChampions(h.db, champions)
	if err != nil {
		log.Printf("save champions failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "チャンピオンを保存できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"patch": patch,
		"saved": saved,
	})
}

// SyncRunes は指定パッチのルーン名と画像URLを保存する。
func (h *RiotHandler) SyncRunes(c *gin.Context) {
	patch := c.Query("patch")
	if patch == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "patch を指定してください",
		})
		return
	}

	runes, err := ddragon.Runes(patch)
	if err != nil {
		log.Printf("load runes failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "ルーン一覧を取得できませんでした",
		})
		return
	}

	saved, err := service.SaveRunes(h.db, runes)
	if err != nil {
		log.Printf("save runes failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ルーンを保存できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"patch": patch,
		"saved": saved,
	})
}

func writeRiotError(c *gin.Context, err error) {
	var apiErr *riot.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "データが見つかりません"})
		return
	}
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests {
		log.Printf("riot rate limit exceeded: retry-after=%s", apiErr.RetryAfter)
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "リクエストが多すぎます。しばらく待ってから再試行してください",
		})
		return
	}

	log.Printf("riot request failed: %v", err)
	c.JSON(http.StatusBadGateway, gin.H{"error": "Riot API から取得できませんでした"})
}
