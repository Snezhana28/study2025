package main

import (
	"fmt"
	"math/rand"
	"sync"
	//"time"
)

type Data[K comparable, V any] struct {
	Info map[K]V
	Mu   sync.Mutex
}

func NewData[K comparable, V any]() *Data[K, V] {
	return &Data[K, V]{Info: make(map[K]V)}
}

func (d *Data[K, V]) Get(key K) (V, bool) {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	value, ok := d.Info[key]
	return value, ok

	d.Mu.Unlock()
	return value, ok
}

func (d *Data[K, V]) Add(key K, value V) {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	d.Info[key] = value

}

func (d *Data[K, V]) Delete(key K) {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	delete(d.Info, key)
}

func main() {
	//data := NewData[int, string]()
	//data.Add(2, "cat")
	//data.Add(9, "racoon")
	//Animal, exists := data.Get(9)
	//if exists {
	//	fmt.Println(Animal)
	//} else {
	//	fmt.Println("oooooops")
	//}
	//data.Delete(9)
	//Animal2, exists2 := data.Get(9)
	//if exists2 {
	//	fmt.Println(Animal2)
	//} else {
	//	fmt.Println("oooooops")
	//}

	data := NewData[int, int]()
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				key := rand.Intn(1000)
				value := rand.Intn(100)
				data.Add(key, value)
				fmt.Printf("Worker %v: %v %v\n", worker, key, value)
				//time.Sleep(500 * time.Millisecond)
			}
		}(worker)

	}
	wg.Wait()
}
