package main

import "fmt"

func Deferdemo() {
	defer fmt.Println(".. resouce cleanup ")
	fmt.Println("general stamtemnts")
}
