package database

import (
	"context"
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
	collections,err := db.ListCollectionNames(context.Background(),bson.D{})
	if err!=nil{
		log.Error(err.Error())
	}
	log.Info(collections)
}

func ScanAllCollectionData(dbName string){
	log.Info("Scanning all the collections")
	client := connect()
	defer disconnect(client)
	db := client.Database(dbName)
	collectionNames,err := db.ListCollectionNames(context.TODO(),bson.D{})
	if err !=nil{
		log.Error(err.Error())
	}else{
		for _,collectionName := range collectionNames{
			log.Info("Scanning PII data for the collection "+collectionName)
			coll := db.Collection(collectionName)
			opts := options.Find().SetProjection(bson.D{{"_id",0}})
			data,_ := coll.Find(context.TODO(),bson.M{},opts)
			var results[] bson.M
			data.All(context.TODO(),&results)
			
			// result will be a map
			for _,result := range results{
				log.Info(result)
			}
		}
	}
}