package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"lol-analysis/internal/service"
)

// GetChampionPool は検索したプレイヤーのチャンピオンプールを返す。
func (h *RiotHandler) GetChampionPool(c *gin.Context) {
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

	pool, err := service.ChampionPool(h.db, account.PUUID)
	if err != nil {
		log.Printf("champion pool failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "チャンピオンプールを集計できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"gameName": account.GameName,
		"tagLine":  account.TagLine,
		"pool":     pool,
	})
}

// GetMatchup は相手チャンピオンに対する自分の成績を返す。
func (h *RiotHandler) GetMatchup(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	opponent := c.Query("opponent")
	if gameName == "" || tagLine == "" || opponent == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine と opponent を指定してください",
		})
		return
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	matchup, err := service.MatchupAgainst(h.db, account.PUUID, opponent)
	if err != nil {
		log.Printf("matchup failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "対面成績を集計できませんでした",
		})
		return
	}
	opponentLabel, err := service.DisplayChampion(h.db, opponent)
	if err != nil {
		log.Printf("champion name failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "対面成績を集計できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"gameName":       account.GameName,
		"tagLine":        account.TagLine,
		"opponent":       opponentLabel,
		"records":        matchup.Records,
		"recommendation": matchup.Recommendation,
	})
}

// GetMatchupRunes は対面試合で使ったルーン構成を返す。
func (h *RiotHandler) GetMatchupRunes(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	opponent := c.Query("opponent")
	champion := c.Query("champion")
	if gameName == "" || tagLine == "" || opponent == "" || champion == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine と opponent と champion を指定してください",
		})
		return
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	runes, err := service.MatchupRunes(h.db, account.PUUID, opponent, champion)
	if err != nil {
		log.Printf("matchup runes failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ルーンを集計できませんでした",
		})
		return
	}
	opponentLabel, championLabel, err := displayPair(h, opponent, champion)
	if err != nil {
		log.Printf("champion name failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ルーンを集計できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"gameName": account.GameName,
		"tagLine":  account.TagLine,
		"opponent": opponentLabel,
		"champion": championLabel,
		"runes":    runes,
	})
}

// GetMatchupItems は対面試合のアイテム購入順を返す。
func (h *RiotHandler) GetMatchupItems(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	opponent := c.Query("opponent")
	champion := c.Query("champion")
	if gameName == "" || tagLine == "" || opponent == "" || champion == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine と opponent と champion を指定してください",
		})
		return
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	matches, err := service.MatchupItems(h.db, account.PUUID, opponent, champion)
	if err != nil {
		log.Printf("matchup items failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "購入順を集計できませんでした",
		})
		return
	}
	opponentLabel, championLabel, err := displayPair(h, opponent, champion)
	if err != nil {
		log.Printf("champion name failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "購入順を集計できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"gameName": account.GameName,
		"tagLine":  account.TagLine,
		"opponent": opponentLabel,
		"champion": championLabel,
		"matches":  matches,
	})
}

// GetMatchupBuild は対面試合の靴とコアを勝率順に返す。
func (h *RiotHandler) GetMatchupBuild(c *gin.Context) {
	gameName := c.Query("gameName")
	tagLine := c.Query("tagLine")
	opponent := c.Query("opponent")
	champion := c.Query("champion")
	if gameName == "" || tagLine == "" || opponent == "" || champion == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gameName と tagLine と opponent と champion を指定してください",
		})
		return
	}

	account, err := h.client.GetAccount(gameName, tagLine)
	if err != nil {
		writeRiotError(c, err)
		return
	}

	build, err := service.MatchupBuild(h.db, account.PUUID, opponent, champion, c.Query("position"))
	if err != nil {
		log.Printf("matchup build failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ビルドを集計できませんでした",
		})
		return
	}
	opponentLabel, championLabel, err := displayPair(h, opponent, champion)
	if err != nil {
		log.Printf("champion name failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "ビルドを集計できませんでした",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"gameName": account.GameName,
		"tagLine":  account.TagLine,
		"opponent": opponentLabel,
		"champion": championLabel,
		"position": c.Query("position"),
		"boots":    build.Boots,
		"core":     build.Core,
	})
}

func displayPair(h *RiotHandler, opponent, champion string) (string, string, error) {
	opponentLabel, err := service.DisplayChampion(h.db, opponent)
	if err != nil {
		return "", "", err
	}
	championLabel, err := service.DisplayChampion(h.db, champion)
	if err != nil {
		return "", "", err
	}
	return opponentLabel, championLabel, nil
}
