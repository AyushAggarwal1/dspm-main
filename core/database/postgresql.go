package database

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	// "github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PiiData struct{
	TableName string
	SchemaName string
	Description string
	ColumnName string
	Value string
}

func ConnectToPostgres(dbName string) *gorm.DB {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerPath := path.Join(configDir, "scanner.toml")
	config := scanner.ReadScannerConfig(scannerPath)
	userName := config.PostgreSqlUser
	password := config.PostgreSqlPass
	port := config.PostgreSqlPort
	var dsn string

	if dbName == "" {
		dsn = fmt.Sprintf("host=localhost user=%s password=%s port=%d sslmode=disable", userName, password, port)
	} else {
		dsn = fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=%d sslmode=disable", userName, password, dbName, port)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err.Error())
	}

	return db
}

func DisconnectPostgres(db *gorm.DB) {
	d, err := db.DB()
	if err != nil {
		log.Fatal(err.Error())
	}
	d.Close()
}

func PostgresListSchemas(dbName string) {
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	var schemaNames []string
	db.Raw("SELECT schema_name from information_schema.schemata").Scan(&schemaNames)
	log.Info(schemaNames)
}

func PostgresListTables(schemaName, dbName string) {
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	var tableNames []string
	query := fmt.Sprintf("SELECT table_name FROM information_schema.tables WHERE table_schema='%s'", schemaName)
	db.Raw(query).Scan(&tableNames)
	log.Info(tableNames)
}

func PostgresListDatabases() {
	db := ConnectToPostgres("")
	defer DisconnectPostgres(db)
	var dbNames []string
	db.Raw("SELECT datname FROM pg_database WHERE datistemplate = false;").Scan(&dbNames)
	log.Info("Available databases: ", dbNames)
}

func ScanAllPostgreSqlTableData(dbName, schemaName string) {
	var query string
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	var tableNames []string
	query = fmt.Sprintf("SELECT table_name FROM information_schema.tables WHERE table_schema='%s'", schemaName)
	db.Raw(query).Scan(&tableNames)

	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	rulesPath := path.Join(configDir, "rules.toml")
	scannerPath := path.Join(configDir, "scanner.toml")
	rules := scanner.ReadDetectionRules(rulesPath)
	scannerConfig := scanner.ReadScannerConfig(scannerPath)
	rowCounter := scannerConfig.RowCounter
	samplingCounter := scannerConfig.SamplingCounter
	
	for _, tableName := range tableNames {
		log.Warn("Scanning data for the table ", tableName)
		var tableData []map[string]interface{}
		query := fmt.Sprintf("SELECT * FROM %s.%s ORDER BY RANDOM() LIMIT %d", schemaName, tableName, rowCounter)

		dataMap := make(map[string]PiiData)

		for i:=0;i<samplingCounter;i++{
			result := db.Raw(query).Scan(&tableData)
			if result.Error != nil{
				log.Error(result.Error)
			}else{
				for _,rowItems := range tableData{
					for key,value := range rowItems{
						valueStr := fmt.Sprintf("%v",value)
						matchingRule := piiscanner.DetectPiiString(valueStr,rules)
						if matchingRule != nil{
							keyValueStr := fmt.Sprintf("%s_%s",key,valueStr)
							md5Sum := md5.Sum([]byte(keyValueStr))
							md5Hash := hex.EncodeToString(md5Sum[:])
							dataMap[md5Hash] = PiiData{
								Description: matchingRule.Description,
								TableName:tableName,
								SchemaName:schemaName,
								ColumnName: key,
								Value:valueStr,
							}
						}
					}
				}
			}
		}

		for _,piiData := range dataMap{
			log.Info("----------------------------------------------------------")
			message := fmt.Sprintf("In the column %s of %s.%s", piiData.ColumnName, piiData.SchemaName, piiData.TableName)
			log.Info(message)
			log.Info(piiData.Description," : ",piiData.Value)
			log.Info("----------------------------------------------------------")
		}
		// query := fmt.Sprintf("SELECT * FROM %s.%s ORDER BY RANDOM() LIMIT %d", schemaName, tableName, rowCounter)
		// result := db.Raw(query).Scan(&tableData)
		// if result.Error != nil {
		// 	log.Error(result.Error)
		// } else {
		// 	for _, rowItems := range tableData {
		// 		for key, value := range rowItems {
		// 			valueStr := fmt.Sprintf("%v", value)
		// 			desc := piiscanner.DetectPiiString(valueStr, rules)
		// 			if desc != "" {
		// 				log.Info("----------------------------------------------------------")
		// 				message := fmt.Sprintf("In the column %s of %s.%s", key, schemaName, tableName)
		// 				log.Info(message)
		// 				log.Info(desc," : ",value)
		// 				log.Info("----------------------------------------------------------")
		// 			}
		// 		}
		// 	}
		// }
	}
}
