package database

import (
	"fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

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

	for _, tableName := range tableNames {
		log.Warn("Scanning data for the table ", tableName)
		var tableData []map[string]interface{}
		query := fmt.Sprintf("SELECT * FROM %s.%s ORDER BY RANDOM() LIMIT %d", schemaName, tableName, rowCounter)
		result := db.Raw(query).Scan(&tableData)
		if result.Error != nil {
			log.Error(result.Error)
		} else {
			for _, rowItems := range tableData {
				for key, value := range rowItems {
					valueStr := fmt.Sprintf("%v", value)
					desc := piiscanner.DetectPiiString(valueStr, rules)
					if desc != "" {
						log.Info("----------------------------------------------------------")
						message := fmt.Sprintf("In the column %s of %s.%s", key, schemaName, tableName)
						log.Info(message)
						log.Info(desc," : ",value)
						log.Info("----------------------------------------------------------")
					}
				}
			}
		}
	}
}
