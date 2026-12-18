package main

import "fmt"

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


func main() {
	manager := TaskManager{}
	task1 := Task{
		ID:        1,
        Title:     "Learn Go structs",
        Completed: false,
	}
	manager.AddTask(task1)

	fmt.Println(manager.Tasks)
}

