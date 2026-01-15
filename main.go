package main

import (
	"fmt"
	"os"
	"taskTrackerCLI/utils"
)

func main() {
	err := utils.InitializeJsonFile()
	if err != nil {
		fmt.Println("Error initializing JSON file:", err)
		return
	}
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: taskTrackerCLI <command>")
		return
	}
	utils.HandleCommands(args[1])
}
