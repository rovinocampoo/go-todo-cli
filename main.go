package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func addTask(reader *bufio.Reader, tasks []string) []string {
	fmt.Print("Enter Task:")
	inputTask := readLine(reader)
	tasks = append(tasks, inputTask)
	fmt.Println("Task", inputTask, "added.")
	return tasks
}

func deleteTask(reader *bufio.Reader, tasks []string) []string {
	for {
		if len(tasks) == 0 {
			fmt.Println("No tasks to delete.")
			return tasks
		}
		viewTasks(tasks)
		fmt.Print("Which task do you want to delete (number assigned):")
		taskNumber := readInt(reader)
		if taskNumber < 1 || taskNumber > len(tasks) {
			fmt.Println("Invalid number.")
			continue
		}
		fmt.Print("Are you sure? (y/n): ")
		inputChoice := readLine(reader)
		switch inputChoice {
		case "y":
			deletedTask := tasks[taskNumber-1]
			tasks = slices.Delete(tasks, taskNumber-1, taskNumber)
			fmt.Println("Deleted:", deletedTask)
		case "n":
			fmt.Println("Pick another task then:")
			continue
		default:
			fmt.Println("Invalid response.")
			continue
		}
		return tasks
	}
}

func viewTasks(tasks []string) {
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	for index, task := range tasks {
		fmt.Printf("%d. %s\n", index+1, task)
	}
}

func showMenu() {
	fmt.Println("==================================================================")
	fmt.Println("Rovin's second Go project. The Mighty TODO APP!")
	fmt.Println("==================================================================")
	fmt.Println("\n1. Add Task")
	fmt.Println("2. View Tasks")
	fmt.Println("3. Delete Task")
	fmt.Println("4. Exit")
	fmt.Print("Choose (1-4):")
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

func main() {
	reader := bufio.NewReader(os.Stdin)
	var tasks []string

	for {
		showMenu()
		choice := readInt(reader)
		if choice == 4 {
			fmt.Println("Thanks for using Rovin's TODO App!")
			break
		}
		if choice < 1 || choice > 3 {
			fmt.Println("Invalid number.")
			continue
		}

		switch choice {
		case 1:
			tasks = addTask(reader, tasks)
		case 2:
			viewTasks(tasks)

		case 3:
			tasks = deleteTask(reader, tasks)
		}
		waitForEnter(reader)

	}

}
