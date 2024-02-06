package main

import (
	k8score "github.com/clouddefenseai/dbscanner/core/k8s"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var getK8sDbsCmd = &cobra.Command{
	Use:"get-k8s-databases",
	Short:"Detect the databases present in a kubernetes cluster",
	Run:func(cmd* cobra.Command,args[]string){
		kubeconfigPath,_ := cmd.Flags().GetString("configpath")
		dbs,err := k8score.GetDatabases(kubeconfigPath)
		for key,value := range dbs{
			if value{
				log.Info("Found ",key)
			}
		}
		if err != nil{
			log.Error(err)
		}
	},
	PreRun:func(cmd* cobra.Command,args[] string){
		kubeconfigPath, _ := cmd.Flags().GetString("configpath")
		if kubeconfigPath == ""{
			log.Fatal("A valid path to the kubeconfig file is required")
		}
	},
}