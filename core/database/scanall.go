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
		} else if db == "oracle"{

		}else {
			log.Warn(db, " is not supported")
		}
	}
}

// Today I tested an approach for Azure DSPM. Instead of creating an Azure Virtual Machine
// Image, we'll be first creating a snapshot and using that snapshot, we can create disks.
// There will be one root disk and other will be just attached disks. Using that root disk,
// we can directly launch a new virtual machine where we'll be downloading dbscanner
// for further processing. Apart from that, I'm studying Azure IAM because I'm not familiar
// with it.