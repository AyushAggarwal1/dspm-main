package main

import "github.com/spf13/cobra"

var showPiiData = &cobra.Command{
	Use:"showpiidata",
	Short:"Dump all the PII data present in a database",
	Run:func(cmd* cobra.Command,args[] string){

	},
}