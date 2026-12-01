package main

import "fmt"

func main8() {
	chan1 := make(chan int, 5)
	chan2 := make(chan string, 5)
	go func() {
		for i := 0; i < 10; i++ {
			chan1 <- i
		}
	}()
	go func() {
		for i := 0; i < 10; i++ {
			chan2 <- fmt.Sprintf("%d_chan", i)
		}
	}()
	for i := 0; i < 10; i++ {
		select {
		case chanVal1 := <-chan1:
			fmt.Println("Recieved data from channel 1", chanVal1)
		case chanVal2 := <-chan2:
			fmt.Println("Recieved data from channel 2", chanVal2)
		}
	}

}
