package api

import (
	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	"github.com/gofiber/fiber/v2"
)

func DetectDbs(c* fiber.Ctx)error{
	dbdetection.DetectPostgresUsingProcessName()
	return nil
}