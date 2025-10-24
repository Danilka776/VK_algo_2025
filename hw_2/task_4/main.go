package main

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
	size int
}

func removeNode(l LinkedList, val int) LinkedList {
	var dummy *Node = &Node{0, l.head}
	prevNode := dummy
	curNode := l.head
	for curNode != nil {
		if curNode.data == val {
			prevNode.next = curNode.next
		} else {
			prevNode = curNode
		}

		curNode = curNode.next

	}
	return l
}

func main() {
}
