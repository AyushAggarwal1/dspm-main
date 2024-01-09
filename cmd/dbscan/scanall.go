package main

import (
	"encoding/json"
	"os"

	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var scanAllCmd = &cobra.Command{
	Use:"scanall",
	Short:"Auto-detect and scan all the databases",
	PreRun:func(cmd* cobra.Command,args[]string){

	},
	Run:func(cmd* cobra.Command,args[]string){
		var dbNames []string
		result := make(map[string]interface{})
		dbms,_ := cmd.Flags().GetString("dbms")
		if dbms == "mysql"{
			dbNames = database.MySqlListDatabases()
			for _,dbName := range dbNames{
				res,err := database.ScanAllMySQLTableData(dbName)
				if err != nil{
					log.Fatal(err)
				}
				result[dbName] = res
			}
		}else if dbms == "postgresql"{
			
		}else if dbms == "mongodb"{
		}
		// else{
		// 	database.ScanAllDatabases()
		// }
		jsonData,err := json.Marshal(result)
		if err != nil{
			log.Fatal(err)
		}
		os.WriteFile("/tmp/piidata.json",jsonData,0644)
	},
}