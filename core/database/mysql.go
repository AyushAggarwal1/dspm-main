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
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type DbCreds struct {
	Username string
	Password string
	Dbname   string
	Ip       string
	Port     int32
}

func ConnectToMysqlUsingCreds(creds *DbCreds) *gorm.DB {
	log.Info("Connecting to mysql pod")
	var dsn string
	if creds.Dbname == "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local", creds.Username, creds.Password, creds.Ip, creds.Port)

	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", creds.Username, creds.Password, creds.Ip, creds.Port, creds.Dbname)
	}
	log.Info("Generated dsn: ", dsn)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func ConnectToMySQL(dbName string) *gorm.DB {
	// configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	// scannerPath := path.Join(configDir, "scanner.toml")
	// config := scanner.ReadScannerConfig(scannerPath)
	var dsn string

	// username := config.MySQLUser
	// password := config.MySQLPass
	// port := config.MySQLPort

	// if dbName == "" {
	// 	dsn = fmt.Sprintf("%s:%s@tcp(127.0.0.1:%d)/?charset=utf8mb4&parseTime=True&loc=Local", username, password, port)
	// } else {
	// 	dsn = fmt.Sprintf("%s:%s@tcp(127.0.0.1:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", username, password, port, dbName)
	// }

	if dbName == "" {
		dsn = "unix(/var/run/mysqld/mysqld.sock)/?charset=utf8mb4&parseTime=True&loc=Local"
	} else {
		dsn = fmt.Sprintf("unix(/var/run/mysqld/mysqld.sock)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbName)
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func DisconnectMySQL(gormdb *gorm.DB) {
	db, err := gormdb.DB()
	if err != nil {
		log.Fatal(err)
	}
	db.Close()
}

func MySQLListTables(dbName string) {
	db := ConnectToMySQL(dbName)
	defer DisconnectMySQL(db)
	query := "SHOW TABLES"
	var tableNames []string

	result := db.Raw(query).Scan(&tableNames)
	if result.Error != nil {
		log.Error(result.Error)
	} else {
		log.Info(tableNames)
	}
}

func LoadBackup(creds *DbCreds, backupPath string) error {
	// var db* gorm.DB
	// if creds == nil{
	// 	db = ConnectToMySQL("")
	// }else{
	// 	db = ConnectToMysqlUsingCreds(creds)
	// }
	// log.Info("Connected to MySQL")
	// defer DisconnectMySQL(db)
	// backupSql,err := os.ReadFile(backupPath)
	// if err != nil{
	// 	return err
	// }

	// return res.Error
	return nil
}

func MySqlListDatabases(creds *DbCreds) []string {
	var db *gorm.DB
	if creds == nil {
		db = ConnectToMySQL("")
	} else {
		db = ConnectToMysqlUsingCreds(creds)
	}
	log.Info("Connected to MySQL")
	defer DisconnectMySQL(db)
	query := "SHOW DATABASES WHERE `Database` NOT IN ('information_schema', 'performance_schema','sys','mysql');"
	var databases []string
	result := db.Raw(query).Scan(&databases)

	if result.Error != nil {
		log.Error(result.Error)
	} else {
		log.Info(databases)
	}
	return databases
}

func ScanAllMySQLTableData(dbName string, creds *DbCreds) (interface{}, error) {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	config,err := scanner.ReadScannerConfig(path.Join(configDir, "scanner.toml"))
	cloudEnv := os.Getenv("CLOUD_ENV")
	if err != nil{
		return nil,err
	}
	rdbmsRowCounter := config.RowCounter
	samplingCounter := config.SamplingCounter
	rules := scanner.ReadDetectionRules(path.Join(configDir, "rules.toml"))

	var allTableData []TableData
	var db *gorm.DB

	if creds == nil {
		db = ConnectToMySQL(dbName)
		defer DisconnectMySQL(db)
	} else {
		db = ConnectToMysqlUsingCreds(creds)
		defer DisconnectMySQL(db)
	}

	mysqlVersion,err := GetMysqlVersion(db)
	log.Info("Found mysql version as ",mysqlVersion)
	if err != nil{
		return nil,err
	}
	var tableNames []string
	query := "SHOW TABLES;"

	result := db.Raw(query).Scan(&tableNames)
	if result.Error != nil {
		return nil, result.Error
	} else {
		for _, tableName := range tableNames {
			currentTableData := make(TableData)
			log.Warn("Scanning data for ", dbName, ".", tableName)

			var tableData []map[string]interface{}
			query := fmt.Sprintf("SELECT * FROM `%s`.`%s` ORDER BY RAND() LIMIT %d", dbName, tableName, rdbmsRowCounter)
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
									SchemaName:  dbName,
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

			mysqlDataHashmap := make(map[string]interface{})

			mysqlDataHashmap["databaseType"] = "mysql"
			mysqlDataHashmap["databaseName"] = dbName
			mysqlDataHashmap["tableName"] = tableName
			mysqlDataHashmap["schemaName"] = "NoSchema"
			mysqlDataHashmap["piiData"] = columnData
			mysqlDataHashmap["databaseServerVersion"] = mysqlVersion

			currentTableData[tableName] = append(currentTableData[tableName], columnData)
			allTableData = append(allTableData, currentTableData)

			var postInfo utils.PostInfo
			
			if cloudEnv == "AWS"{
				scannerMetadata,err := utils.ReadScannerMetadata()
				if err != nil{
					return nil,err
				}
				postInfo.Headers = make(map[string]string)
				postInfo.Headers["request-secret"] = scannerMetadata.RequestSecret
				postInfo.Headers["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
				postInfo.Url = os.Getenv("CD_HOST")+config.CollectorUrl
			}else if cloudEnv == "GCP"{
				gcpScannerMetadata,err := utils.ReadGcpScannerMetadata()
				if err != nil{
					return nil,err
				}
				postInfo.Headers = make(map[string]string)
				postInfo.Headers["request-secret"] = gcpScannerMetadata.RequestSecret
				postInfo.Headers["instanceScanInfoId"] = gcpScannerMetadata.InstanceScanInfoId
				postInfo.Url = os.Getenv("CD_HOST")+config.GcpCollectorUrl
			}else if cloudEnv == "Azure"{
				azureScannerMetadata,err := utils.ReadAzureScannerMetadata()
				if err != nil{
					return nil,err
				}
				postInfo.Headers = make(map[string]string)
				postInfo.Headers["request-secret"] = azureScannerMetadata.RequestSecret
				postInfo.Headers["instanceScanInfoId"] = azureScannerMetadata.InstanceScanInfoId
				postInfo.Url = os.Getenv("CD_HOST")+config.AzureCollectorUrl
			}
			postInfo.RequestBody, _ = json.Marshal(mysqlDataHashmap)
			
			resp, err := postInfo.CreatePostRequest()
			
			if err != nil {
				return nil,err
			} else {
				defer resp.Body.Close()
				log.Info(resp.StatusCode)
			}
		}
	}
	return allTableData, nil
}

func DetectMySqlInVolume(volPath string) {

}
