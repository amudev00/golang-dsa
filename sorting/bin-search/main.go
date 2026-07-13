package main

import "fmt"

func main() {
	fmt.Println("---Binary search---")

	arr1 := [7]int{1, 2, 3, 4, 5, 6, 7}
	lo := 0
	hi := len(arr1) - 1
	num := 5
	found := false

	for lo <= hi {
		mid := (lo + hi) / 2

		if arr1[mid] == num {
			fmt.Println("num found at index", mid)
			found = true
			break
		} else if arr1[mid] > num {
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}

	if !found {
		fmt.Println("num not found")
	}
}

