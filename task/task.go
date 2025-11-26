package task

import (
	"time"
	"github.com/google/uuid"
	"github.com/docker/go-connections/nat"
)


type Status int 


const (
	Pending Status = iota 
	Scheduled 
	Running 
	Completed 
	Failed
)

type Task struct {
	ID uuid.UUID
	Name string 
	Status Status
	Image string 
	CPU float64
	Memory int 
	Disk int 
	ExposedPorts nat.PortSet 
	PortBindings map[string]string 
	RestartPolicy string
	StartTime time.Time 
	FinishTime time.Time 

}

type TaskEvent struct {
	ID uuid.UUID 
	Status Status 
	Timestamp time.Time 
	Task Task	
}


