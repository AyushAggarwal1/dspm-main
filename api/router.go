package api

import (
	"github.com/gofiber/fiber/v2"
)
func InitFiberRouter()*fiber.App{
	app := fiber.New()
	
	apiGroup := app.Group("/api")

	// The path must be base64 encoded
	apiGroup.Get("/detectdbs/:path",DetectDbs)

	apiGroup.Get("/scan/:dbms/:path",ScanForPiiData)
	return app
}