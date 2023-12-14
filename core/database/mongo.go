package database

import (
	"context"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func connect()*mongo.Client{
	client,err := mongo.Connect(context.TODO(),options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil{
		panic(err)
	}
	return client
}
func MongoListDatabases(){
	client := connect()
	databases,err := client.ListDatabaseNames(context.Background(),bson.D{{}})
	if err !=nil {
		log.Error(err.Error())
	}else{
		log.Info(databases)
	}
}