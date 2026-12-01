package main

import (
	"fmt"
	"maps"
)

func main() {
	/*maps := make(map[string]int)
	maps["vik"] = 1
	maps["tit"] = 2
	fmt.Println(maps)
	maps2 := map[string]int{"test": 1, "test2": 3}
	fmt.Println(maps2)
	v, ok := maps2["test"]
	if ok {
		fmt.Println("element found ", v)
	} else {
		fmt.Println("not found")
	}
	/*for ok,v := maps {
		fmt.Println(k, v)
	}else {
		fmt.Println("no data")
	}*/
	m1 := map[string]int{"shirt": 50, "jeans": 100}
	m2 := map[string]int{"shirt": 50, "jeans": 100}
	fmt.Println(maps.Equal(m1, m2))

}
