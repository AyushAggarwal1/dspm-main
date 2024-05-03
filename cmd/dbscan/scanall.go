package main

import (
	"encoding/json"
	"fmt"
	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"os"
	"path"
	"strings"
)

type FinalScanData map[string]map[string]interface{}
type CleanupMetadata struct {
	AwsAccessKeyId     string `json:"awsAccessKey" validate:"required"`
	AwsSecretAccessKey string `json:"awsSecretKey" validate:"required"`
	AwsSessionToken    string `json:"awsSecretSessionToken" validate:"required"`
	InstanceId         string `json:"instanceId" validate:"required"`
	Region             string `json:"region" validate:"required"`
}

var scanAllCmd = &cobra.Command{
	Use:   "scanall",
	Short: "Auto-detect and scan all the databases",
	PreRun: func(cmd *cobra.Command, args []string) {
	},
	Run: func(cmd *cobra.Command, args []string) {
		var dbNames []string
		result := make(map[string]interface{})
		dbms, _ := cmd.Flags().GetString("dbms")
		cloudEnv := os.Getenv("CLOUD_ENV")
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              "https://dd1b78ec77b5b8552ddb39550cb341c7@o1164134.ingest.us.sentry.io/4506859192254464",
			TracesSampleRate: 1.0,
		})
		if err != nil {
			utils.StartCleanup()
			log.Fatalf("sentry.Init: %s", err)
		}

		configDir := os.Getenv("DBSCANNER_CONFIGDIR")
		log.Info("Found configdir at ",configDir)
		config, err := scanner.ReadScannerConfig(path.Join(configDir, "scanner.toml"))
		if err != nil {
			message := fmt.Errorf("in scanner.ReadScannerConfig: %s", err)
			sentry.CaptureException(message)
			utils.StartCleanup()
			log.Fatal(message)
		}

		if dbms == "mysql" {
			sentry.CaptureMessage("Starting mysql scan")
			dbNames = database.MySqlListDatabases(nil)
			for _, dbName := range dbNames {
				res, err := database.ScanAllMySQLTableData(dbName, nil)
				if err != nil {
					message := fmt.Errorf("database.ScanAllMySQLTableData:%s ", err)
					sentry.CaptureException(message)
					log.Error(message)
				}
				result[dbName] = res
			}
		} else if dbms == "postgresql" {
			sentry.CaptureMessage("Starting postgresql scan")
			dbNames := database.PostgresListDatabases(nil)
			for _, dbName := range dbNames {
				schemaNames := database.PostgresListSchemas(dbName)
				schemaData := make(map[string]interface{})
				for _, schemaName := range schemaNames {
					res, err := database.ScanAllPostgreSqlTableData(dbName, schemaName)
					if err != nil {
						message := fmt.Errorf("database.ScanAllPostgreSqlTableData:%s ", err)
						sentry.CaptureException(message)
						log.Error(message)
					}
					if len(res) != 0 {
						schemaData[schemaName] = res
					}
				}
				result[dbName] = schemaData
			}
		} else if dbms == "mongodb" {
			sentry.CaptureMessage("Starting mongodb scan")
			log.Info("Scanning mongodb")
			dbNames := database.MongoListDatabases()
			for _, dbName := range dbNames {
				res, err := database.ScanAllCollectionData(dbName)
				if err != nil {
					message := fmt.Errorf("database.ScanAllCollectionData:%s ", err)
					sentry.CaptureException(message)
					log.Error(message)
				}
				if len(res) != 0 {
					result[dbName] = res
				}
			}
		} else {
			finalScanData := make(FinalScanData)
			var scannerMetadata *utils.ScannerMetadata
			var gcpScannerMetadata *utils.GcpScannerMetadata
			var azureScannerMetadata *utils.AzureScannerMetadata

			if cloudEnv == "AWS" {
				scannerMetadata, err = utils.ReadScannerMetadata()
				if err != nil {
					sentry.CaptureException(fmt.Errorf("scanall: %s", err))
					utils.StartCleanup()
					log.Fatalf("scanall: %s", err)
				}
			} else if cloudEnv == "GCP" {
				gcpScannerMetadata, err = utils.ReadGcpScannerMetadata()
				if err != nil {
					sentry.CaptureException(fmt.Errorf("scanall: %s", err))
					utils.StartCleanup()
					log.Fatalf("scanall: %s", err)
				}
			} else if cloudEnv == "Azure"{
				azureScannerMetadata,err = utils.ReadAzureScannerMetadata()
				if err != nil{
					sentry.CaptureException(fmt.Errorf("scanall: %s", err))
					utils.StartCleanup()
					log.Fatalf("scanall: %s", err)
				}
			}

			dbs := dbdetection.DetectAllExistingDatabases()
			dbStr := fmt.Sprintf("databases found: %s", strings.Join(dbs, ","))
			sentry.CaptureMessage(dbStr)
			log.Info(dbStr)

			var postInfo utils.PostInfo
			postInfo.Headers = make(map[string]string)
			if cloudEnv == "AWS"{
				postInfo.Url = os.Getenv("CD_HOST") + config.DbStatusUrl
				postInfo.Headers["request-secret"] = scannerMetadata.RequestSecret
				postInfo.Headers["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
			}else if cloudEnv == "GCP"{
				postInfo.Url = os.Getenv("CD_HOST")+config.GcpDbStatusUrl
				postInfo.Headers["request-secret"] = gcpScannerMetadata.RequestSecret
				postInfo.Headers["instanceScanInfoId"] = gcpScannerMetadata.InstanceScanInfoId
			} else if cloudEnv == "Azure"{
				postInfo.Url = os.Getenv("CD_HOST")+config.AzureDbStatusUrl
				postInfo.Headers["request-secret"] = azureScannerMetadata.RequestSecret
				postInfo.Headers["instanceScanInfoId"] = azureScannerMetadata.InstanceScanInfoId
			}
			data := make(map[string]string)
			if len(dbs) == 0 {
				data["isThereADb"] = "false"
			} else {
				data["isThereADb"] = "true"
			}
			jsonData, err := json.Marshal(data)
			if err != nil {
				sentry.CaptureException(fmt.Errorf("error in marshaling: %s", err))
				utils.StartCleanup()
				log.Fatal(err)
			}
			postInfo.RequestBody = jsonData
			sentry.CaptureMessage(fmt.Sprintf("Posting to %s", postInfo.Url))
			resp, err := postInfo.CreatePostRequest()
			sentry.CaptureMessage(string(jsonData))
			if err != nil {
				message := fmt.Errorf("scanall: %s", err)
				log.Error(message)
				sentry.CaptureException(message)
			} else {
				defer resp.Body.Close()
			}

			for _, dbMs := range dbs {
				if dbMs == "mysql" {
					sentry.CaptureMessage("Starting mysql scan")
					allresult := make(map[string]interface{})
					dbNames = database.MySqlListDatabases(nil)
					for _, dbName := range dbNames {
						res, err := database.ScanAllMySQLTableData(dbName, nil)
						if err != nil {
							message := fmt.Errorf("in database.ScanAllMySQLTableData: %s", err)
							log.Error(message)
							sentry.CaptureException(message)
						}
						allresult[dbName] = res
					}
					finalScanData["mysql"] = allresult
				} else if dbMs == "postgresql" {
					sentry.CaptureMessage("Starting postgresql scan")
					allresult := make(map[string]interface{})
					dbNames := database.PostgresListDatabases(nil)
					for _, dbName := range dbNames {
						schemaNames := database.PostgresListSchemas(dbName)
						schemaData := make(map[string]interface{})
						for _, schemaName := range schemaNames {
							res, err := database.ScanAllPostgreSqlTableData(dbName, schemaName)

							if err != nil {
								message := fmt.Errorf("in database.ScanAllPostgreSqlTableData: %s", err)
								log.Error(message)
								sentry.CaptureException(message)
							}
							if len(res) != 0 {
								schemaData[schemaName] = res
							}
						}
						allresult[dbName] = schemaData
					}

					finalScanData["postgresql"] = allresult
				} else if dbMs == "mongodb" {
					sentry.CaptureMessage("Starting mongodb scan")
					log.Info("Scanning mongodb")
					allresult := make(map[string]interface{})
					dbNames := database.MongoListDatabases()

					for _, dbName := range dbNames {
						log.Info(dbName)
						res, err := database.ScanAllCollectionData(dbName)
						if err != nil {
							message := fmt.Errorf("in database.ScanAllCollectionData: %s", err)
							log.Error(message)
							sentry.CaptureException(message)
						}
						if len(res) != 0 {
							allresult[dbName] = res
						}
					}
					finalScanData["mongodb"] = allresult
				}else if dbMs == "oracle"{
					sentry.CaptureMessage("Starting oracle scan")
					log.Info("Scanning oracle")
					err := database.ScanOracle()
					if err != nil{
						log.Error(err)
						sentry.CaptureException(err)
					}
				}else if dbMs == "redis"{
					log.Info("Scanning redis")
					if err := database.ScanRedis();err != nil{
						log.Error(err)
					}
				}
			}
			jsonData, err = json.Marshal(finalScanData)
			if err != nil {
				sentry.CaptureException(fmt.Errorf("error in marshaling: %s", err))
				utils.StartCleanup()
				log.Fatal(err)
			}

			os.WriteFile("/tmp/piidata.json", jsonData, 0644)
			sentry.CaptureMessage("DSPM scanning is now complete")
			var newPostInfo utils.PostInfo
			postData := make(map[string]string)
			newPostInfo.Headers = make(map[string]string)
			log.Info("Starting cleanup")
			if cloudEnv == "AWS"{
				newPostInfo.Url = os.Getenv("CD_HOST") + config.CleanupUrl
				postData["requestSecret"] = scannerMetadata.RequestSecret
				postData["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
				postData["dspmScannerInstanceName"] = scannerMetadata.InstanceName
			}else if cloudEnv == "GCP"{
				newPostInfo.Url = os.Getenv("CD_HOST")+config.GcpCleanupUrl
				postData["requestSecret"] = gcpScannerMetadata.RequestSecret
				postData["computeMachineScanInfoId"] = gcpScannerMetadata.InstanceScanInfoId
				postData["dspmScannerInstanceName"] = gcpScannerMetadata.DspmScannerInstanceName
			}else if cloudEnv == "Azure"{
				newPostInfo.Url = os.Getenv("CD_HOST")+config.AzureCleanupUrl
				postData["requestSecret"] = azureScannerMetadata.RequestSecret
				postData["azureInstanceScanInfoId"] = azureScannerMetadata.InstanceScanInfoId
				postData["dspmScannerVmName"] = azureScannerMetadata.DspmScannerInstanceName
			}
			postDataBytes, err := json.Marshal(postData)
			sentry.CaptureMessage(fmt.Sprintf("Posting to %s", newPostInfo.Url))
			sentry.CaptureMessage(fmt.Sprintf("Sending data: %s", string(postDataBytes)))

			if err != nil {
				sentry.CaptureException(fmt.Errorf("final marshaling failed"))
				utils.StartCleanup()
				log.Fatal(err)
			}
			newPostInfo.RequestBody = postDataBytes
			resp, err = newPostInfo.CreatePostRequest()

			if err != nil {
				sentry.CaptureException(fmt.Errorf("failed to start cleanup task"))
				utils.StartCleanup()
				log.Fatal(err)
			}
			var receivedData []byte
			_, err = resp.Body.Read(receivedData)
			if err != nil {
				sentry.CaptureException(err)
				utils.StartCleanup()
				log.Fatal(err)
			}
			log.Info(string(receivedData))
		}

	},
}
