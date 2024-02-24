package api

import (
	"encoding/base64"
	// log "github.com/sirupsen/logrus"
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/gofiber/fiber/v2"
)

func DetectDbs(c* fiber.Ctx)error{
	base64EncodedPath := c.Params("path")
	decodedPath,err := base64.StdEncoding.DecodeString(base64EncodedPath)
	if err != nil{
		return err
	}
	availableDbs,err := database.ScanVolumeForDetectingDbs(string(decodedPath))
	if err != nil{
		return c.JSON(map[string]string{
			"error":err.Error(),
		})
	}
	jsonData := map[string][]string{
		"databases":availableDbs,
	}
	return c.JSON(jsonData)
}

func ScanForPiiData(c* fiber.Ctx)error{
	dbms := c.Params("dbms")
	allData := make(map[string]interface{})
	if dbms == "mysql"{
		dbs := database.MySqlListDatabases(nil)
		for _,dbName := range dbs{
			result,err := database.ScanAllMySQLTableData(dbName,nil)
			if err != nil{
				return c.SendString(err.Error())
			}
			allData[dbName] = result
		}
	}else if dbms == "postgresql"{
		dbs := database.PostgresListDatabases(nil)
		for _,dbName := range dbs{
			schemaNames := database.PostgresListSchemas(dbName)
			schemaData := make(map[string]interface{})
			for _,schemaName := range schemaNames{
				result,err := database.ScanAllPostgreSqlTableData(dbName,schemaName)
				if err != nil{
					return c.SendString(err.Error())
				}
				schemaData[schemaName] = result
			}
			allData[dbName] = schemaData
		}
	}else if dbms == "mongodb"{

	}
	return c.JSON(allData)
}