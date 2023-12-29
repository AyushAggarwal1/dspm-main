package main

import (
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
		if dbname == "postgresql"{
			if schemaName == ""{
				log.Fatal("Schema name cannot be empty")
			}
		}
	},
	Run:func(cmd* cobra.Command,args[]string){
		dbms,_ := cmd.Flags().GetString("dbms")
		dbName,_ := cmd.Flags().GetString("dbname")
		schemaName,_ := cmd.Flags().GetString("schemaname")

		if dbms == "mongodb"{
			log.Info("Loading scanner rules..")
			database.ScanAllCollectionData(dbName)
		}else if dbms == "postgresql"{
			database.ScanAllPostgreSqlTableData(dbName,schemaName)
		}else if dbms == "mysql"{
			database.ScanAllMySQLTableData(dbName)
		}else{
			log.Error("Invalid dbms. Available options are mongodb / mysql / postgresql")
		}
	},
}
