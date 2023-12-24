package database

import (
	"fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectToPostgres(dbName string)*gorm.DB{
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerPath := path.Join(configDir,"scanner.toml")
	config := scanner.ReadScannerConfig(scannerPath)
	userName := config.PostgreSqlUser
	password := config.PostgreSqlPass
	port := config.PostgreSqlPort
	var dsn string

	if dbName == ""{
		dsn = fmt.Sprintf("host=localhost user=%s password=%s port=%d sslmode=disable",userName,password,port)
	}else{
		dsn = fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=%d sslmode=disable",userName,password,dbName,port)
	}
	db,err := gorm.Open(postgres.Open(dsn),&gorm.Config{})
	if err != nil{
		log.Fatal(err.Error())
	}

	return db
}

func DisconnectPostgres(db* gorm.DB){
	d,err := db.DB()
	if err != nil{
		log.Fatal(err.Error())
	}
	d.Close()
}

func PostgresListSchemas(dbName string){
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	var schemaNames[] string
	db.Raw("SELECT schema_name from information_schema.schemata").Scan(&schemaNames)
	log.Info(schemaNames)
}

func PostgresListTables(){
	
}
func PostgresListDatabases(){
	db := ConnectToPostgres("")
	defer DisconnectPostgres(db)
	var dbNames[] string
	db.Raw("SELECT datname FROM pg_database WHERE datistemplate = false;").Scan(&dbNames)
	log.Info("Available databases: ",dbNames)
}