package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var listDbsCmd = &cobra.Command{
	Use:"listdatabases",
	Short: "List all the databases",
	Run:func(cmd* cobra.Command,args[]string){
		dbms, _ := cmd.Flags().GetString("dbms")
		if dbms == "mongodb"{
			log.Info("Listing databases for mongodb")
			database.MongoListDatabases()
		}else if dbms == "mysql"{
		}else if dbms == "postgresql"{

		}else{
			log.Error("Invalid dbms. Available modes are mongodb, mysql, postgresql")
		}
	},
}

var listTablesCmd = &cobra.Command{
	Use:"listtables",
	Short: "List all the tables/collections in a database",
	Run:func(cmd* cobra.Command,args[]string){

	},
}