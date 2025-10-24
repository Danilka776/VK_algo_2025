package main

type Node struct {
	data rune
	prev *Node
}
type Stack struct {
	top    *Node
	length int
}

func NewStack() Stack {
	return Stack{nil, 0}
}

func (this *Stack) Peek() rune {
	if this.length == 0 {
		return -1
	}
	return this.top.data
}
func (this *Stack) Pop() rune {
	if this.length == 0 {
		return -1
	}

	n := this.top
	this.top = n.prev
	this.length--
	return n.data
}
func (this *Stack) Push(value rune) {
	n := &Node{value, this.top}
	this.top = n
	this.length++
}

func isPalindrome1(s string) bool {
	var stack Stack = NewStack()
	for _, c := range s {
		stack.Push(c)
	}
	for _, c := range s {
		if stack.Pop() != c {
			return false
		}
	}
	return true
}

func isPalindrome2(s string) bool {
	left := 0
	right := len(s) - 1
	for left < right {
		if s[left] != s[right] {
			return false
		}
		left++
		right--
	}
	return true
}
