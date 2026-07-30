package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func showMenu() {
	fmt.Println("==================================================================")
	fmt.Println("Rovin's second Go project. The Mighty TODO APP!")
	fmt.Println("==================================================================")
	fmt.Println("\n1. Add Task")
	fmt.Println("2. View Tasks")
	fmt.Println("3. Complete Tasks")
	fmt.Println("4. Delete Task")
	fmt.Println("5. Exit")
	fmt.Print("Choose (1-5):")
}

func addTask(reader *bufio.Reader, tasks []Task, nextID int) ([]Task, int) {
	fmt.Print("Enter Task: ")
	inputTask := readLine(reader)
	task := Task{
		ID:        nextID,
		Title:     inputTask,
		Completed: false,
	}
	tasks = append(tasks, task)
	nextID++
	fmt.Println("Task", inputTask, "added.")
	return tasks, nextID
}

func isTaskEmpty(tasks []Task) bool {
	//return true or false depending on the length of task
	return len(tasks) == 0
}

func viewTasks(tasks []Task) {
	if isTaskEmpty(tasks) {
		fmt.Println("No task added yet.")
		return
	}
	for _, task := range tasks {
		status := "[ ]"
		if task.Completed {
			status = "[✓]"
		}
		fmt.Printf("%d. %s %s\n", task.ID, status, task.Title)

	}
}

func findTaskByID(tasks []Task, taskNumber int) int {
	for i, task := range tasks {
		if taskNumber == task.ID {
			return i
		}
	}
	return -1
}

func selectTaskByID(reader *bufio.Reader, tasks []Task, action string) int {
	for {
		if isTaskEmpty(tasks) {
			fmt.Printf("No task to %s.\n", action)
			return -1
		}

		viewTasks(tasks)

		fmt.Printf("Which task do you want to %s (ID assigned): ", action)
		taskNumber := readInt(reader)

		index := findTaskByID(tasks, taskNumber)

		if index == -1 {
			fmt.Println("Task ID not found. Enter new task ID.")
			continue
		}
		return index
	}
}

func completeTask(reader *bufio.Reader, tasks []Task) []Task {
	for {
		index := selectTaskByID(reader, tasks, "complete")

		if index == -1 {
			return tasks
		}

		if !confirm(reader) {
			fmt.Println("Pick another task to complete then.")
			continue
		}
		tasks[index].Completed = true
		fmt.Println("Completed:", tasks[index].Title)
		return tasks

	}

}

func deleteTask(reader *bufio.Reader, tasks []Task) []Task {
	for {
		index := selectTaskByID(reader, tasks, "delete")
		if index == -1 {
			return tasks
		}
		if !confirm(reader) {
			fmt.Println("Pick another task to delete then.")
			continue
		}
		deletedTask := tasks[index].Title
		tasks = slices.Delete(tasks, index, index+1)
		fmt.Println("Deleted:", deletedTask)
		return tasks
	}

}

func confirm(reader *bufio.Reader) bool {
	for {
		fmt.Print("Are you sure? (y/n): ")

		choice := strings.ToLower(readLine(reader))

		switch choice {
		case "y":
			return true
		case "n":
			return false
		default:
			fmt.Println("Invalid response.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readInt(reader *bufio.Reader) int {
	input := readLine(reader)
	convertedNum, _ := strconv.Atoi(input)
	return convertedNum
}

func waitForEnter(reader *bufio.Reader) {
	fmt.Print("Press Enter to Continue...")
	_, _ = reader.ReadBytes('\n')
}

type Task struct {
	ID        int
	Title     string
	Completed bool
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var tasks []Task
	nextID := 1

	for {
		showMenu()
		choice := readInt(reader)
		if choice == 5 {
			fmt.Println("Thanks for using Rovin's TODO App!")
			break
		}
		if choice < 1 || choice > 4 {
			fmt.Println("Invalid number.")
			continue
		}

		switch choice {
		case 1:
			tasks, nextID = addTask(reader, tasks, nextID)
		case 2:
			viewTasks(tasks)
		case 3:
			tasks = completeTask(reader, tasks)
		case 4:
			tasks = deleteTask(reader, tasks)
		}
		waitForEnter(reader)

	}

}
