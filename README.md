# The Mighty TODO App

My second Go project as part of my Go learning journey.

A simple command-line TODO application that allows users to manage their tasks while persisting data using JSON files.

---

## Features

- Add Tasks
- View Tasks
- Edit Tasks
- Delete Tasks
- Toggle Complete/Incomplete
- Automatic JSON Persistence
- Loads existing tasks on startup
- Continues task IDs across sessions
- Confirmation prompts for destructive actions

---

## Concepts Learned

This project helped me practice:

- Structs
- Slices
- Functions
- Multiple Return Values
- Error Handling
- File I/O
- JSON Marshal / Unmarshal
- Reading & Writing Files
- Pointers
- Helper Functions
- CRUD Application Design

---

## Technologies

- Go
- encoding/json
- os
- bufio
- slices

---

## Project Structure

```
main.go

├── Menu
├── Features
│   ├── Add Task
│   ├── View Tasks
│   ├── Edit Task
│   ├── Delete Task
│   ├── Toggle Task
│   ├── Save Tasks
│   └── Load Tasks
└── Helpers
```

---

## Example

```
1. Add Task
2. View Tasks
3. Toggle Task
4. Delete Task
5. Edit Task
6. Exit

Choose (1-6):
```

Tasks are automatically saved into:

```
tasks.json
```

and loaded automatically the next time the application starts.

---

## What I Learned

This project taught me how to build a complete CRUD application in Go while keeping the code organized by separating user interaction, business logic, and persistence.

It also introduced me to JSON serialization, file handling, and designing small applications with maintainable functions.

---

## Next Project

This project is considered **Version 1.0 Complete**.

Next step:
- Build an HTTP REST API in Go
- Learn packages and project structure
- Connect Go to PostgreSQL

## Author

**Kharl Rovin Ocampo**

Second Go project built while learning Go from scratch.