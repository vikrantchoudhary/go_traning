package main

import (
	"fmt"
)

// dynamic array
func main() {
	/*nums := make([]int, 2, 5)
	//capacity -> max number of elements
	fmt.Println(cap(nums))
	fmt.Println(len(nums))
	nums = append(nums, 1, 2, 3)
	nums = append(nums, 2)
	nums = append(nums, 3)
	fmt.Println(nums)
	fmt.Println(cap(nums))
	fmt.Println(len(nums))

	nums2 := []int{}
	nums2 = append(nums2, 3)
	fmt.Println(nums2, len(nums2), cap(nums2))
	*/

	//copy function
	var cp1 = make([]int, 0, 5)
	var cp2 = make([]int, len(cp1))
	cp1 = append(cp1, 2)
	fmt.Println(cp1, cp2)
	copy(cp2, cp1)
	fmt.Println(cp1, cp2)

	arr := [5]int{1, 2, 3, 4, 5}
	//slice := make([]int , 2,5)
	slice := arr[1:4]
	slice[0] = 22

	fmt.Println(arr, slice)
}
