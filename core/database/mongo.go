package database

import (
	"context"
	"os"
	"path"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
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

func MongoListDatabases() {
	client := connect()
	defer disconnect(client)
	databases, err := client.ListDatabaseNames(context.Background(), bson.D{{}})
	if err != nil {
		log.Error(err.Error())
	} else {
		log.Info(databases)
	}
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

func ScanAllCollectionData(dbName string) {
	configDir := os.Getenv("DBSCANNER_CONFIGDIR")
	scannerConfigFile := path.Join(configDir,"scanner.toml")
	sampleSize := scanner.ReadScannerConfig(scannerConfigFile).Samplesize
	log.Info(sampleSize)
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
			// opts := options.Find().SetProjection(bson.D{{"_id", 0}})
			pipeline := []bson.M{
				{
					"$sample": bson.M{"size": 1},
				},
			}
			
			cursor,err := coll.Aggregate(context.Background(),pipeline)
			defer cursor.Close(context.Background())
			
			if err != nil{
				log.Error(err.Error())
			}else{
				var results[] bson.M
				if err := cursor.All(context.Background(),&results); err != nil{
					log.Error(err.Error())
				}else{
					for _,doc := range results{
						log.Info(doc)
					}
				}
			}
			// data, _ := coll.Find(context.TODO(), bson.M{}, opts)
			// var results []bson.M
			// data.All(context.TODO(), &results)

			// // result will be a map
			// for _, result := range results {
			// 	log.Info(result)
			// }
		}
	}
}
