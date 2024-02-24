package main

import (
	"encoding/json"
	"os"

	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

type FinalScanData map[string]map[string]interface{}

var scanAllCmd = &cobra.Command{
	Use:   "scanall",
	Short: "Auto-detect and scan all the databases",
	PreRun: func(cmd *cobra.Command, args []string) {

	},
	Run: func(cmd *cobra.Command, args []string) {
		var dbNames []string
		result := make(map[string]interface{})
		dbms, _ := cmd.Flags().GetString("dbms")

		if dbms == "mysql" {
			dbNames = database.MySqlListDatabases(nil)
			for _, dbName := range dbNames {
				res, err := database.ScanAllMySQLTableData(dbName,nil)
				if err != nil {
					log.Fatal(err)
				}
				result[dbName] = res
			}
		} else if dbms == "postgresql" {
			dbNames := database.PostgresListDatabases(nil)
			for _, dbName := range dbNames {
				schemaNames := database.PostgresListSchemas(dbName)
				schemaData := make(map[string]interface{})
				for _, schemaName := range schemaNames {
					res, err := database.ScanAllPostgreSqlTableData(dbName, schemaName)
					if err != nil {
						log.Fatal(err)
					}
					if len(res) != 0 {
						schemaData[schemaName] = res
					}
				}
				result[dbName] = schemaData
			}
		} else if dbms == "mongodb" {
			log.Info("Scanning mongodb")
			dbNames := database.MongoListDatabases()
			for _, dbName := range dbNames {
				res, err := database.ScanAllCollectionData(dbName)
				if err != nil {
					log.Fatal(err)
				}
				if len(res) != 0 {
					result[dbName] = res
				}
			}
		} else {
			finalScanData := make(FinalScanData)
			dbs := dbdetection.DetectAllExistingDatabases()
			log.Info(dbs)
			var postInfo utils.PostInfo
			postInfo.Url = "https://acs-backend-dev.clouddefenseai.com/awsDspmScanResult/setIsDatabasePresent"
			postInfo.Headers = make(map[string]string)
			postInfo.Headers["request-secret"] = "aaaa"
			data := make(map[string]string)
			if len(dbs)==0{
				data["isThereADb"] = "false"
			}else{
				data["isThereADb"] = "true"
			}
			jsonData,err := json.Marshal(data)
			if err != nil{
				log.Fatal(err)
			}
			postInfo.RequestBody = jsonData
			postInfo.CreatePostRequest()

			for _, dbMs := range dbs {
				if dbMs == "mysql" {
					allresult := make(map[string]interface{})

					dbNames = database.MySqlListDatabases(nil)
					for _, dbName := range dbNames {
						res, err := database.ScanAllMySQLTableData(dbName,nil)
						if err != nil {
							log.Fatal(err)
						}
						allresult[dbName] = res
					}
					finalScanData["mysql"] = allresult
				} else if dbMs == "postgresql" {
					allresult := make(map[string]interface{})
					dbNames := database.PostgresListDatabases(nil)
					for _, dbName := range dbNames {
						schemaNames := database.PostgresListSchemas(dbName)
						schemaData := make(map[string]interface{})
						for _, schemaName := range schemaNames {
							res, err := database.ScanAllPostgreSqlTableData(dbName, schemaName)
							if err != nil {
								log.Fatal(err)
							}
							if len(res) != 0 {
								schemaData[schemaName] = res
							}
						}
						allresult[dbName] = schemaData
					}
					finalScanData["postgresql"] = allresult
				} else if dbMs == "mongodb" {
					log.Info("Scanning mongodb")
					allresult := make(map[string]interface{})
					dbNames := database.MongoListDatabases()
					for _, dbName := range dbNames {
						res, err := database.ScanAllCollectionData(dbName)
						if err != nil {
							log.Fatal(err)
						}
						if len(res) != 0 {
							allresult[dbName] = res
						}
					}
					finalScanData["mongodb"] = allresult
				}
			}
			jsonData,err = json.Marshal(finalScanData)
			if err != nil{
				log.Fatal(err)
			}
			os.WriteFile("/piidata.json",jsonData,0644)
			return
		}
		jsonData, err := json.Marshal(result)
		if err != nil {
			log.Fatal(err)
		}
		os.WriteFile("/tmp/piidata.json", jsonData, 0644)
	},
}
