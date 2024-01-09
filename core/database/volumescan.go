package database

import (
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	"github.com/gofiber/fiber/v2/log"
)

func ScanVolumeForDetectingDbs(volPath string) ([]string, error) {
	var availableDbs []string
	_, err := os.Stat(volPath)
	if err != nil {
		return []string{}, err
	}
	log.Info("Starting dbscanner at ", volPath)
	lookupPaths, err := utils.GetLookupPaths(path.Join(volPath, "/etc/environment"))
	if err != nil {
		return []string{}, err
	}
	mysqlStatus := dbdetection.DetectBinaryInLookupDirs("mysqld", lookupPaths)
	postgreSqlStatus := dbdetection.DetectPostgresqlConfigs(volPath)
	mongodbStatus := dbdetection.DetectBinaryInLookupDirs("mongod", lookupPaths)

	if mysqlStatus {
		availableDbs = append(availableDbs, "mysql")
	}
	if postgreSqlStatus {
		availableDbs = append(availableDbs, "postgresql")
	}
	if mongodbStatus {
		availableDbs = append(availableDbs, "mongodb")
	}
	return availableDbs, nil
}
