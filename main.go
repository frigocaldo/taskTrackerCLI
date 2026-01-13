package main

import (
	"fmt"
	"taskTrackerCLI/models"
	"taskTrackerCLI/utils"
	"time"
)

func main() {
	filePath := "./tasks.json"
	err := utils.InitializeJsonFile(filePath)
	if err != nil {
		fmt.Println("Error initializing JSON file:", err)
		return
	}
	task1 := models.Task{
		ID:          1,
		Title:       "Complete project report",
		Description: "Finalize and submit the project report by end of the week.",
		Status:      models.InProgress,
		Timestart:   time.Now(),
		Timeend:     time.Now().Add(72 * time.Hour),
	}
	err = utils.WriteJsonFile(filePath, task1)
	if err != nil {
		fmt.Println("Error adding task to JSON file:", err)
		return
	}

}
