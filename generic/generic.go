package main

import "fmt"

func printSlice[T comparable](items []T) {
	for _, items := range items {
		fmt.Println(items)
	}
}

func main() {
	input := []int{1, 2, 3, 4, 5}
	//input := []string{"java", "go", "python"}
	printSlice(input)
}
