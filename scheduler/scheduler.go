package scheduler

import (
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/golang-collections/collections/queue"
	"github.com/daniel13112001/kubu/task"
)

type Scheduler interface {
	SelectCandidateNodes()
	Score()
	Pick()
}