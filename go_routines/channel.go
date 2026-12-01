package main

import (
	"fmt"
	"time"
)

func processNum(numChan chan int) {
	//fmt.Println("Proxess number ", <-numChan)
	for num := range numChan {
		fmt.Println("Processing number ", num)
		time.Sleep(time.Second)
	}
}
func sum(result chan int, num1 int, num2 int) {
	res := num1 + num2
	result <- res
}

func main45() {
	result := make(chan int)
	go sum(result, 5, 8)
	res := <-result
	fmt.Println(res)
	/*numChan := make(chan int)
	go processNum(numChan)
	for {
		numChan <- rand.Intn(100)
	}*/

	//numChan <- 5
	//time.Sleep(time.Second * 2)
	/*messageChan := make(chan string)
	messageChan <- "ping" //blocking till reciever is not ready
	msg := <-messageChan
	fmt.Println(msg)*/
}
