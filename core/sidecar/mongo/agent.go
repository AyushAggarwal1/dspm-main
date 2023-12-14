package mongosidecar

import (
	"context"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)
const MONGO_AGENT_PORT = 8005

func ConnectToMongodb()*mongo.Client{
	client,err := mongo.Connect(context.TODO(),options.Client().ApplyURI("mongodb://localhost:27017"))
	if err!=nil{
		panic(err)
	}
	return client
}

func Disconnect(client* mongo.Client){
	err := client.Disconnect(context.TODO())
	if err != nil{
		log.Error("Failed to disconnect from mongodb")
	}
}