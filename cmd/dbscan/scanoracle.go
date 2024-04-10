package main

import (
	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var scanOracleCmd = &cobra.Command{
	Use: "scan_oracle",
	Run: func(cmd *cobra.Command, args []string) {
		err := database.ScanOracle()
		if err != nil {
			log.Fatal(err)
		}

	},
	PreRun: func(cmd *cobra.Command, args []string) {
		
	},
}
