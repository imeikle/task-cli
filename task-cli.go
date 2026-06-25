package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"
	"strconv"
	"time"
)

var ErrWrongFilter = errors.New("invalid status as filter")

type Task struct {
	ID          int
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func main() {
	cliArgs := os.Args
	if len(cliArgs) == 1 {
		log.Fatal("Please specify a subcommand.")
	}
	action := cliArgs[1]

	var tasks []Task
	var nextID func() int // Counter for ID value

	defer writeTasks(&tasks) // Write in-memory task list to JSON file on exit

	// Assume first run
	reentry := false
	_, err := os.Stat("tasks.json")

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			nextID = intSeq(0)
			_, err := os.Create("tasks.json")
			if err != nil {
				log.Fatal(err)
			}
		} else {
			log.Fatal(err)
		}
	} else {
		reentry = true
	}

	file, err := os.ReadFile("tasks.json")
	if err != nil {
		log.Fatal(err)
	}

	// File exists, so read in task list and set counter to next ID
	// This presumes that last ID has not been deleted. How to keep a list of previously used IDs?
	if reentry {
		json.Unmarshal(file, &tasks)
		last := tasks[len(tasks)-1]
		nextID = intSeq(last.ID)
	}

	switch action {
	case "add":
		if len(cliArgs) > 3 {
			log.Fatalf("Syntax: %s add <desc>", cliArgs[0])
		}
		tasks = append(tasks, addTask(cliArgs[2], nextID()))
	case "update":
		if len(cliArgs) != 4 {
			log.Fatalf("Syntax: %s update <task-id> <desc>", cliArgs[0])
		}
		taskID, err := strconv.Atoi(cliArgs[2])
		if err != nil {
			e, ok := err.(*strconv.NumError)
			if ok {
				log.Fatalf("task-id expects integer value, got \"%s\"", e.Num)
			}
			log.Fatal(err)
		}
		newDesc := cliArgs[3]
		errUpdate := (updateTask(taskID, newDesc, tasks))
		if errUpdate != nil {
			log.Fatal(errUpdate)
		}
	case "delete":
		if len(cliArgs) > 3 {
			log.Fatalf("Syntax: %s delete <task-id>", cliArgs[0])
		}
		taskID, err := strconv.Atoi(cliArgs[2])
		if err != nil {
			e, ok := err.(*strconv.NumError)
			if ok {
				log.Fatalf("task-id expects integer value, got \"%s\"", e.Num)
			}
			log.Fatal(err)
		}
		tasks, err = deleteTask(taskID, tasks)
		if err != nil {
			log.Fatal(err)
		}
	case "mark-in-progress":
		if len(cliArgs) > 3 {
			log.Fatalf("Syntax: %s mark-in-progress <task-id>", cliArgs[0])
		}
		taskID, err := strconv.Atoi(cliArgs[2])
		if err != nil {
			e, ok := err.(*strconv.NumError)
			if ok {
				log.Fatalf("task-id expects integer value, got \"%s\"", e.Num)
			}
			log.Fatal(err)
		}
		err = markTask(taskID, "in-progress", tasks)
		if err != nil {
			log.Fatal(err)
		}
	case "mark-done":
		if len(cliArgs) > 3 {
			log.Fatalf("Syntax: %s mark-done <task-id>", cliArgs[0])
		}
		taskID, err := strconv.Atoi(cliArgs[2])
		if err != nil {
			e, ok := err.(*strconv.NumError)
			if ok {
				log.Fatalf("task-id expects integer value, got \"%s\"", e.Num)
			}
			log.Fatal(err)
		}
		err = markTask(taskID, "done", tasks)
		if err != nil {
			log.Fatal(err)
		}
	case "list":
		if len(cliArgs) > 3 {
			log.Fatalf("Syntax: %s list [todo|in-progress|done]", cliArgs[0])
		}
		if len(cliArgs) < 3 {
			listAll(tasks)
		} else {
			filter := cliArgs[2]
			err := listTasks(filter, tasks)
			if err != nil {
				log.Fatal(err)
			}
		}
	}
}

func intSeq(i int) func() int {
	return func() int {
		i++
		return i
	}
}

func listAll(tasks []Task) {
	for _, t := range tasks {
		printTask(&t)
	}
}

func listTasks(filter string, tasks []Task) error {
	validFilters := []string{"todo", "in-progress", "done"}
	if slices.Contains(validFilters, filter) {
		for _, t := range tasks {
			if t.Status == filter {
				printTask(&t)
			}
		}
		return nil
	}
	return ErrWrongFilter
}

func (t *Task) mark(newStatus string) {
	t.Status = newStatus
	t.UpdatedAt = time.Now()
}

func markTask(taskID int, s string, taskls []Task) error {
	idx, err := findByID(taskID, taskls)
	if err != nil {
		return err
	}

	t := &taskls[idx]
	t.mark(s)

	return nil
}

func deleteTask(taskID int, taskls []Task) ([]Task, error) {
	idx, err := findByID(taskID, taskls)
	if err != nil {
		return taskls, err
	}

	var out []Task

	for i, t := range taskls {
		if i == idx {
			continue
		}
		out = append(out, t)
	}

	return out, nil
}

func (t *Task) update(newDesc string) {
	t.Description = newDesc
	t.UpdatedAt = time.Now()
}

func updateTask(taskID int, newDesc string, taskls []Task) error {
	idx, err := findByID(taskID, taskls)
	if err != nil {
		return err
	}

	t := &taskls[idx]
	t.update(newDesc)

	fmt.Println("Updated", taskID, "to", newDesc)
	return nil
}

func addTask(desc string, id int) Task {
	newTask := Task{id, desc, "todo", time.Now(), time.Now()}
	fmt.Println("Adding task:")
	printTask(&newTask)
	return newTask
}

func printTask(task *Task) {
	fmt.Println("ID:\t", task.ID)
	fmt.Println("Description:\t", task.Description)
	fmt.Println("Status:\t", task.Status)
	fmt.Println("CreatedAt:\t", task.CreatedAt.Format(time.UnixDate))
	fmt.Println("UpdatedAt:\t", task.UpdatedAt.Format(time.UnixDate))
}

func writeTasks(taskList *[]Task) {
	outFile, err := os.OpenFile("tasks.json", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}

	jsonList, err := json.Marshal(taskList)
	if err != nil {
		log.Fatal(err)
	}
	_, err = outFile.Write(jsonList)
	if err != nil {
		log.Fatal(err)
	}
	outFile.Close()
}

func findByID(id int, taskls []Task) (int, error) {
	for i, t := range taskls {
		if t.ID == id {
			return i, nil
		}
	}

	return -1, fmt.Errorf("ID: %d not found", id)
}
