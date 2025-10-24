package main

import "fmt"

func mergeArr(a, b []int) []int {
	ra := len(a) - len(b) - 1
	rb := len(b) - 1
	r := len(a) - 1
	for rb >= 0 {
		if ra >= 0 && a[ra] > b[rb] {
			a[ra], a[r] = a[r], a[ra]
			ra -= 1
		} else {
			b[rb], a[r] = a[r], b[rb]
			rb -= 1
		}
		r -= 1
	}
	return a
}

func main() {
	var a []int = []int{1, 2, 3, 0, 0, 0}
	var b []int = []int{2, 5, 6}
	fmt.Println(mergeArr(a, b))

	var a1 []int = []int{3, 8, 10, 11, 0, 0, 0}
	var b1 []int = []int{1, 7, 9}
	fmt.Println(mergeArr(a1, b1))
}
