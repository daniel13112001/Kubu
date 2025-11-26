package main 

import (
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/daniel13112001/kubu/task"
)


func main() {
	t := task.Task{
		ID: uuid.New(),
		Name: "Task-1",
		Status: task.Pending,
		Image: "Image-1",
		Memory: 1024,
		Disk: 1,
	}

	te := task.TaskEvent{
		ID: uuid.New(),
		Status: task.Pending,
		Timestamp: time.Now(),
		Task: t,
	}

	fmt.Println(t, te)
}