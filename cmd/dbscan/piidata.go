package main

import (
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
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

		if dbms == ""{
			log.Error("Valid dbms required (mongodb/mysql.postgresql)")
			os.Exit(1)
		}
		if dbname == ""{
			log.Error("Database name is required")
			os.Exit(1)
		}
	},
	Run:func(cmd* cobra.Command,args[]string){
		dbms,_ := cmd.Flags().GetString("dbms")
		dbName,_ := cmd.Flags().GetString("dbname")

		if dbms == "mongodb"{
			log.Info("Loading scanner rules..")
			rulesPath := path.Join(ConfigDir,"rules.toml")
			rules := scanner.ReadDetectionRules(rulesPath)
			log.Info(rules)
			database.ScanAllCollectionData(dbName)
		}else{
			log.Error("Invalid dbms. Available options are mongodb / mysql / postgresql")
		}
	},
}