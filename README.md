# Mighty TODO App

A simple command-line TODO application built with Go to practice core programming concepts such as structs, slices, functions, loops, user input, and clean code organization.

## Features

- ✅ Add new tasks
- ✅ View all tasks
- ✅ Mark tasks as completed
- ✅ Delete tasks by ID
- ✅ Automatic unique task IDs
- ✅ Confirmation prompt before completing or deleting tasks
- ✅ Input validation for invalid task IDs
- ✅ Reusable helper functions to reduce duplicate code

---

## Technologies Used

- Go
- Go Standard Library
  - `fmt`
  - `bufio`
  - `strings`
  - `strconv`
  - `slices`

---

## Installation

Clone the repository.

```bash
git clone https://github.com/rovinocampoo/go-todo-cli.git
```

Navigate to the project directory.

```bash
cd go-todo-cli
```

Run the application.

```bash
go run .
```

---

## Usage

After launching the application, choose one of the available options:

```text
1. Add Task
2. View Tasks
3. Complete Task
4. Delete Task
5. Exit
```

Each task is assigned a unique ID that remains unchanged, even after tasks are deleted.

Example:

```text
1. [ ] Learn Go
2. [✓] Finish TODO App
3. [ ] Push project to GitHub
```

---

## Project Structure

```
go-todo-cli/
│
├── main.go
├── go.mod
└── README.md
```

---

## Concepts Practiced

This project was created to reinforce the following Go concepts:

- Variables
- Functions
- Structs
- Slices
- Loops
- Switch statements
- Multiple return values
- User input using `bufio.Reader`
- Input validation
- Helper functions
- Code reuse
- Separation of responsibilities
- Basic CRUD operations

---

## What I Learned

While building this project, I learned how to:

- Design reusable helper functions
- Reduce duplicate code by extracting common logic
- Separate responsibilities into focused functions
- Work with slices for adding, updating, and deleting data
- Validate user input
- Build an interactive command-line application
- Improve code readability through refactoring

---

## Future Improvements

- [ ] Save tasks to a JSON file
- [ ] Load tasks automatically on startup
- [ ] Edit task titles
- [ ] Search tasks by keyword
- [ ] Sort tasks
- [ ] Add due dates
- [ ] Add task priorities
- [ ] Unit tests
- [ ] PostgreSQL database
- [ ] REST API version
- [ ] Web interface using Go

---

## Author

**Kharl Rovin Ocampo**

GitHub: https://github.com/rovinocampoo