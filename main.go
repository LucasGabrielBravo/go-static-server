package main

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	e := echo.New()

	e.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		HTML5:  true,
		Root:   "./public",
		Browse: true,
	}))

	e.GET("/*", func(c *echo.Context) error {
		return echo.ErrNotFound
	})

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("Failed to start server: " + err.Error())
	}
}
