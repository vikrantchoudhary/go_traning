package main

import "fmt"

// support variables
func VariableCheck() {
	var x rune = 'a' // Semantic Intent : represents a single unicode code point
	fmt.Println(x)
	var t int32 = 10
	fmt.Println(t % 3)
	var y int64 = 15.0 //auto typecast
	y += 10.0
	fmt.Println("float ", y/7)
	var isMale = true
	if isMale {
		fmt.Println("yes")
	} else {
		fmt.Println("No")
	}

}
