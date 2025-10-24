package main

import "fmt"

func sortOneZero(a []int) []int {
	l := 0
	r := len(a) - 1
	for l < r {
		if a[l] == 1 {
			a[l], a[r] = a[r], a[l]
			r -= 1
		} else {
			l += 1
		}
	}
	return a
}

func main() {
	var a []int = []int{0, 0, 1, 0, 1, 0, 1, 1, 0}
	fmt.Println(sortOneZero(a))

}
