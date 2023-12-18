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
