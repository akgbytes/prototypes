package main

import (
	"fmt"
	"sync"
)

type BlockingQueue struct {
	items    []any
	capacity int
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
}

func NewBlockingQueue(capacity int) *BlockingQueue {
	q := &BlockingQueue{
		items:    make([]any, 0, capacity),
		capacity: capacity,
	}

	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)

	return q
}

func (q *BlockingQueue) Enqueue(item any) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for q.capacity == len(q.items) {
		q.notFull.Wait()
	}

	q.items = append(q.items, item)
	q.notEmpty.Signal()
}

func (q *BlockingQueue) Dequeue() any {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.items) == 0 {
		q.notEmpty.Wait()
	}

	item := q.items[0]
	q.items = q.items[1:]
	q.notFull.Signal()

	return item
}

func main() {
	q := NewBlockingQueue(3)

	go func() {
		for range 5 {
			item := q.Dequeue()
			fmt.Println("Dequeued: ", item)
		}
	}()

	for i := range 5 {
		fmt.Println("Enqueuing: ", i)
		q.Enqueue(i)

	}

}
