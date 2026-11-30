package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"lol-analysis/internal/database"
	"lol-analysis/internal/handler"
	"lol-analysis/internal/model"
	"lol-analysis/internal/riot"
)

func main() {
	// .envを読み込む
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env file")
	}

	// データベースに接続
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully")

	// テーブルを自動作成
	if err := db.AutoMigrate(
		&model.Season{},
		&model.Patch{},
		&model.Champion{},
		&model.Item{},
		&model.Rune{},
		&model.Player{},
		&model.Match{},
		&model.Participant{},
		&model.ParticipantRune{},
		&model.ParticipantItem{},
	); err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	log.Println("Database migration completed")

	// Ginサーバーを起動
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	riotClient := riot.NewClient()
	riotHandler := handler.NewRiotHandler(riotClient, db)
	r.GET("/riot/account", riotHandler.GetAccount)
	r.GET("/riot/matches", riotHandler.GetMatchIDs)
	r.GET("/riot/match", riotHandler.GetMatch)
	r.GET("/riot/match/items", riotHandler.GetItemEvents)
	r.POST("/riot/match/save", riotHandler.SaveMatch)
	r.POST("/riot/matches/save", riotHandler.SaveRecentMatches)
	r.POST("/riot/ranks/save", riotHandler.SaveRanks)
	r.POST("/items/sync", riotHandler.SyncItems)
	r.POST("/champions/sync", riotHandler.SyncChampions)
	r.POST("/runes/sync", riotHandler.SyncRunes)
	r.GET("/analysis/pool", riotHandler.GetChampionPool)
	r.GET("/analysis/matchup", riotHandler.GetMatchup)
	r.GET("/analysis/matchup/runes", riotHandler.GetMatchupRunes)
	r.GET("/analysis/matchup/items", riotHandler.GetMatchupItems)
	r.GET("/analysis/matchup/build", riotHandler.GetMatchupBuild)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
