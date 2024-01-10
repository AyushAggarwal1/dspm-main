package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/spf13/cobra"
	log "github.com/sirupsen/logrus"
)

var setupCmd = &cobra.Command{
	Use:"setup",
	Short:"Pre-setup for piidata scanning",
	Run:func(cmd* cobra.Command,args[]string){
		log.Info("Setting up databases")
		database.SetupDatabases()
	},
}