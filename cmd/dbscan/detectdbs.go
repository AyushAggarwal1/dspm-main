package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/spf13/cobra"
)

var detectDbs = &cobra.Command{
	Use:"detectdbs",
	Short:"Find out all the major database management systems running on the system",
	Run:func(cmd* cobra.Command,args[]string){
		database.DetectAvailableDatabases()
	},
}