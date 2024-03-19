package main

import (
	"os"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	log "github.com/sirupsen/logrus"
)

var ConfigDir string
var HostAddress string
var CloudEnv string

func checkEnvVars() {
	ConfigDir = os.Getenv("DBSCANNER_CONFIGDIR")
	HostAddress = os.Getenv("CD_HOST")
	CloudEnv = os.Getenv("CLOUD_ENV")

	if ConfigDir == ""{
		log.Error("Error! Environment variable DBSCANNER_CONFIGDIR not found")
		utils.StartCleanup()
		os.Exit(1)
	}
	if HostAddress == ""{
		log.Error("Error! Environment variable CD_HOST not found")
		utils.StartCleanup()
		os.Exit(1)
	}
	if CloudEnv == ""{
		log.Error("Error! Environment variable CLOUD_ENV not found")
		utils.StartCleanup()
		os.Exit(1)
	}
}

func init() {
	if !utils.DetectRoot(){
		utils.StartCleanup()
		log.Fatal("dbscanner must be run as root")
	}
	checkEnvVars()
	Formatter := new(log.TextFormatter)
	Formatter.TimestampFormat = "02-01-2006 15:04:05"
	Formatter.FullTimestamp = true

	log.SetFormatter(Formatter)
	log.SetLevel(log.InfoLevel)
}

func main() {
	Execute()
}
