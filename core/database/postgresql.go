package database

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	"github.com/clouddefenseai/dbscanner/pkg/utils"

	// "github.com/clouddefenseai/dbscanner/pkg/utils"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PiiData struct {
	TableName   string
	SchemaName  string
	Description string
	ColumnName  string
	Value       string
}

func ConnectToPostgres(dbName string) *gorm.DB {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerPath := path.Join(configDir, "scanner.toml")
	config, err := scanner.ReadScannerConfig(scannerPath)
	if err != nil {
		log.Fatal(err)
	}
	userName := config.PostgreSqlUser
	password := config.PostgreSqlPass
	port := config.PostgreSqlPort
	var dsn string

	if dbName == "" {
		dsn = fmt.Sprintf("host=localhost user=%s password=%s port=%d sslmode=disable", userName, password, port)
	} else {
		dsn = fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=%d sslmode=disable", userName, password, dbName, port)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err.Error())
	}

	return db
}

func DisconnectPostgres(db *gorm.DB) {
	d, err := db.DB()
	if err != nil {
		log.Fatal(err.Error())
	}
	d.Close()
}

func PostgresListSchemas(dbName string) []string {
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	var schemaNames []string
	db.Raw("SELECT schema_name from information_schema.schemata WHERE schema_name NOT IN ('information_schema', 'pg_catalog','pg_toast')").Scan(&schemaNames)
	log.Info(schemaNames)
	return schemaNames
}

func PostgresListTables(schemaName, dbName string) {
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	var tableNames []string
	query := fmt.Sprintf("SELECT table_name FROM information_schema.tables WHERE table_schema='%s'", schemaName)
	db.Raw(query).Scan(&tableNames)
	log.Info(tableNames)
}

func ConnectToPostgresUsingCreds(creds *DbCreds) *gorm.DB {
	var dsn string

	if creds.Dbname == "" {
		dsn = fmt.Sprintf("host=localhost user=%s password=%s port=%d sslmode=disable", creds.Username, creds.Password, creds.Port)
	} else {
		dsn = fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=%d sslmode=disable", creds.Username, creds.Password, creds.Dbname, creds.Port)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err.Error())
	}
	defer DisconnectPostgres(db)
	return db
}

func PostgresListDatabases(creds *DbCreds) []string {
	var db *gorm.DB
	if creds == nil {
		db = ConnectToPostgres("")
	} else {
		db = ConnectToPostgresUsingCreds(creds)
	}
	defer DisconnectPostgres(db)
	var dbNames []string
	db.Raw("SELECT datname FROM pg_database WHERE datistemplate = false AND datname != 'postgres';;").Scan(&dbNames)
	log.Info("Available databases: ", dbNames)
	return dbNames
}

