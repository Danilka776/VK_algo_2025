package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func revArr(a []int) []int {
	for i := 0; i < len(a)/2; i++ {
		swap(&a[i], &a[len(a)-i-1])
	}
	return a
}

func main() {
	var a []int = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(revArr(a))
}
