package database

// import (
// 	"fmt"
// 	"os"
// 	"path"

// 	"github.com/clouddefenseai/dbscanner/cmd/scanner"
// 	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
// 	log "github.com/sirupsen/logrus"
// 	"gorm.io/driver/mysql"
// 	"gorm.io/gorm"
// )

// func ConnectToMySQL(dbName string) *gorm.DB {
// 	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
// 	scannerPath := path.Join(configDir, "scanner.toml")
// 	config := scanner.ReadScannerConfig(scannerPath)
// 	userName := config.MySQLUser
// 	password := config.MySQLPass
// 	host := config.MySQLHost
// 	port := config.MySQLPort
// 	var dsn string

// 	if dbName == "" {
// 		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local", userName, password, host, port)
// 	} else {
// 		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", userName, password, host, port, dbName)
// 	}
	
// 	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
// 	if err != nil {
// 		return nil,err
// 	}

// 	return db, nil
// }

// func DisconnectMySQL(db *gorm.DB) {
// 	d, err := db.DB()
// 	if err != nil {
// 		log.Fatal(err.Error())
// 	}
// 	d.Close()
// }

// func MySQLListSchemas(dbName string) {
// 	db := ConnectToMySQL(dbName)
// 	defer DisconnectMySQL(db)
// 	var schemaNames []string
// 	db.Raw("SHOW DATABASES").Scan(&schemaNames)
// 	log.Info(schemaNames)
// }

// func MySQLListTables(schemaName, dbName string) {
// 	db := ConnectToMySQL(dbName)
// 	defer DisconnectMySQL(db)
// 	var tableNames []string
// 	query := fmt.Sprintf("SHOW TABLES FROM `%s`", schemaName)
// 	db.Raw(query).Scan(&tableNames)
// 	log.Info(tableNames)
// }

// func MySQLListDatabases() {
// 	db := ConnectToMySQL("")
// 	defer DisconnectMySQL(db)
// 	var dbNames []string
// 	db.Raw("SHOW DATABASES").Scan(&dbNames)
// 	log.Info("Available databases: ", dbNames)
// }

// func ScanAllMySQLTableData(dbName, schemaName string) {
// 	var query string
// 	db := ConnectToMySQL(dbName)
// 	defer DisconnectMySQL(db)
// 	var tableNames []string
// 	query = fmt.Sprintf("SHOW TABLES FROM `%s`", schemaName)
// 	db.Raw(query).Scan(&tableNames)

// 	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
// 	rulesPath := path.Join(configDir, "rules.toml")
// 	scannerPath := path.Join(configDir, "scanner.toml")
// 	rules := scanner.ReadDetectionRules(rulesPath)
// 	scannerConfig := scanner.ReadScannerConfig(scannerPath)
// 	rowCounter := scannerConfig.RowCounter

// 	for _, tableName := range tableNames {
// 		log.Warn("Scanning data for the table ", tableName)
// 		var tableData []map[string]interface{}
// 		query := fmt.Sprintf("SELECT * FROM `%s`.`%s` ORDER BY RAND() LIMIT %d", schemaName, tableName, rowCounter)
// 		result := db.Raw(query).Scan(&tableData)
// 		if result.Error != nil {
// 			log.Error(result.Error)
// 		} else {
// 			for _, rowItems := range tableData {
// 				for key, value := range rowItems {
// 					valueStr := fmt.Sprintf("%v", value)
// 					desc := piiscanner.DetectPiiString(valueStr, rules)
// 					if desc != "" {
// 						log.Info("----------------------------------------------------------")
// 						message := fmt.Sprintf("In the column %s of %s.%s", key, schemaName, tableName)
// 						log.Info(message)
// 						log.Info(desc, " : ", value)
// 						log.Info("----------------------------------------------------------")
// 					}
// 				}
// 			}
// 		}
// 	}
// }
