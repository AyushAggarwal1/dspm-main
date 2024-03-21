package main

import (
	"fmt"

	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var setupAzureCmd = &cobra.Command{
	Use:   "setup_azure",
	Short: "Pre-setup for PIIdata scanning in Azure environment",
	Run: func(cmd *cobra.Command, args []string) {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              "https://dd1b78ec77b5b8552ddb39550cb341c7@o1164134.ingest.us.sentry.io/4506859192254464",
			TracesSampleRate: 1.0,
		})
		if err != nil{
			log.Fatal(err)
		}
		sentry.CaptureMessage("Setting up databases in Azure Virtual Machine")
		instanceScanInfoId,_ := cmd.Flags().GetString("instanceScanInfoId")
		requestSecret,_ := cmd.Flags().GetString("requestSecret")
		dspmScannerInstanceName,_ := cmd.Flags().GetString("dspmScannerInstanceName")
		var infoMap utils.AzureScannerMetadata
		infoMap.InstanceScanInfoId = instanceScanInfoId
		infoMap.RequestSecret = requestSecret
		infoMap.DspmScannerInstanceName = dspmScannerInstanceName

		sentry.CaptureMessage("Saving scanner metadata")
		if err := infoMap.SaveScannerMetadata();err != nil{
			sentry.CaptureException(fmt.Errorf("error in saving Azure scanner metadata: %s",err))
		}
		if err := database.SetupDatabases(); err != nil{
			sentry.CaptureException(fmt.Errorf("SetupDatabases failed, starting cleanup"));
			utils.StartCleanup()
		}
	},
	PreRun: func(cmd *cobra.Command, args []string) {
		instanceScanInfoId, _ := cmd.Flags().GetString("instanceScanInfoId")
		requestSecret, _ := cmd.Flags().GetString("requestSecret")
		dspmScannerInstanceName,_ := cmd.Flags().GetString("dspmScannerInstanceName")
		if instanceScanInfoId == ""{
			log.Fatal("instanceScanInfoId cannot be empty")
		}
		if requestSecret == ""{
			log.Fatal("requestSecret cannot be empty")
		}
		if dspmScannerInstanceName == ""{
			log.Fatal("dspmScannerInstanceName cannot be empty")
		}
	},
}
