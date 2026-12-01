package main

import (
	"fmt"
	"sync"
)

//race condition .. may not be atomic. to assure automaticity we need to control

type post struct {
	view int
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer wg.Done()
	p.view += 1

}
func main3() {
	var wg sync.WaitGroup
	mypost := post{view: 0}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go mypost.inc(&wg)
	}
	wg.Wait()
	fmt.Println(mypost.view)
}
