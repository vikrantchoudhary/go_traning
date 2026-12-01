package main

import "fmt"

func main2() {
	var arr [3]int
	fmt.Println(arr)
	arr2 := [3][2]int{{1, 2}, {3, 4}, {5, 6}}
	rows := len(arr2)
	cols := len(arr2[0])
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Print(arr2[i][j], " ")
		}
		fmt.Println()
	}

}
