package database

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	_ "github.com/go-sql-driver/mysql"
)

func ConnectToMySQL(dbName string) (*sql.DB, error) {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerPath := path.Join(configDir, "scanner.toml")
	config := scanner.ReadScannerConfig(scannerPath)

	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.MySQLUser, config.MySQLPass, config.MySQLHost, config.MySQLPort, dbName))
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	return db, nil
}

func DisconnectMySQL(db *sql.DB) {
	err := db.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func MySQLListTables(dbName string) {
	db, err := ConnectToMySQL(dbName)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer DisconnectMySQL(db)

	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		log.Fatal(err)
		return
	}
	defer rows.Close()

	var tableName string
	var tableNames []string
	for rows.Next() {
		err := rows.Scan(&tableName)
		if err != nil {
			log.Fatal(err)
			return
		}
		tableNames = append(tableNames, tableName)
	}

	log.Println("Tables in database:", dbName, "are", tableNames)
}

func ScanAllMySQLTableData(dbName, schemaName string) {
	db, err := ConnectToMySQL(dbName)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer DisconnectMySQL(db)

	rows, err := db.Query(fmt.Sprintf("SHOW TABLES FROM `%s` LIKE '%s'", dbName, schemaName))
	if err != nil {
		log.Fatal(err)
		return
	}
	defer rows.Close()

	var tableName string
	var tableNames []string
	for rows.Next() {
		err := rows.Scan(&tableName)
		if err != nil {
			log.Fatal(err)
			return
		}
		tableNames = append(tableNames, tableName)
	}

	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	rulesPath := path.Join(configDir, "rules.toml")
	scannerPath := path.Join(configDir, "scanner.toml")
	rules := scanner.ReadDetectionRules(rulesPath)
	scannerConfig := scanner.ReadScannerConfig(scannerPath)
	rowCounter := scannerConfig.RowCounter
	samplingCounter := scannerConfig.SamplingCounter

	for _, tableName := range tableNames {
		log.Println("Scanning data for the table", tableName)
		var tableData []map[string]interface{}
		query := fmt.Sprintf("SELECT * FROM `%s`.`%s` ORDER BY RAND() LIMIT %d", schemaName, tableName, rowCounter)

		dataMap := make(map[string]PiiData)

		for i := 0; i < samplingCounter; i++ {
			rows, err := db.Query(query)
			if err != nil {
				log.Fatal(err)
				return
			}
			defer rows.Close()

			columns, err := rows.Columns()
			if err != nil {
				log.Fatal(err)
				return
			}

			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))

			for i := range columns {
				valuePtrs[i] = &values[i]
			}

			for rows.Next() {
				err := rows.Scan(valuePtrs...)
				if err != nil {
					log.Fatal(err)
					return
				}

				rowData := make(map[string]interface{})
				for i, col := range columns {
					val := values[i]
					switch val := val.(type) {
					case []byte:
						rowData[col] = string(val)
					default:
						rowData[col] = val
					}
				}

				tableData = append(tableData, rowData)
			}

			for _, rowItems := range tableData {
				for key, value := range rowItems {
					valueStr := fmt.Sprintf("%v", value)
					matchingRule := piiscanner.DetectPiiString(valueStr, rules)
					if matchingRule != nil {
						keyValueStr := fmt.Sprintf("%s_%s", key, valueStr)
						md5Sum := md5.Sum([]byte(keyValueStr))
						md5Hash := hex.EncodeToString(md5Sum[:])
						dataMap[md5Hash] = PiiData{
							Description: matchingRule.Description,
							TableName:   tableName,
							SchemaName:  schemaName,
							ColumnName:  key,
							Value:       valueStr,
						}
					}
				}
			}
		}

		for _, piiData := range dataMap {
			log.Println("----------------------------------------------------------")
			message := fmt.Sprintf("In the column %s of %s.%s", piiData.ColumnName, piiData.SchemaName, piiData.TableName)
			log.Println(message)
			log.Println(piiData.Description, ":", piiData.Value)
			log.Println("----------------------------------------------------------")
		}
	}
}
