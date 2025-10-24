package main

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
	size int
}

func hasCycle(l LinkedList) bool {
	if l.head == nil || l.head.next == nil {
		return false
	}
	slow := l.head
	fast := l.head.next
	for slow != fast {
		if fast == nil || fast.next == nil {
			return false
		}
		slow = slow.next
		fast = fast.next.next
	}
	return true
}

func main() {
}
