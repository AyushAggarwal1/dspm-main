/*
Copyright © 2023 CloudDefense.AI <communication@clouddefense.ai>
*/
package main

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "dbscanner",
	Short: "A powerful tool for detecting secrets in your databases",
	Long:  LONG_DESCRIPTION_DBSCANNER,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(runServer)
	rootCmd.AddCommand(listDbsCmd)
	rootCmd.AddCommand(listTablesCmd)
	rootCmd.AddCommand(showPiiData)
	rootCmd.AddCommand(detectDbs)
	rootCmd.AddCommand(listSchemasCmd)
	rootCmd.AddCommand(scanAllCmd)
	rootCmd.AddCommand(volumeScanCmd)
	rootCmd.AddCommand(setupCmd)
	rootCmd.AddCommand(getK8sDbsCmd)
	rootCmd.AddCommand(scanK8sCmd)
	rootCmd.AddCommand(testCmd)
	rootCmd.AddCommand(setupGcpCmd)
	rootCmd.AddCommand(setupAzureCmd)
	rootCmd.AddCommand(scanOracleCmd)
	rootCmd.AddCommand(scanRedisCmd)

	listDbsCmd.Flags().StringP("dbms", "d", "", "Specify a database management system (mongodb/mysql/postgresql)")
	
	listTablesCmd.Flags().StringP("dbms", "d", "", "Specify a database management system (mongodb/mysql/postgresql)")
	listTablesCmd.Flags().StringP("dbname","","","Name of the database")
	listTablesCmd.Flags().StringP("schemaname","","","Name of the schema")

	listSchemasCmd.Flags().StringP("dbms","","","Specify a database management system (mongodb/mysql/postgresql)")
	listSchemasCmd.Flags().StringP("dbname","","","Name of the database")

	setupCmd.Flags().StringP("request_secret","","","Request secret for sending post requests to the backend")
	setupCmd.Flags().StringP("instance_scan_info_id","","","Instance scan info id for the current scan")
	setupCmd.Flags().StringP("instance_name","","","Name of the dspm scanner instance")

	setupGcpCmd.Flags().StringP("instanceScanInfoId","","","GCP Compute Machine scan info id")
	setupGcpCmd.Flags().StringP("requestSecret","","","Request secret for sending requests to the backend")
	setupGcpCmd.Flags().StringP("dspmScannerInstanceName","","","Name of the Compute Engine instance")

	setupAzureCmd.Flags().StringP("instanceScanInfoId","","","Azure Virtual Machine scan info id")
	setupAzureCmd.Flags().StringP("requestSecret","","","Request secret for sending requests to the backend")
	setupAzureCmd.Flags().StringP("dspmScannerInstanceName","","","Name of the Virtual Machine")


	showPiiData.Flags().StringP("dbms","d","","Specify a database management system (mongodb/mysql/postgresql)")
	showPiiData.Flags().StringP("dbname","","","Name of the database")
	showPiiData.Flags().StringP("tablename","","","Name of the table/collection")
	showPiiData.Flags().StringP("schemaname","","","Name of the schema")

	scanAllCmd.Flags().StringP("dbms","","","Specify a specific dbms to scan (mysql/mongodb/postgresql)")
	
	scanK8sCmd.Flags().StringP("configpath","","","Path to the kubeconfig file")

	getK8sDbsCmd.Flags().StringP("configpath","","","Path to the kubeconfig file")

	volumeScanCmd.Flags().StringP("path","","","Path to the volume")
}
