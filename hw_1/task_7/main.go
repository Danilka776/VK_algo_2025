package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}
func transferOdd(a []int) []int {
	o, e := 0, 0
	for a[e]%2 != 1 && e < len(a)-1 {
		e += 1
	}
	o = e
	for a[o]%2 != 0 && o < len(a)-1 {
		o += 1
	}
	for o < len(a)-1 && e < len(a)-1 {
		swap(&a[o], &a[e])
		for a[o]%2 != 0 && o < len(a)-1 {
			o += 1
		}
		for a[e]%2 != 1 && e < len(a)-1 {
			e += 1
		}
	}
	return a
}

func main() {
	var a []int = []int{6, 10, 3, 2, 4, 1, 11, 8, 9}
	fmt.Println(transferOdd(a))
}
