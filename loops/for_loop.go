package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	i := 1
	//while written in for
	for i < 10 {
		if i == 2 {
			i++
			continue
		}
		fmt.Println(i)
		if i == 5 {

			break
		}
		i++
	}
	for j := 0; j < 6; j++ {
		k := rand.Float64()
		fmt.Println(math.Sqrt(k))
	}
	arr := [5]int{7, 2, 9, 4, 5}
	for l := range 5 {
		fmt.Println(arr[l])
	}

}
