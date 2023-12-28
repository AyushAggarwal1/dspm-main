package database

import (
	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	log "github.com/sirupsen/logrus"
)

func DetectAvailableDatabases(){
	var status bool
	status = dbdetection.DetectPostgreSql()
	if status{
		log.Warn("Found PostgreSQL")
	}
	status = dbdetection.DetectMySql()
	if status{
		log.Warn("Found MySQL")
	}
	status = dbdetection.DetectMongo()
	if status{
		log.Warn("Found MongoDB")
	}
}