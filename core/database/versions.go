package database

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"
)

func GetMongoDbVersion(client* mongo.Client)(string,error){
	var result struct {
        Version string `bson:"version"`
    }
	err := client.Database("admin").RunCommand(context.Background(),bson.D{{
		Key:"serverStatus",
		Value:1,
	}}).Decode(&result)
	if err != nil{
		return "",err
	}
	return result.Version,nil
}

func GetMysqlVersion(db* gorm.DB)(string,error){
	var result struct{
		Version string
	}
	tx := db.Raw("SELECT VERSION();").Scan(&result)
	if tx.Error != nil{
		return "",tx.Error
	}
	return result.Version,nil
}

func GetPostgresVersion(db* gorm.DB)(string,error){
	var result struct{
		Version string
	}
	tx := db.Raw("SELECT VERSION();").Scan(&result)
	if tx.Error != nil{
		return "",tx.Error
	}
	return result.Version,nil
}