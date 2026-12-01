package main

import (
	"fmt"
	"time"
)

// type safety in channel , making sure which one is for send and which one for recieve
func emailSender(emailChan <-chan string, done chan<- bool) {
	defer func() {
		done <- true
	}()
	for emil := range emailChan {
		fmt.Printf("sending mail is %v \n", emil)
		time.Sleep(time.Second)
	}
}

//Buffered channel , we can send/recieve limited amount of data with blocking

func main() {
	emailChan := make(chan string, 4) //buffered chanel

	done := make(chan bool)
	go emailSender(emailChan, done)
	for i := 0; i < 10; i++ {
		emailChan <- fmt.Sprintf("%d_test@gmail.com", i)
	}
	fmt.Println("Done sending all emails")
	close(emailChan)
	/*emailChan <- "a@test.com"
	emailChan <- "b@test.com"
	fmt.Println(<-emailChan)
	fmt.Println(<-emailChan)*/
	<-done
}
