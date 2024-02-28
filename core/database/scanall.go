package database

import (
	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	log "github.com/sirupsen/logrus"
)

func ScanAllDatabases() {
	dbs := dbdetection.DetectAllExistingDatabases()
	var dbNames []string
	mongoMetadataDbs := map[string]bool{
		"admin":  true,
		"config": true,
		"local":  true,
	}

	for _, db := range dbs {
		if db == "mongodb" {
			dbNames := MongoListDatabases()
			for _, dbName := range dbNames {
				if !mongoMetadataDbs[dbName] {
					ScanAllCollectionData(dbName)
				}
			}
		} else if db == "postgresql" {
			log.Warn("Scanning postgresql")
			dbNames = PostgresListDatabases(nil)
			for _, dbName := range dbNames {
				schemaNames := PostgresListSchemas(dbName)
				for _, schemaName := range schemaNames {
					ScanAllPostgreSqlTableData(dbName, schemaName)
				}
			}
		} else if db == "mysql" {
			log.Warn("Scanning mysql")
			dbNames = MySqlListDatabases(nil)
			for _, dbName := range dbNames {
				ScanAllMySQLTableData(dbName, nil)
			}
		} else {
			log.Warn(db, " is not supported")
		}
	}
}
