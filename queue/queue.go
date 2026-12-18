package main

import "fmt"

type Node struct {
	data any
	next *Node
}

type Queue struct {
	head *Node
	tail *Node
}

func (q *Queue) isEmpty() bool {
	return q.head == nil && q.tail == nil
}

func (q *Queue) enqueue(d any) bool {
	// Initialize Node
	node := &Node{
		data: d,
	}

	if q.head == nil {
		q.head = node
		q.tail = node
		return true
	}

	q.tail.next = node
	q.tail = node
	return true
}

func (q *Queue) dequeue() bool {
	if q.isEmpty() {
		return false
	}

	if q.head == q.tail {
		q.head = nil
		q.tail = nil
		return true
	}
	q.head = q.head.next
	return true
}

func main() {
	newQueue := Queue{}
	newQueue.enqueue("Aulia")
	newQueue.enqueue("Lubis")
	fmt.Println(newQueue.isEmpty())
	newQueue.dequeue()
	fmt.Println(newQueue.isEmpty())
	newQueue.dequeue()
	fmt.Println(newQueue.isEmpty())

}