package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Pre-setup for piidata scanning",
	PreRun: func(cmd *cobra.Command, args []string) {
		instanceScanInfoId, _ := cmd.Flags().GetString("instance_scan_info_id")
		requestSecret, _ := cmd.Flags().GetString("request_secret")
		if instanceScanInfoId == "" {
			log.Fatal("instance_scan_info_id cannot be empty")
		} else if requestSecret == "" {
			log.Fatal("request_secret cannot be empty")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		log.Info("Setting up databases")

		instanceScanInfoId, _ := cmd.Flags().GetString("instance_scan_info_id")
		requestSecret, _ := cmd.Flags().GetString("request_secret")

		var infoMap utils.ScannerMetadata
		infoMap.InstanceScanInfoId = instanceScanInfoId
		infoMap.RequestSecret = requestSecret
		infoMap.SaveScannerMetadata()

		database.SetupDatabases()
	},
}
