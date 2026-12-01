package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println(Add(17, 89.9))
	lang1, _, lang3 := Languages()
	fmt.Println(lang1, lang3)
	fn := func(a, b float32) float32 {
		return rand.Float32()/a + rand.Float32()/b
	}
	fmt.Println(Get_function_result(13.0, 17, fn))

	fmt.Println(VarAdd(7, 8, 12, 121))
}
