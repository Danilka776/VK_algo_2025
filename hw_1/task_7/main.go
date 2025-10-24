package main

import "fmt"

func transferOdd(a []int) []int {
	e := 0
	for i := 0; i < len(a); i++ {
		if a[i]%2 == 0 {
			a[i], a[e] = a[e], a[i]
			e++
		}
	}
	return a
}

func main() {
	var a []int = []int{1, 6, 10, 3, 2, 4, 1, 11, 8, 9}
	fmt.Println(transferOdd(a))
}
