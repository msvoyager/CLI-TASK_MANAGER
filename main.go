package main

import (
	"fmt"
)

type Task struct {
	ID        int
	Title     string
	Completed bool
}

type TaskManager struct {
	Tasks []Task
}

func (tm *TaskManager) AddTask(t Task) {
	tm.Tasks = append(tm.Tasks, t)
}

func (tm TaskManager) GetTasks() []Task {
	return tm.Tasks
}

func (tm *TaskManager) CompleteTask(id int) error {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			tm.Tasks[i].Completed = true
			return nil
		}

	}

	return fmt.Errorf("task with ID %d not found", id)
}

func main() {
	manager := TaskManager{}
	task1 := Task{
		ID:        1,
		Title:     "Learn Go structs",
		Completed: false,
	}
	task2 := Task{
		ID:        2,
		Title:     "Learn Go slices",
		Completed: false,
	}
	manager.AddTask(task1)
	manager.AddTask(task2)

	tasks := manager.GetTasks()
	fmt.Println(tasks)
	err := manager.CompleteTask(2)
	tasks = manager.GetTasks()
	fmt.Println(tasks, err)
}
