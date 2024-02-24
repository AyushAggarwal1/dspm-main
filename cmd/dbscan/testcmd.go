package main

import (
	"os"

	"github.com/clouddefenseai/dbscanner/core/database"
	k8score "github.com/clouddefenseai/dbscanner/core/k8s"
	"github.com/clouddefenseai/dbscanner/pkg/k8s"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"k8s.io/client-go/tools/clientcmd"
)

var testCmd = &cobra.Command{
	Use:   "testcmd",
	Short: "command for testing connection to pods",
	Run: func(cmd *cobra.Command, args []string) {
		var creds database.DbCreds
		creds.Username = "root"
		creds.Password = "cd-debug-pass"
		creds.Ip = "a74f25c6d6a944d2092f5c3cdc59c6e6-1564852950.ap-south-1.elb.amazonaws.com"
		creds.Port = 3306
		creds.Dbname = ""
		log.Info("Listing databases in the original pod")
		database.MySqlListDatabases(&creds)
		var cmdMetadata k8score.InnerPodCommandMetadata
		client, err := k8s.CreateClient("/home/sh4dy/.kube/config")
		if err != nil {
			log.Fatal(err)
		}
		config, err := clientcmd.BuildConfigFromFlags("", "/home/sh4dy/.kube/config")
		if err != nil {
			log.Fatal(err)
		}
		cmdMetadata.Client = client
		cmdMetadata.Command = []string{"bash", "/tmp/script.sh"}
		cmdMetadata.ContainerName = "mysql-debug-container"
		cmdMetadata.Config = config
		cmdMetadata.PodName = "mysql-debug-pod"
		cmdMetadata.Namespace = "default"

		currentPod := k8score.UserPod{
			Name:          "mysql-debug-pod",
			Namespace:     "default",
			ContainerName: "mysql-debug-container",
		}
		cmd1 := "mysql -u root --password=cd-debug-pass < /tmp/backup.sql\n"
		os.WriteFile("/tmp/script.sh", []byte(cmd1), 0644)
		err = currentPod.CopyToPod("/tmp/script.sh", "/tmp/script.sh")
		if err != nil {
			log.Error(err)
		}
		err = cmdMetadata.RunCommandWithinPod()
		if err != nil {
			log.Error(err)
		}

	},
}

// mysql -u <username> -p<password> -e "source <path to sql file>;"
