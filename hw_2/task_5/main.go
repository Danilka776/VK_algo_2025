package main

import (
	"errors"
)

type Node struct {
	data rune
	next *Node
}

type Queue struct {
	front *Node
	rear  *Node
	size  int
}

func NewQueue() *Queue {
	return &Queue{
		front: nil,
		rear:  nil,
		size:  0,
	}
}

func (q *Queue) Push(value rune) {
	newNode := &Node{
		data: value,
		next: nil,
	}

	if q.rear == nil {
		q.front = newNode
		q.rear = newNode
	} else {
		q.rear.next = newNode
		q.rear = newNode
	}
	q.size++
}

func (q *Queue) Pop() (rune, error) {
	if q.front == nil {
		return 0, errors.New("очередь пуста")
	}

	value := q.front.data
	q.front = q.front.next

	if q.front == nil {
		q.rear = nil
	}

	q.size--
	return value, nil
}

func (q *Queue) Peek() rune {
	if q.front == nil {
		return -1
	}
	return q.front.data
}

// func (q *Queue) Print() {
//     if q.front == nil {
//         fmt.Println("Очередь пуста")
//         return
//     }

//     current := q.front
//     fmt.Print("Очередь: ")
//     for current != nil {
//         fmt.Printf("%d ", current.data)
//         current = current.next
//     }
//     fmt.Println()
// }

func isSubsequense1(a, b string) bool {
	q := NewQueue()
	for _, c := range a {
		q.Push(c)
	}
	for _, c := range b {
		if q.Peek() == c {
			q.Pop()
		}
	}
	return q.size == 0
}

func isSubsequense2(a, b string) bool {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			i += 1
		}
		j += 1
	}
	return i == len(a)
}

func main() {

}
