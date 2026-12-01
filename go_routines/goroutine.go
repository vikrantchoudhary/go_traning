package main

import (
	"fmt"
)

func task2(id int) {
	fmt.Println("Doing task ", id)
}
func main2() {
	for i := 0; i < 10; i++ {
		//go task(i)
		go func(i int) {
			fmt.Println(i)
		}(i)

	}
	//time.Sleep(time.Second * 2)
}
