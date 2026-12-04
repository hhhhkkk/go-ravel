package queue

import (
	"context"
	"sync"
)


type QueueData struct {
	Value string
}

type Queue struct{
	input chan QueueData
}

var getQueue = sync.OnceValue(func() *Queue {
	return &Queue{
		input: make(chan QueueData, 1024), // 容量写死
	}
})
func New(len int) *Queue {
	return getQueue()
}

func (q *Queue) Push(ctx context.Context, data QueueData) (bool, error) {
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case q.input <- data:
		return true, nil
	}
}

func (q *Queue) Pop(ctx context.Context) (QueueData, error) {
	select {
	case <-ctx.Done():
		return QueueData{}, ctx.Err()
	case data := <-q.input:
		return data, nil
	}
}
