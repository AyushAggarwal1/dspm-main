package main

import (
	k8score "github.com/clouddefenseai/dbscanner/core/k8s"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var scanK8sCmd = &cobra.Command{
	Use:"scan-k8s",
	Short:"Detect PII data in kubernetes pods",
	Run:func(cmd* cobra.Command,args[] string){
		configpath,_ := cmd.Flags().GetString("configpath")
		err := k8score.StartKubernetesScan(configpath)
		if err != nil{
			log.Fatal(err)
		}
	},
	PreRun:func(cmd* cobra.Command,args[]string){
		configPath,_ := cmd.Flags().GetString("configpath")
		if configPath == ""{
			log.Fatal("A valid configpath is required")
		}
	},
}