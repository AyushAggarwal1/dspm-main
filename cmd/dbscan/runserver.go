package main

import (
	"os"
	"github.com/clouddefenseai/dbscanner/api"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var runServer = &cobra.Command{
	Use:   "runserver",
	Short: "Run dbscan apiserver",
	Run: func(cmd *cobra.Command, args []string) {
		err := setupDbScanner()
		if err != nil {
			log.Error("Error while initializing dbscanner")
			os.Exit(1)
		}
		api.RunDbScannerApiServer("8000")
	},
}
