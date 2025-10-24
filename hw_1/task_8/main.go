package main

import "fmt"

func transferZero(a []int) []int {
	z := 0
	for z < len(a) && a[z] != 0 {
		z++
	}

	nz := z + 1
	for nz < len(a) {
		if a[nz] != 0 && z < nz {
			a[z], a[nz] = a[nz], a[z]
			z++
		}
		nz++
	}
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
