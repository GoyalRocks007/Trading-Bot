package main

import (
	"os"
	"sync"
	"time"
	"trading-bot/boot"
	"trading-bot/controllers"
	"trading-bot/db"
	"trading-bot/internal/bot"
	feedclient "trading-bot/internal/client/feed_client"
	"trading-bot/internal/modules/db_module/order"
	executionmodule "trading-bot/internal/modules/execution_module"
	riskmodule "trading-bot/internal/modules/risk_module"
	tradestrategymodule "trading-bot/internal/modules/trade_strategy_module"
	"trading-bot/internal/modules/utils"
	"trading-bot/logger"

	cron "github.com/robfig/cron/v3"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("APP_ENV") != "prod" {
		err := godotenv.Load(".env")
		if err != nil {
			panic("env file not found")
		}
	}

	logger.Init()
	defer logger.Log.Sync()

	router := gin.Default()
	db.InitDb()

	// Register controller routes
	clientRegistery := boot.InitClientRegistery(feedclient.ZERODHA, []string{os.Getenv("KAFKA_BROKER_URL")})
	adminController := controllers.NewAdminController(clientRegistery.FeedClient)

	adminRoutes := router.Group("/admin")
	{
		adminRoutes.GET("/auth", adminController.StartAuth)
	}
	// msg := utils.NotificationEvent{To: "abhi25goyal@gmail.com", Subject: "Testing Kafka.", Body: "Kafka is working fine. Jai Shri Ram!"}
	// utils.SendEvent(&msg)

	router.GET("/callback", adminController.HandleCallback)
	// router.GET("/hello", authController.HelloWorld)

	// // Start server
	// router.Run(":8080")
	wg := &sync.WaitGroup{}
	// ---------------------------------------------
	// START HTTP SERVER (BLOCKS)
	// ---------------------------------------------
	wg.Add(1)
	go func() {
		defer wg.Done()
		err := router.Run(":8080")
		if err != nil {
			panic(err)
		}
	}()

	time.Sleep(30 * time.Second)

	bot := bot.NewBot(tradestrategymodule.ORB, executionmodule.PAPER, nil, riskmodule.SIMPLE, db.GetDbConnection(), 2*time.Minute)
	if utils.WithinMarketHours() {
		go bot.Start()
	}
	loc, _ := utils.GetLoc()
	c := cron.New(cron.WithLocation(loc))

	// Start at 9:15 AM
	c.AddFunc("15 9 * * *", func() {

		go func() {
			bot.Start()
		}()
	})

	// Stop at 3:15 PM
	c.AddFunc("15 15 * * *", func() { bot.Stop() })

	// Send Report at 5 PM
	c.AddFunc("0 17 * * *", order.SendPnLReport)

	c.Start()

	wg.Wait()
}
