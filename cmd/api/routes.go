package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func routes() *echo.Echo {
	e := echo.New()

	// routes
	e.GET("/healthz", healthHandler)

	return e
}

func healthHandler(c *echo.Context) error {
	payload := map[string]string{
		"status": "ok",
	}
	return c.JSON(http.StatusOK, payload)
}
