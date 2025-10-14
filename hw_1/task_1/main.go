package main

import "fmt"

func twoSum(nums []int, target int) []int {
	i, j := 0, len(nums)-1
	for i < j {
		sum := nums[i] + nums[j]
		if sum == target {
			fmt.Printf("%d + %d = %d\n", nums[i], nums[j], sum)
			return []int{i, j}
		} else if sum > target {
			j -= 1
		} else {
			i += 1
		}
	}
	return []int{-1, -1}
}

func main() {
	var a []int = []int{3, 8, 9, 11, 16, 18, 19, 21}
	fmt.Println(twoSum(a, 25))
	fmt.Println(twoSum(a, 100))
}
