package database

import (
	"context"
	"encoding/json"
	"fmt"

	// "fmt"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/piiscanner"
	"github.com/clouddefenseai/dbscanner/pkg/utils"

	// "github.com/clouddefenseai/dbscanner/pkg/utils"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func connect() *mongo.Client {
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	return client
}

func disconnect(client *mongo.Client) {
	client.Disconnect(context.Background())
}

func MongoListDatabases() []string {
	client := connect()
	defer disconnect(client)

	filter := bson.D{
		{"name", bson.D{
			{"$not", primitive.Regex{Pattern: "^(admin|config|local|test|pritunl)$", Options: "i"}},
		}},
	}
	databases, err := client.ListDatabaseNames(context.Background(), filter)
	if err != nil {
		log.Error(err.Error())
	} else {
		log.Info(databases)
	}
	return databases
}

func MongoListCollections(dbname string) {
	client := connect()
	defer disconnect(client)
	db := client.Database(dbname)
	collections, err := db.ListCollectionNames(context.Background(), bson.D{})
	if err != nil {
		log.Error(err.Error())
	}
	log.Info(collections)
}

func convertToArray(arr primitive.A) []interface{} {
	result := make([]interface{}, len(arr))

	for i, v := range arr {
		switch val := v.(type) {
		case primitive.M:
			result[i] = convertToMap(val) // Convert primitive.M to map[string]interface{} within the array
		case primitive.A:
			result[i] = convertToArray(val) // Convert nested primitive.A to []interface{} within the array
		default:
			result[i] = val
		}
	}

	return result
}

func convertToMap(m primitive.M) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range m {
		switch v := value.(type) {
		case primitive.M:
			result[key] = convertToMap(v) // Recursively convert nested primitive.M to map[string]interface{}
		case primitive.A:
			result[key] = convertToArray(v) // Convert primitive.A to []interface{}
		default:
			result[key] = value
		}
	}

	return result
}

type CollectionData map[string][]string

func ScanAllCollectionData(dbName string) (CollectionData, error) {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	cloudEnv := os.Getenv("CLOUD_ENV")
	scannerConfigFile := path.Join(configDir, "scanner.toml")
	config, err := scanner.ReadScannerConfig(scannerConfigFile)
	if err != nil {
		return nil, err
	}

	sampleSize := config.Samplesize

	log.Info("Scanning all the collections")
	client := connect()
	defer disconnect(client)
	mongoVersion,err := GetMongoDbVersion(client)
	if err != nil{
		return nil,err
	}
	db := client.Database(dbName)
	collectionNames, err := db.ListCollectionNames(context.TODO(), bson.D{})
	collectionData := make(CollectionData)

	if err != nil {
		return nil, err
	} else {
		for _, collectionName := range collectionNames {

			log.Info("Scanning PII data for the collection " + collectionName)
			coll := db.Collection(collectionName)
			pipeline := []bson.M{
				{
					"$sample": bson.M{"size": sampleSize},
				},
				{
					"$project": bson.M{"_id": 0},
				},
			}

			cursor, err := coll.Aggregate(context.Background(), pipeline)
			if err != nil {
				return nil, err
			}
			defer cursor.Close(context.Background())

			if err != nil {
				return nil, err
			} else {
				var results []bson.M
				if err := cursor.All(context.Background(), &results); err != nil {
					return nil, err
				} else {
					for _, doc := range results {
						resultMap := convertToMap(doc)
						data := utils.GetAllKeysFromJSON(resultMap)
						path := path.Join(configDir, "rules.toml")
						rules := scanner.ReadDetectionRules(path)
						piiStrings := piiscanner.DetectPiiData(data, rules)
						if len(piiStrings) != 0 {
							collectionData[collectionName] = append(collectionData[collectionName], piiStrings...)
						}
					}
				}
			}
			if len(collectionData[collectionName]) == 0 {
				continue
			}

			
			mongoDataHashmap := make(map[string]interface{})
			mongoDataHashmap["databaseType"] = "mongodb"
			mongoDataHashmap["databaseName"] = dbName
			mongoDataHashmap["tableName"] = collectionName
			mongoDataHashmap["piiData"] = collectionData
			mongoDataHashmap["schemaName"] = "NoSchema"
			mongoDataHashmap["databaseServerVersion"] = mongoVersion

			var postInfo utils.PostInfo
			if cloudEnv == "AWS"{
				scannerMetadata,err := utils.ReadScannerMetadata()
				if err != nil{
					return nil,err
				}
				postInfo.Headers = make(map[string]string)
				postInfo.Headers["instanceScanInfoId"] = scannerMetadata.InstanceScanInfoId
				postInfo.Headers["request-secret"] = scannerMetadata.RequestSecret
				postInfo.Url = os.Getenv("CD_HOST")+config.CollectorUrl
			}else if cloudEnv == "GCP"{
				gcpScannerMetadata,err := utils.ReadGcpScannerMetadata()
				if err != nil{
					return nil,err
				}
				postInfo.Headers = make(map[string]string)
				postInfo.Headers["instanceScanInfoId"] = gcpScannerMetadata.InstanceScanInfoId
				postInfo.Headers["request-secret"] = gcpScannerMetadata.RequestSecret
				postInfo.Url = os.Getenv("CD_HOST")+config.GcpCollectorUrl
			}else if cloudEnv == "Azure"{
				azureScannerMetadata,err := utils.ReadAzureScannerMetadata()
				if err != nil{
					return nil,err
				}
				postInfo.Headers = make(map[string]string)
				postInfo.Headers["instanceScanInfoId"] = azureScannerMetadata.InstanceScanInfoId
				postInfo.Headers["request-secret"] = azureScannerMetadata.RequestSecret
				postInfo.Url = os.Getenv("CD_HOST")+config.AzureCollectorUrl
			}
			postInfo.RequestBody, _ = json.Marshal(mongoDataHashmap)

			resp, err := postInfo.CreatePostRequest()
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			var data []byte
			_, err = resp.Body.Read(data)
			if err != nil {
				return nil, err
			} else {
				fmt.Println(string(data))
				fmt.Println(resp.Status)
				log.Info("Created post request")
			}
		}
	}
	return collectionData, nil
}
