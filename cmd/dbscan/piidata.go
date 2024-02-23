package main

import (
	"encoding/json"
	"os"

	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var showPiiData = &cobra.Command{
	Use:"showpiidata",
	Short:"Find out all the PII data within a database and table",
	PreRun:func(cmd* cobra.Command,args[]string){
		dbms,_ := cmd.Flags().GetString("dbms")
		dbname,_ := cmd.Flags().GetString("dbname")
		schemaName,_ := cmd.Flags().GetString("schemaname")

		if dbms == ""{
			log.Fatal("Valid dbms required (mongodb/mysql/postgresql)")
		}
		if dbname == ""{
			log.Fatal("Database name is required")
		}
		if dbms == "postgresql"{
			if schemaName == ""{
				log.Fatal("Schema name cannot be empty")
			}
		}
	},
	Run:func(cmd* cobra.Command,args[]string){
		dbms,_ := cmd.Flags().GetString("dbms")
		dbName,_ := cmd.Flags().GetString("dbname")
		schemaName,_ := cmd.Flags().GetString("schemaname")
		var result interface{}
		var err error

		if dbms == "mongodb"{
			log.Info("Loading scanner rules..")
			database.ScanAllCollectionData(dbName)
		}else if dbms == "postgresql"{
			result,err = database.ScanAllPostgreSqlTableData(dbName,schemaName)
			if err != nil{
				log.Fatal(err)
			}
		}else if dbms == "mysql"{
			result,err = database.ScanAllMySQLTableData(dbName,nil)
			if err != nil{
				log.Fatal(err)
			}
		}else{
			log.Fatal("Invalid dbms. Available options are mongodb / mysql / postgresql")
		}
		jsonData,err := json.Marshal(result)
		if err != nil{
			log.Error(err)
		}else{
			os.WriteFile("/tmp/piidata.json",jsonData,0644)
		}
	},
}
