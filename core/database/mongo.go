package database

import (
	"context"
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

func MongoListDatabases()[]string {
	client := connect()
	defer disconnect(client)
	databases, err := client.ListDatabaseNames(context.Background(), bson.D{{}})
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

func ScanAllCollectionData(dbName string) {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerConfigFile := path.Join(configDir, "scanner.toml")
	sampleSize := scanner.ReadScannerConfig(scannerConfigFile).Samplesize
	log.Info("Scanning all the collections")
	client := connect()
	defer disconnect(client)
	db := client.Database(dbName)
	collectionNames, err := db.ListCollectionNames(context.TODO(), bson.D{})

	if err != nil {
		log.Error(err.Error())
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
			if err != nil{
				log.Error(err.Error())
			}
			defer cursor.Close(context.Background())

			if err != nil {
				log.Error(err.Error())
			} else {
				var results []bson.M
				if err := cursor.All(context.Background(), &results); err != nil {
					log.Error(err.Error())
				} else {
					for _, doc := range results {
						resultMap := convertToMap(doc)
						data := utils.GetAllKeysFromJSON(resultMap)
						path := path.Join(configDir,"rules.toml")
						rules := scanner.ReadDetectionRules(path)
						piiscanner.DetectPiiData(data,rules)
					}
				}
			}
		}
	}
}
