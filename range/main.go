package main

import (
	"fmt"
	"math/rand"
)

func main() {
	//nums := make([]int, 5, 5)
	nums := []int{}
	for i := range 5 {
		nums = append(nums, i+rand.Int()%12)
		//nums[i] = rand.Int() % 12
	}
	fmt.Println(nums)
	result := SumOfNumbers(nums)
	fmt.Println(result)

	myMap := make(map[string]string)
	myMap["vik"] = "working"
	myMap["first"] = "Java"
	myMap["second"] = "Python"
	PrintMaps(myMap)

	var s string = "This  π % ^  π╬😀 check:) "
	PrintString(s)
}
