package main

import (
	// "fmt"
	"os"

	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var listDbsCmd = &cobra.Command{
	Use:   "listdatabases",
	Short: "List all the databases",
	Run: func(cmd *cobra.Command, args []string) {
		dbms, _ := cmd.Flags().GetString("dbms")
		if dbms == "mongodb" {
			log.Info("Listing databases for mongodb")
			database.MongoListDatabases()
		} else if dbms == "mysql" {
		} else if dbms == "postgresql" {
			database.PostgresListDatabases()
		} else {
			log.Error("Invalid dbms. Available modes are mongodb, mysql, postgresql")
		}
	},
}

var listSchemasCmd = &cobra.Command{
	Use:   "listschemas",
	Short: "List schemas within a database",
	PreRun: func(cmd *cobra.Command, args []string) {
		dbms,_ := cmd.Flags().GetString("dbms")
		if dbms == "postgresql"{
			dbName,_ := cmd.Flags().GetString("dbname")
			if dbName == ""{
				log.Fatal("Error! --dbname field required")
			}else{
				database.PostgresListSchemas(dbName)
			}
		}else{
			log.Fatal("Error! Provided dbms doesn't support schemas")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {

	},
}

var listTablesCmd = &cobra.Command{
	Use:   "listtables",
	Short: "List all the tables/collections in a database",
	PreRun: func(cmd *cobra.Command, args []string) {
		dbms, _ := cmd.Flags().GetString("dbms")
		dbname, _ := cmd.Flags().GetString("dbname")
		if dbms == "" {
			log.Error("Valid dbms required (mongodb / mysql / postgresql)")
			os.Exit(1)
		}
		if dbname == "" {
			log.Error("Database name cannot be empty")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		dbms, _ := cmd.Flags().GetString("dbms")
		dbname, _ := cmd.Flags().GetString("dbname")

		if dbms == "mongodb" {
			database.MongoListCollections(dbname)
		}
	},
}
