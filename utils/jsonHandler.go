package utils

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"taskTrackerCLI/models"
	"time"
)

const FilePath = "./data/tasks.json"

func ReadJsonFile(data interface{}) (error, []models.Task) {
	var tasks []models.Task
	file, err := os.ReadFile(FilePath)
	if err != nil {
		return err, tasks
	}
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		return err, tasks
	}
	return nil, tasks
}

func WriteJsonFile(data models.Task) error {
	err, tasks := ReadJsonFile(data)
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
	err = os.WriteFile(FilePath, fileData, 0644)
	if err != nil {
		return err
	}
	return nil
}

func InitializeJsonFile() error {
	_, err := os.Stat(FilePath)
	if os.IsNotExist(err) {
		return os.WriteFile(FilePath, []byte("[]"), 0644)
	}
	return nil
}

func CheckIdExists(id int) (bool, error) {
	file, err := os.ReadFile(FilePath)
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

func HandleCommands(arg string) {
	switch arg {
	case "add":
		fmt.Println("Add command selected")
		AddTask()
	case "list":
		fmt.Println("List command selected")
		ListTasks()
	case "update":
		fmt.Println("Update command selected")
		err := UpdateTaskStatus()
		if err != nil {
			fmt.Println("Error updating task status:", err)
		}
	case "wipe":
		fmt.Println("Wipe command selected")
		err := WipeTasks()
		if err != nil {
			fmt.Println("Error wiping tasks:", err)
		} else {
			fmt.Println("Tasks wiped successfully")
		}
	default:
		fmt.Println("Unknown command")
	}
}

func GetLastId() (int, error) {
	err, tasks := ReadJsonFile(nil)
	if err != nil {
		return 0, err
	}
	if len(tasks) == 0 {
		return 1, nil
	}
	lastTask := tasks[len(tasks)-1]
	return lastTask.ID + 1, nil
}

func AddTask() models.Task {
	var task models.Task
	fmt.Println("Adding a new task...")
	id, err := GetLastId()
	if err != nil {
		fmt.Println("Error getting last ID:", err)
		return task
	}
	task.ID = id
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter task title: ")
	if scanner.Scan() {
		task.Title = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Enter task description: ")
	if scanner.Scan() {
		task.Description = strings.TrimSpace(scanner.Text())
	}

	fmt.Print("Enter task due date (YYYY-MM-DD): ")
	if scanner.Scan() {
		var dateStr string = scanner.Text()
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			fmt.Println("Invalid date format. Please use YYYY-MM-DD.")
			return task
		}
		task.Timeend = date
	}

	task.Timestart = time.Now()
	err = WriteJsonFile(task)
	if err != nil {
		fmt.Println("Error writing to JSON file:", err)
		return task
	}
	return task
}

func ListTasks() {
	err, tasks := ReadJsonFile(nil)
	if err != nil {
		fmt.Println("Error reading JSON file:", err)
		return
	}
	for _, task := range tasks {
		fmt.Printf("ID: %d, Title: %s, Description: %s, Start: %s, End: %s\n",
			task.ID, task.Title, task.Description, task.Timestart.Format("2006-01-02"), task.Timeend.Format("2006-01-02"))
	}
}

func WipeTasks() error {
	err := os.WriteFile(FilePath, []byte("[]"), 0644)
	if err != nil {
		return err
	}
	return nil
}

func UpdateTaskStatus() error {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter task ID to update status: ")
	var taskID int
	if scanner.Scan() {
		_, err := fmt.Sscanf(scanner.Text(), "%d", &taskID)
		if err != nil {
			fmt.Println("Invalid ID format")
			return err
		}
	}

	err, tasks := ReadJsonFile(nil)
	if err != nil {
		return err
	}

	taskIndex := -1
	for i, task := range tasks {
		if task.ID == taskID {
			taskIndex = i
			break
		}
	}

	if taskIndex == -1 {
		fmt.Println("Task not found")
		return fmt.Errorf("task with ID %d not found", taskID)
	}

	fmt.Println("Select a new status:")
	fmt.Println("0 - Pending")
	fmt.Println("1 - InProgress")
	fmt.Println("2 - Completed")
	fmt.Print("Enter status (0-2): ")

	var statusInput int
	if scanner.Scan() {
		_, err := fmt.Sscanf(scanner.Text(), "%d", &statusInput)
		if err != nil {
			fmt.Println("Invalid status format")
			return err
		}
	}

	if statusInput < 0 || statusInput > 2 {
		fmt.Println("Invalid status. Please select 0, 1, or 2")
		return fmt.Errorf("invalid status value: %d", statusInput)
	}

	tasks[taskIndex].Status = models.State(statusInput)

	fileData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(FilePath, fileData, 0644)
	if err != nil {
		return err
	}

	statusNames := []string{"Pending", "InProgress", "Completed"}
	fmt.Printf("Task status updated to: %s\n", statusNames[statusInput])
	return nil
}
