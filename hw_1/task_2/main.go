package main

import "fmt"

func revArr(a []int) []int {
	for i := 0; i < len(a)/2; i++ {
		a[i], a[len(a)-i-1] = a[len(a)-i-1], a[i]
	}
	return a
}

func main() {
	var a []int = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(revArr(a))
}
