package main

import (
	"log"
	"os"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/api"
	"github.com/klawisha012/poe2-craft-profit/backend/internal/market"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	league := os.Getenv("POE2_LEAGUE")
	poesessid := os.Getenv("POE2_POESESSID")

	mkt := market.NewService(league, poesessid)
	h := api.NewHandler(mkt)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${time_rfc3339} ${method} ${uri} -> ${status} (${latency_human})\n",
	}))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://localhost:3001", "http://127.0.0.1:3001"},
		AllowMethods: []string{echo.GET, echo.POST, echo.OPTIONS},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	g := e.Group("/api")
	g.GET("/health", h.Health)
	g.GET("/dashboard", h.Dashboard)
	g.POST("/simulate", h.Simulate)
	g.POST("/market/refresh", h.RefreshMarket)
	g.POST("/market/scan", h.StartScan)
	g.POST("/market/scan/stop", h.StopScan)
	g.GET("/market/scan/status", h.ScanStatus)
	g.POST("/trade/refresh", h.RefreshTrade)
	g.POST("/config", h.SaveConfig)

	log.Printf("PoE 2 Craft Profit API (Go Echo) listening on http://127.0.0.1:%s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
