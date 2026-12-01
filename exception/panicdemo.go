package main

import "fmt"

func recoverMode() {

	if r := recover(); r != nil {
		fmt.Printf("In recover state %v\n", r)
	}
}

func main2() {
	//defer recoverMode()
	panic("This is dummy panic")

}
