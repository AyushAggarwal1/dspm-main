package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/clouddefenseai/dbscanner/pkg/dbdetection"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	"github.com/getsentry/sentry-go"
	"github.com/go-playground/validator/v10"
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

// scan_metadata must be a valid base64 string
func ValidateScanMetadata(scan_metadata string) error {
	var cleanupMetadata CleanupMetadata
	decodedData, err := base64.StdEncoding.DecodeString(scan_metadata)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(decodedData, &cleanupMetadata); err != nil {
		return err
	}
	validate := validator.New()
	if err = validate.Struct(cleanupMetadata); err != nil {
		return err
	}
	return nil
}

var scanAllCmd = &cobra.Command{
	Use:   "scanall",
	Short: "Auto-detect and scan all the databases",
	PreRun: func(cmd *cobra.Command, args []string) {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
			TracesSampleRate: 1.0,
		})
		if err != nil {
			log.Fatalf("sentry.Init: %s", err)
		}
		scan_metadata, _ := cmd.Flags().GetString("scan_metadata")
		if scan_metadata == "" {
			log.Fatal("scan_metadata cannot be empty")
		}
		if err := ValidateScanMetadata(scan_metadata); err != nil {
			log.Fatal(err)
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		var dbNames []string
		result := make(map[string]interface{})
		dbms, _ := cmd.Flags().GetString("dbms")
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
			TracesSampleRate: 1.0,
		})
		if err != nil {
			log.Fatalf("sentry.Init: %s", err)
		}

		// All validations have been made in PreRun, so we're not doing them again
		scanMetadataBase64, _ := cmd.Flags().GetString("scan_metadata")
		scanMetadataBytes,_ := base64.StdEncoding.DecodeString(scanMetadataBase64)

		configDir := os.Getenv("DBSCANNER_CONFIGDIR")
		config, err := scanner.ReadScannerConfig(path.Join(configDir, "scanner.toml"))
		if err != nil {
			message := fmt.Errorf("in scanner.ReadScannerConfig: %s", err)
			sentry.CaptureException(message)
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
			scannerMetadata, err := utils.ReadScannerMetadata()

			if err != nil {
				sentry.CaptureException(fmt.Errorf("scanall: %s", err))
				log.Fatalf("scanall: %s", err)
			}

			dbs := dbdetection.DetectAllExistingDatabases()
			dbStr := fmt.Sprintf("databases found: %s", strings.Join(dbs, ","))
			sentry.CaptureMessage(dbStr)
			log.Info(dbStr)

			var postInfo utils.PostInfo
			postInfo.Url = config.DbStatusUrl
			postInfo.Headers = make(map[string]string)
			postInfo.Headers["request-secret"] = scannerMetadata.RequestSecret
			postInfo.Headers["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
			data := make(map[string]string)
			if len(dbs) == 0 {
				data["isThereADb"] = "false"
			} else {
				data["isThereADb"] = "true"
			}
			jsonData, err := json.Marshal(data)
			if err != nil {
				log.Fatal(err)
			}
			postInfo.RequestBody = jsonData
			resp, err := postInfo.CreatePostRequest()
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
				}
			}
			jsonData, err = json.Marshal(finalScanData)
			if err != nil {
				sentry.CaptureException(fmt.Errorf("error in marshaling: %s", err))
				log.Fatal(err)
			}
			os.WriteFile("/piidata.json", jsonData, 0644)
			return
		}
		jsonData, err := json.Marshal(result)
		if err != nil {
			sentry.CaptureException(fmt.Errorf("error in marshaling: %s", err))
			log.Fatal(err)
		}

		var postInfo utils.PostInfo
		postInfo.Url = config.CleanupUrl
		postInfo.RequestBody = scanMetadataBytes
		postInfo.Headers = make(map[string]string)
		resp,err := postInfo.CreatePostRequest()
		if err != nil{
			sentry.CaptureException(err)
			log.Error(err)
		}else{
			var data []byte
			defer resp.Body.Close()
			_,err := resp.Body.Read(data)
			if err != nil{
				log.Error(err)
			}else{
				log.Info(string(data))
			}
		}
		os.WriteFile("/tmp/piidata.json", jsonData, 0644)
	},
}
