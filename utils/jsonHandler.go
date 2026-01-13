package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"taskTrackerCLI/models"
)

func ReadJsonFile(filePath string, data interface{}) (error, []models.Task) {
	var tasks []models.Task
	file, err := os.ReadFile(filePath)
	if err != nil {
		return err, tasks
	}
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		return err, tasks
	}
	return nil, tasks
}

func WriteJsonFile(filePath string, data models.Task) error {
	err, tasks := ReadJsonFile(filePath, data)
	if err != nil {
		return err
	}

	for _, t := range tasks {
		if t.ID == data.ID {
			return fmt.Errorf("task with ID %d already exists", data.ID)
		}
	}

	tasks = append(tasks, data)
	fileData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filePath, fileData, 0644)
	if err != nil {
		return err
	}
	return nil
}

func InitializeJsonFile(filePath string) error {
	_, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return WriteJsonFile(filePath, models.Task{})
	}
	return err
}

func CheckIdExists(filePath string, id int) (bool, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return false, err
	}
	var tasks []models.Task
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		return false, err
	}
	for _, task := range tasks {
		if task.ID == id {
			return true, nil
		}
	}
	return false, nil
}
