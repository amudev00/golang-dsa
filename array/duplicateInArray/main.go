// Duplicate in Array

package main 

import "fmt"

/*
TestFindDuplicate tests solution(s) with the following signature and problem description:

	FindDuplicate(list []int) int

Given an unsorted slice of n positive integers like {3,2,1,4,5,4,…,n} where each number is smaller
than n and there is at most one duplicate, return the duplicate value like 4.
*/


func FindDuplicate(list [] int ) int {
	for i := 0 ; i<len(list);i++{
		for j:= i+1 ; j<len(list);j++{
			if list[i]==list[j]{
			return list[i]}
		}
	}
	return -1
}
func main(){
	fmt.Println(FindDuplicateUsingMaps([]int{1,2,3,4}))
	fmt.Println(FindDuplicateUsingMaps([]int{1,2,3,4,5,1}))
	
}
func FindDuplicateUsingMaps(list [] int ) int {
	seen := make(map[int]bool)	
	for _ , item := range list{
		if seen[item]{
			return item 
		}
		seen[item] = true
 
}
	return -1
}









