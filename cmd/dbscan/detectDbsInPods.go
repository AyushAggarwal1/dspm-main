package main

import (
	"github.com/spf13/cobra"
)

var detectDbsInPods = &cobra.Command{
	Use:"detect-dbs-in-pods",
	Short:"Detect databases running within kubernetes pods",
	Run:func(cmd* cobra.Command,args[] string){
	},
	PreRun:func(cmd* cobra.Command,args[]string){

	},
}