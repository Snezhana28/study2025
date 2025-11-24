package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"sync"
)

/*
libs:
flag для N
os signal для ctl+c
context
waitgroup
*/

func main() {
	nWorkers := flag.Int("workers", 5, "numbers of workers")
	flag.Parse()

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	ch := make(chan int)

	wg.Add(1)
	for i := 0; i < *nWorkers; i++ {
		go worker(i, ctx, ch, &wg)
	}
	for i := 0; i < 100; i++ {
		ch <- rand.Intn(100)
	}
	close(ch)

	cancel()
	wg.Wait()
}

func worker(id int, ctx context.Context, ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d done\n", id)
			return
		case value, ok := <-ch:
			if !ok {
				fmt.Printf("Worker %d: Channel closed\n", id)
				return
			}
			fmt.Printf("Worker %d: processed: %d\n", id, value)
		}
	}
}
