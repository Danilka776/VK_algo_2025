package main

import "fmt"

func revArr(a []int, i, j int) []int {
	for i < j {
		a[i], a[j] = a[j], a[i]
		j -= 1
		i += 1
	}
	return a
}

func revPartArr(a []int, k int) []int {
	k = k % len(a)
	revArr(a, 0, len(a)-1)
	revArr(a, 0, k-1)
	revArr(a, k, len(a)-1)
	return a
}

func main() {
	var a []int = []int{1, 2, 3, 4, 5, 6, 7}
	fmt.Println(revPartArr(a, 10))
}
