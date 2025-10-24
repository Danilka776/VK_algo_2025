package main

import "fmt"

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
	size int
}

func PrintList(list *LinkedList) {
	curNode := list.head
	for curNode != nil {
		fmt.Printf("%d -> ", curNode.data)
		curNode = curNode.next
	}
	fmt.Println()
}

func mergeLists(l1, l2 LinkedList) *LinkedList {
	curNode1 := l1.head
	curNode2 := l2.head
	var curNewNode *Node
	if curNode1.data < curNode2.data {
		curNewNode = curNode1
		curNode1 = curNode1.next
	} else {
		curNewNode = curNode2
		curNode2 = curNode2.next
	}

	newList := &LinkedList{curNewNode, 0}

	for curNode1 != nil && curNode2 != nil {
		if curNode1.data < curNode2.data {
			curNewNode.next = curNode1
			curNewNode = curNode1
			curNode1 = curNode1.next
		} else {
			curNewNode.next = curNode2
			curNewNode = curNode2
			curNode2 = curNode2.next
		}
	}
	if curNode1 == nil {
		curNewNode.next = curNode2
	} else {
		curNewNode.next = curNode1
	}
	return newList
}

func main() {
	node13 := Node{13, nil}
	node8 := Node{8, &node13}
	node6 := Node{6, &node8}
	node3 := Node{3, &node6}
	var list1 LinkedList = LinkedList{&node3, 3}
	PrintList(&list1)

	node11 := Node{11, nil}
	node9 := Node{9, &node11}
	node7 := Node{7, &node9}
	node4 := Node{4, &node7}
	var list2 LinkedList = LinkedList{&node4, 3}
	PrintList(&list2)

	PrintList(mergeLists(list1, list2))
}
