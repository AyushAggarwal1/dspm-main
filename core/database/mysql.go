package database

import (
	"database/sql"
	"fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	_ "github.com/go-sql-driver/mysql"
	log "github.com/sirupsen/logrus"
)

var db *sql.DB

func connectMySQL() *sql.DB {
	// Replace the connection parameters with your MySQL server details
	// I have to find our what exactly is my server detail
	dsn := "root:Ishaan@@10@tcp(localhost:3306)/"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	return db
}

func disconnectMySQL() {
	if db != nil {
		err := db.Close()
		if err != nil {
			log.Error(err)
		}
	}
}

func MySQLListDatabases() {
	db := connectMySQL()
	defer disconnectMySQL()

	rows, err := db.Query("SHOW DATABASES")
	if err != nil {
		log.Error(err)
		return
	}
	defer rows.Close()

	var dbName string
	for rows.Next() {
		err := rows.Scan(&dbName)
		if err != nil {
			log.Error(err)
			continue
		}
		log.Info(dbName)
	}
}

func MySQLListTables(dbName string) {
	db := connectMySQL()
	defer disconnectMySQL()

	rows, err := db.Query(fmt.Sprintf("SHOW TABLES FROM %s", dbName))
	if err != nil {
		log.Error(err)
		return
	}
	defer rows.Close()

	var tableName string
	for rows.Next() {
		err := rows.Scan(&tableName)
		if err != nil {
			log.Error(err)
			continue
		}
		log.Info(tableName)
	}
}

func ScanAllTableData(dbName, tableName string) {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerConfigFile := path.Join(configDir, "scanner.toml")
	sampleSize := scanner.ReadScannerConfig(scannerConfigFile).Samplesize
	log.Info(sampleSize)
	log.Info("Scanning all the data in table " + tableName)

	db := connectMySQL()
	defer disconnectMySQL()

	rows, err := db.Query(fmt.Sprintf("SELECT * FROM %s.%s ORDER BY RAND() LIMIT %d", dbName, tableName, sampleSize))
	if err != nil {
		log.Error(err)
		return
	}
	defer rows.Close()

	// Assuming the table has columns col1, col2, col3, etc.
	columns, err := rows.Columns()
	if err != nil {
		log.Error(err)
		return
	}

	values := make([]interface{}, len(columns))
	for i := range values {
		values[i] = new(sql.RawBytes)
	}

	for rows.Next() {
		err := rows.Scan(values...)
		if err != nil {
			log.Error(err)
			continue
		}

		rowData := make(map[string]interface{})
		for i, col := range columns {
			val := values[i].(*sql.RawBytes)
			rowData[col] = string(*val)
		}
		log.Info(rowData)
	}
}
