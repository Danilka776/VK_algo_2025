package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func sortNider(a []int) []int {
	l, m := 0, 0
	r := len(a) - 1
	for m <= r {
		if a[m] == 2 {
			swap(&a[m], &a[r])
			r -= 1
		} else if a[m] == 1 {
			m += 1
		} else {
			m += 1
			l += 1
		}

	}
	return a
}

func main() {
	var a []int = []int{2, 0, 1, 2, 1, 1, 0}
	fmt.Println(sortNider(a))
}
