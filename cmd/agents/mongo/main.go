package main

import (
	"context"
	"math/rand"
	pb "github.com/clouddefenseai/dbscanner/core/sidecar/protos"
	log "github.com/sirupsen/logrus"
)

type mongoAgentServer struct{}

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func generateRandomString(length int)string{
	randChars := make([]rune,length)
	for i := range randChars{
		randChars[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(randChars)
}

const MONGO_AGENT_PORT = 8005

func (server* mongoAgentServer)CreateMongoInstance(ctx context.Context,none* pb.None)(*pb.MongoInstance,error){
	log.Info("Creating mongo user instance")
	username := generateRandomString(16)
	password := generateRandomString(16)

	mongoInstance := &pb.MongoInstance{
		Username:username,
		Password:password,
	}
	return mongoInstance,nil
}

func main() {

}
