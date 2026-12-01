package main

import "fmt"

func task1(done chan bool) {
	defer func() {
		done <- true
	}()
	fmt.Println("process ... ")
	//done <- true
}
func main6() {
	done := make(chan bool)
	go task1(done)
	<-done
}
