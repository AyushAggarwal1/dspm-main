package dbdetection

import (
	log "github.com/sirupsen/logrus"
	"github.com/clouddefenseai/dbscanner/pkg/k8s"
)


func DetectDatabasesInPods(kubeconfigPath string)([]string,error){
	var databases []string
	log.Info("Scanning pods..")
	client,err := k8s.CreateClient(kubeconfigPath)
	if err != nil{
		return nil,err
	}
	namespaces,err := k8s.GetNamespaces(client)
	if err != nil{
		return nil,err
	}
	for _,namespace := range namespaces{
		pods,err := k8s.GetPods(client,namespace)
		if err != nil{
			log.Error(err)
		}
		log.Info(pods.ListMeta)
	}
	return databases,nil
}