package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	"github.com/spf13/cobra"
	log "github.com/sirupsen/logrus"
)

var scanRedisCmd = &cobra.Command{
	Use:"scan_redis",
	Short:"Start redis scan",
	Run:func(cmd* cobra.Command,args[]string){
		err := database.ScanRedis()
		if err != nil{
			log.Error(err)
		}
	},
}