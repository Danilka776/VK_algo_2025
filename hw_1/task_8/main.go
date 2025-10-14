package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func transferZero(a []int) []int {
	z, nz := 0, 0
	for a[z] != 0 && z < len(a)-1 {
		z += 1
	}
	nz = z
	for a[nz] == 0 && nz < len(a)-1 {
		nz += 1
	}
	for z < len(a)-1 && nz < len(a)-1 {
		swap(&a[z], &a[nz])
		for a[z] != 0 && z < len(a)-1 {
			z += 1
		}
		for a[nz] == 0 && nz < len(a)-1 {
			nz += 1
		}
	}
	swap(&a[z], &a[nz])
	return a
}

func main() {
	var a []int = []int{0, 0, 1, 0, 3, 12}
	fmt.Println(transferZero(a))

	var a1 []int = []int{0, 3, 5, 8, 6, 0, 0, 8, 9}
	fmt.Println(transferZero(a1))

	var a2 []int = []int{5, 0, 0, 1, 0, 3, 12}
	fmt.Println(transferZero(a2))
}
