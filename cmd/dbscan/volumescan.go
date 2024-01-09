package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var volumeScanCmd = &cobra.Command{
	Use:"scanvolume",
	Short: "Scan a mounted volume",
	PreRun:func(cmd* cobra.Command,args[]string){
		volPath,_ := cmd.Flags().GetString("path")
		if volPath == ""{
			log.Fatal("A valid path is required")
		}
	},
	
	Run:func(cmd* cobra.Command,args[]string){
		volPath,_ := cmd.Flags().GetString("path")
		database.ScanVolumeForDetectingDbs(volPath)
	},
}