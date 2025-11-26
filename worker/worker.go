package worker


import (
	"fmt"
	"github.com/google/uuid"
	"github.com/golang-collections/collections/queue"
	"github.com/daniel13112001/kubu/task"
)

type Worker struct {
	Name string 
	Queue queue.Queue 
	Db map[uuid.UUID]*task.Task
	TaskCount int
}

func (w *Worker) CollectStats() {

	fmt.Println("This is the stats collector for a worker!")
}

func (w *Worker) RunTask() {

	fmt.Println("This iwill run tasks on the worker")
}

func (w *Worker) StartTask() {

	fmt.Println("This will start tasks on the worker")
}

func (w *Worker) StopTask() {

	fmt.Println("This will stop tasks on the worker")
}