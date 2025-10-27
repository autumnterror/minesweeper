package net

import (
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"minesweeper/internal/manager2"
	"net/http"
)

type Echo struct {
	echo *echo.Echo
	m    manager2.Repo
}

func New(
	m manager2.Repo,
) *Echo {
	e := &Echo{
		echo: echo.New(),
		m:    m,
	}

	e.echo.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:5500", "http://127.0.0.1:5500", "http://localhost:8080"},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.PATCH, echo.OPTIONS},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))

	api := e.echo.Group("/api")
	{
		api.GET("/health", e.Healthz)
		game := api.Group("/game")
		{
			game.GET("", e.GetGame)
			game.POST("", e.CreateGame)
			game.DELETE("", e.RemoveGame)

			game.PUT("/flag", e.Flag)
			game.PUT("/tap", e.Tap)
		}
	}
	e.echo.Static("/", "./html")

	return e
}

func (e *Echo) MustRun(port int) {
	const op = "net.Run"

	if err := e.echo.Start(fmt.Sprintf(":%d", port)); err != nil && !errors.Is(http.ErrServerClosed, err) {
		e.echo.Logger.Fatal(err)
	}
}

func (e *Echo) Stop() error {
	const op = "net.Stop"

	if err := e.echo.Close(); err != nil {
		return err
	}
	return nil
}
