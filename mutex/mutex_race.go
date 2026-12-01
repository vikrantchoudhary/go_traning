package main

import (
	"fmt"
	"sync"
)

type PostView struct {
	view int
	mu   sync.Mutex
}

func (p *PostView) increment(wg *sync.WaitGroup) {
	//defer wg.Done()
	//defer p.mu.Unlock()
	defer func() {
		p.mu.Unlock()
		wg.Done()
	}()
	p.mu.Lock()
	p.view += 1

}

func main() {
	var wg sync.WaitGroup
	post := PostView{view: 0}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go post.increment(&wg)
	}
	wg.Wait()

	fmt.Println(post.view)
}
