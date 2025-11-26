package manager 

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/golang-collections/collections/queue"
	"github.com/daniel13112001/kubu/task"
)

type Manager struct {
	TaskQueue queue.Queue
	Workers []string 
	TaskDb map[string]*task.Task 
	EventDb map[string]*task.TaskEvent
	WorkerTaskMap map[string][]uuid.UUID
	TaskWorkerMap map[uuid.UUID]string
}

func (m *Manager) SelectWorker() {
	fmt.Println("This is will select a worker!")
}

func (m *Manager) UpdateTasks(){
	fmt.Println("This will update tasks")
}

func (m *Manager) SendWork(){
	fmt.Println("This will send work to others!")
}