package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/spf13/cobra"
)

var scanAllCmd = &cobra.Command{
	Use:"scanall",
	Short:"Auto-detect and scan all the databases",
	PreRun:func(cmd* cobra.Command,args[]string){

	},
	Run:func(cmd* cobra.Command,args[]string){
		database.ScanAllDatabases()
	},
}