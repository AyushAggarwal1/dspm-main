package api

import (
	"github.com/gofiber/fiber/v2"
)
func InitFiberRouter()*fiber.App{
	app := fiber.New()
	
	apiGroup := app.Group("/api")
	apiGroup.Get("/detectdb",DetectDbs)
	return app
}