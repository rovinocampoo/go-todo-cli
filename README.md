# Mighty TODO App

A simple command-line TODO application built in Go to practice programming fundamentals such as functions, slices, structs, loops, and user input.

---

## Features

- Add new tasks
- View all tasks
- Mark tasks as completed
- Delete tasks by ID
- Confirmation before deleting or completing a task
- Automatically assigns unique task IDs

---

## Technologies Used

- Go
- Go Standard Library
  - fmt
  - bufio
  - strings
  - strconv
  - slices

---

## Installation

Clone the repository.

```bash
git clone https://github.com/rovinocampoo/go-todo-cli
```

Go into the project.

```bash
cd mighty-todo-app
```

Run the application.

```bash
go run .
```

---

## Usage

Select an option from the menu.

```
1. Add Task
2. View Tasks
3. Complete Task
4. Delete Task
5. Exit
```

Tasks are assigned unique IDs that remain unchanged even after deletions.

---

## Project Structure

```
main.go
```

Current implementation includes:

- Task struct
- Helper functions
- Slice manipulation
- Menu-driven interface

---

## Concepts Practiced

- Variables
- Functions
- Structs
- Slices
- Loops
- Switch statements
- Multiple return values
- User input with bufio.Reader
- Helper functions
- Clean code organization

---

## Future Improvements

- [ ] Save tasks to JSON
- [ ] Load tasks on startup
- [ ] Edit task titles
- [ ] Search tasks
- [ ] Sort tasks
- [ ] Add due dates
- [ ] PostgreSQL database
- [ ] Unit tests

## Author

Kharl Rovin Ocampo