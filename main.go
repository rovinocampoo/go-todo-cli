package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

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

func deleteTask(reader *bufio.Reader, tasks []Task) []Task {
	for {
		index := -1
		if len(tasks) == 0 {
			fmt.Println("No task to delete.")
			return tasks
		}
		viewTasks(tasks)
		fmt.Print("Which task do you want to delete (ID assigned):")
		taskNumber := readInt(reader)
		for i, task := range tasks {
			if taskNumber == task.ID {
				index = i
				break
			}
		}
		if index == -1 {
			fmt.Println("Task ID not found.")
			continue
		}
		fmt.Print("Are you sure? (y/n): ")
		inputChoice := readLine(reader)
		switch inputChoice {
		case "y":
			deletedTask := tasks[index].Title
			tasks = slices.Delete(tasks, index, index+1)
			fmt.Println("Deleted:", deletedTask)
			return tasks
		case "n":
			fmt.Println("Pick another task then:")
			continue
		default:
			fmt.Println("Invalid response.")
			continue
		}
	}
}

func viewTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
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

func completeTask(reader *bufio.Reader, tasks []Task) []Task {
	for {
		index := -1
		if len(tasks) == 0 {
			fmt.Println("No task to complete.")
			return tasks
		}
		viewTasks(tasks)
		fmt.Print("Which task do you want to complete (ID assigned):")
		taskNumber := readInt(reader)
		for i, task := range tasks {
			if taskNumber == task.ID {
				index = i
				break
			}
		}
		if index == -1 {
			fmt.Println("Task ID not found.")
			continue
		}
		fmt.Print("Are you sure? (y/n): ")
		inputChoice := readLine(reader)
		switch inputChoice {
		case "y":
			tasks[index].Completed = true
			fmt.Println("Completed:", tasks[index].Title)
			return tasks
		case "n":
			fmt.Println("Pick another task then:")
			continue
		default:
			fmt.Println("Invalid response.")
			continue
		}
	}
}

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