func ScanAllPostgreSqlTableData(dbName, schemaName string) ([]TableData, error) {
	var query string
	cloudEnv := os.Getenv("CLOUD_ENV")
	db := ConnectToPostgres(dbName)
	defer DisconnectPostgres(db)
	dbVersion, err := GetPostgresVersion(db)
	if err != nil {
		return nil, err
	}
	var tableNames []string
	query = fmt.Sprintf("SELECT table_name FROM information_schema.tables WHERE table_schema='%s'", schemaName)
	db.Raw(query).Scan(&tableNames)
	var allTableData []TableData
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	rulesPath := path.Join(configDir, "rules.toml")
	scannerPath := path.Join(configDir, "scanner.toml")
	rules := scanner.ReadDetectionRules(rulesPath)
	scannerConfig, err := scanner.ReadScannerConfig(scannerPath)
	if err != nil {
		return nil, err
	}
	rowCounter := scannerConfig.RowCounter
	samplingCounter := scannerConfig.SamplingCounter

	for _, tableName := range tableNames {
		currentTableData := make(TableData)
		log.Warn("Scanning data for the table ", tableName)
		var tableData []map[string]interface{}
		query := fmt.Sprintf("SELECT * FROM %s.%s ORDER BY RANDOM() LIMIT %d", schemaName, tableName, rowCounter)

		dataMap := make(map[string]PiiData)

		for i := 0; i < samplingCounter; i++ {
			result := db.Raw(query).Scan(&tableData)
			if result.Error != nil {
				return nil, result.Error
			} else {
				for _, rowItems := range tableData {
					for key, value := range rowItems {
						valueStr := fmt.Sprintf("%v", value)
						matchingRule := piiscanner.DetectPiiString(valueStr, rules)
						if matchingRule != nil {
							keyValueStr := fmt.Sprintf("%s_%s", key, valueStr)
							md5Sum := md5.Sum([]byte(keyValueStr))
							md5Hash := hex.EncodeToString(md5Sum[:])
							dataMap[md5Hash] = PiiData{
								Description: matchingRule.Description,
								TableName:   tableName,
								SchemaName:  schemaName,
								ColumnName:  key,
								Value:       utils.MaskString(valueStr),
							}
						}
					}
				}
			}
		}

		columnData := make(ColumnData)
		for _, piiData := range dataMap {
			log.Info("----------------------------------------------------------")
			message := fmt.Sprintf("In the column %s of %s.%s", piiData.ColumnName, piiData.SchemaName, piiData.TableName)
			log.Info(message)
			log.Info(piiData.Description, " : ", piiData.Value)
			log.Info("----------------------------------------------------------")
			if len(piiData.Value) != 0 {
				columnData[piiData.ColumnName] = append(columnData[piiData.ColumnName], piiData.Value)
			}
		}
		if len(columnData) == 0 {
			log.Info("Didn't find anything in column data")
			continue
		}
		if len(columnData) != 0 {
			currentTableData[tableName] = append(currentTableData[tableName], columnData)
		}
		if len(currentTableData) != 0 {
			allTableData = append(allTableData, currentTableData)
		}
		postgreSqlDataHashmap := make(map[string]interface{})
		postgreSqlDataHashmap["databaseType"] = "postgresql"
		postgreSqlDataHashmap["databaseName"] = dbName
		postgreSqlDataHashmap["tableName"] = tableName
		postgreSqlDataHashmap["schemaName"] = schemaName
		postgreSqlDataHashmap["piiData"] = columnData
		postgreSqlDataHashmap["databaseServerVersion"] = dbVersion

		x, err := json.Marshal(postgreSqlDataHashmap)
		if err != nil {
			log.Error(err)
			return nil, fmt.Errorf("JSON marshal failed: %s", err)
		}

		var postInfo utils.PostInfo

		if cloudEnv == "AWS"{
			scannerMetadata,err := utils.ReadScannerMetadata()
			if err != nil{
				return nil,err
			}
			postInfo.Headers = make(map[string]string)
			postInfo.Headers["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
			postInfo.Headers["request-secret"] = scannerMetadata.RequestSecret
			postInfo.Url = os.Getenv("CD_HOST") + scannerConfig.CollectorUrl
		}else if cloudEnv == "GCP"{
			gcpScannerMetadata,err := utils.ReadGcpScannerMetadata()
			if err != nil{
				return nil,err
			}
			postInfo.Headers = make(map[string]string)
			postInfo.Headers["instanceScanInfoId"] = gcpScannerMetadata.InstanceScanInfoId
			postInfo.Headers["request-secret"] = gcpScannerMetadata.RequestSecret
			postInfo.Url = os.Getenv("CD_HOST")+scannerConfig.GcpCollectorUrl
		}else if cloudEnv == "Azure"{
			azureScannerMetadata,err := utils.ReadAzureScannerMetadata()
			if err != nil{
				return nil,err
			}
			postInfo.Headers = make(map[string]string)
			postInfo.Headers["request-secret"] = azureScannerMetadata.RequestSecret
			postInfo.Headers["instanceScanInfoId"] = azureScannerMetadata.InstanceScanInfoId
			postInfo.Url = os.Getenv("CD_HOST")+scannerConfig.AzureCollectorUrl
		}
		log.Info("Headers are ",postInfo.Headers)
		log.Info("Posting to ",postInfo.Url)
		postInfo.RequestBody = x
		log.Info("Posting data ", string(x))
		resp, err := postInfo.CreatePostRequest()
		if err != nil {
			log.Error(err)
			return nil, fmt.Errorf("failed to send post request: %s", err)
		}
		defer resp.Body.Close()
		var data []byte
		// _,err = resp.Body.Read(data)
		if err != nil {
			log.Error(err)
		} else {
			fmt.Println(string(data))
			fmt.Println(resp.Status)
			log.Info("Created postgres post request")
		}
	}
	return allTableData, nil
}
