/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"log"
	"os"
	"selex-cli/cmd"
)

var outPutWriter = os.Stdout

func main() {
	log.SetOutput(outPutWriter)
	log.SetFlags(0)
	cmd.Execute()
}
