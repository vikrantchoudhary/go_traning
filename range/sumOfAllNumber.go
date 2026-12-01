package main

import "fmt"

func SumOfNumbers(nums []int) int {
	total := 0
	for i, num := range nums {
		fmt.Printf("\niterating %d , current total = %d \t", i, total)
		total += num
	}

	return total
}
func PrintMaps[K comparable, V any](m map[K]V) {
	for k, v := range m {
		fmt.Printf("%v : %v \n", k, v)
	}
	fmt.Println("-----")
}
func PrintString(s string) {
	for i, c := range s {
		fmt.Println(" ", i, " : ", c, "\t")
		// c is unicode code (>255 ASCII)  rune -> to store chacter
		// starting byte of rune
		//255-> 1 byte for unicode value >255 ,2 byte
	}
}
