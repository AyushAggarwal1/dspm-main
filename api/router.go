package api

import (
	"github.com/gofiber/fiber/v2"
)
func InitFiberRouter()*fiber.App{
	app := fiber.New()
	return app
}