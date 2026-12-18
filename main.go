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

func (tm *TaskManager) GetTasks() []Task{
	return tm.Tasks
}

func main() {
	manager := TaskManager{}
	task1 := Task{
		ID:        1,
        Title:     "Learn Go structs",
        Completed: false,
	}
	task2 := Task{
		ID:        1,
        Title:     "Learn Go slices",
        Completed: false,
	}
	manager.AddTask(task1)
	manager.AddTask(task2)

	tasks := manager.GetTasks()
	
	fmt.Println(tasks)
}

