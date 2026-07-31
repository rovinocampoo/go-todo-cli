# Mighty TODO App

A simple command-line TODO application built in Go to practice Go fundamentals including structs, slices, functions, reusable helper methods, and clean program organization.

---

## Features

- ✅ Add new tasks
- 📋 View all tasks
- 🔄 Toggle task completion (Complete ↔ Incomplete)
- ✏️ Edit existing task titles
- 🗑️ Delete tasks by ID
- ✔️ Confirmation prompts before modifying tasks
- 🆔 Automatically assigns unique task IDs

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

Navigate into the project.

```bash
cd mighty-todo-app
```

Run the application.

```bash
go run .
```

---

## Usage

Choose an option from the menu.

```
1. Add Task
2. View Tasks
3. Toggle Tasks
4. Delete Task
5. Edit Task
6. Exit
```

Every task receives a unique ID that remains unchanged, even after tasks are deleted.

---

## Project Structure

```
main.go
```

Current implementation includes:

- Task struct
- Menu-driven interface
- Helper functions
- Slice manipulation
- User input validation
- Reusable task-selection logic

---

## What I Learned

This project helped me practice:

### Go Fundamentals

- Variables
- Functions
- Structs
- Slices
- Loops
- Switch statements
- Multiple return values
- User input with `bufio.Reader`

### Writing Cleaner Code

- Breaking large problems into smaller reusable functions
- Avoiding duplicate code (DRY principle)
- Creating helper functions
- Separating business logic from user interaction
- Returning early to reduce nested conditions
- Organizing code into reusable components

### Program Design

- Using a `Task` struct to model data
- Working with slices of structs
- Finding items by ID
- Editing data inside slices
- Deleting elements using `slices.Delete()`
- Toggling boolean values
- Building a reusable task selection workflow
- Designing a menu-driven CLI application

---

## Future Improvements

- [ ] Save tasks to JSON
- [ ] Load tasks on startup
- [ ] Search tasks
- [ ] Filter completed tasks
- [ ] Sort tasks
- [ ] Add due dates
- [ ] Add task priorities
- [ ] PostgreSQL database
- [ ] Unit tests
- [ ] Package the project into multiple Go files

---

## Author

**Kharl Rovin Ocampo**

Second Go project built while learning Go from scratch.