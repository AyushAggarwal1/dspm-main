package main

import (
	"fmt"

	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	"github.com/getsentry/sentry-go"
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
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              "https://dd1b78ec77b5b8552ddb39550cb341c7@o1164134.ingest.us.sentry.io/4506859192254464",
			TracesSampleRate: 1.0,
		})
		if err != nil{
			log.Fatal(err)
		}
		sentry.CaptureMessage("Setting up databases")

		instanceScanInfoId, _ := cmd.Flags().GetString("instance_scan_info_id")
		requestSecret, _ := cmd.Flags().GetString("request_secret")

		var infoMap utils.ScannerMetadata
		infoMap.InstanceScanInfoId = instanceScanInfoId
		infoMap.RequestSecret = requestSecret

		sentry.CaptureMessage("Saving scanner metadata")
		if err = infoMap.SaveScannerMetadata(); err != nil{
			sentry.CaptureException(fmt.Errorf("error in saving scan metadata: %s",err))
		}
		
		database.SetupDatabases()
	},
}
