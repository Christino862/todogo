//Print message that ask user action using letter
//Scan user action command
// Perform command
// Should result

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Task struct {
	ID   int    `json:"id" ` //make Id incremental
	Name string `json:"name"`
	Desc string `json:"desc"`
	Done bool   `json:"done"`
}

func scanInput() string {
	inputScanner := bufio.NewScanner(os.Stdin)
	inputScanner.Scan()
	input := inputScanner.Text()
	return input
}

// function to list all task
func listTasks() {
	fileData, err := os.ReadFile("tasks.json")
	if err != nil {
		log.Fatal(err)
	}
	if len(fileData) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	var tasks []Task
	json.Unmarshal(fileData, &tasks)
	for _, task := range tasks {
		fmt.Printf("ID: %d, Name: %s, Desc: %s, Done: %t\n", task.ID, task.Name, task.Desc, task.Done)
	}
}

// function to confirm a task
func confirmTask() {
	fmt.Print("Enter task ID to confirm: ")
	taskIDStr := scanInput()
	taskID, err := strconv.Atoi(taskIDStr)
	if err != nil {
		fmt.Println("Invalid task ID.")
		return
	}
	fileData, err := os.ReadFile("tasks.json")
	if err != nil {
		log.Fatal(err)
	}
	if len(fileData) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	var tasks []Task
	json.Unmarshal(fileData, &tasks)
	for i := range tasks {
		if tasks[i].ID == taskID {
			tasks[i].Done = true
			break
		}
	}
	jsonData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	err = os.WriteFile("tasks.json", jsonData, 0644)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Task confirmed.")
}

// function to add a task
func addTask() {

	fmt.Print("Enter task: ")
	taskName := scanInput()
	fmt.Print("Enter description: ")
	taskDesc := scanInput()
	fmt.Print("Confirm adding(y/n)")
	var validaton string
	fmt.Scan(&validaton)
	switch validaton {
	case "y":
		var task []Task
		fileData, err := os.ReadFile("tasks.json")
		if err != nil {
			log.Fatal(err)
		}
		if len(fileData) > 0 {
			json.Unmarshal(fileData, &task)
		}
		newID := 1
		if len(task) > 0 {
			newID = task[len(task)-1].ID + 1
		}
		newTask := Task{ID: newID, Name: taskName, Desc: taskDesc, Done: false}
		task = append(task, newTask)
		jsonData, err := json.MarshalIndent(task, "", "  ")
		if err != nil {
			log.Fatal(err)
		}
		err = os.WriteFile("tasks.json", jsonData, 0644)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Task added successfully!")
	case "n":
		fmt.Println("Action aborted by user.")
	default:
		fmt.Println("Invalid input. Action aborted.")
	}

}

// function to edit a task
func editTask() {
	fmt.Print("Enter task ID to edit: ")
	taskIDStr := scanInput()
	taskID, err := strconv.Atoi(taskIDStr)
	if err != nil {
		fmt.Println("Invalid task ID.")
		return
	}
	fileData, err := os.ReadFile("tasks.json")
	if err != nil {
		log.Fatal(err)
	}
	if len(fileData) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	var tasks []Task
	json.Unmarshal(fileData, &tasks)
	for i := range tasks {
		if tasks[i].ID == taskID {
			fmt.Print("Enter new title: ")
			newName := scanInput()
			fmt.Print("Enter new description: ")
			newDesc := scanInput()
			fmt.Print("Confirm edit (y/n): ")
			confirm := scanInput()
			if confirm == "y" {
				tasks[i].Name = newName
				tasks[i].Desc = newDesc
				jsonData, err := json.MarshalIndent(tasks, "", "  ")
				if err != nil {
					log.Fatal(err)
				}
				err = os.WriteFile("tasks.json", jsonData, 0644)
				if err != nil {
					log.Fatal(err)
				}
				fmt.Println("Task edited successfully!")
				return
			}
			return
		}
	}
	fmt.Println("Task not found.")
}

// function to delete a task
func deleteTask() {
	fmt.Print("Enter task ID to delete: ")
	taskIDStr := scanInput()
	taskID, err := strconv.Atoi(taskIDStr)
	if err != nil {
		fmt.Println("Invalid task ID.")
		return
	}
	fileData, err := os.ReadFile("tasks.json")
	if err != nil {
		log.Fatal(err)
	}
	if len(fileData) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	var tasks []Task
	json.Unmarshal(fileData, &tasks)
	for i := range tasks {
		if tasks[i].ID == taskID {
			tasks = append(tasks[:i], tasks[i+1:]...)
			break
		}
	}
	jsonData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	err = os.WriteFile("tasks.json", jsonData, 0644)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Task deleted.")
}

func main() {
	var action string
	content, err := os.ReadFile("intro.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(content))
	fmt.Print("Enter command: ")
	fmt.Scan(&action)

	switch action {
	case "A":
		addTask()
	case "L":
		listTasks()
	case "C":
		confirmTask()
	case "D":
		deleteTask()
	case "E":
		editTask()
	case "Q":
		fmt.Println("Exiting...")
		return
	}
}
