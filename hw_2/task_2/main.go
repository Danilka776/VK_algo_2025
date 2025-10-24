package main

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
	size int
}

func reverse(l LinkedList) LinkedList {
	curNode := l.head
	next := curNode.next
	curNode.next = nil
	prevNode := curNode
	curNode = next

	for curNode != nil {
		next := curNode.next
		curNode.next = prevNode
		prevNode = curNode
		curNode = next
	}
	l.head = prevNode
	return l
}

func main() {
}
