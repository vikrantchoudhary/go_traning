package main

import "fmt"

func main() {
	Deferdemo()
	result := Add(10, 20, 10, 20)
	fmt.Println("Mutiple arguments : ", result)
	result = Add(11, 21, 0)
	fmt.Println("Mutiple arguments : ", result)
}
