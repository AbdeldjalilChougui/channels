package main

import (
	"fmt"
	"sync"

)

func main () {
	myCh := make(chan int, 5)
	wg := &sync.WaitGroup{}

	wg.Add(2)

	// Read Only
	go func(ch <-chan int, wg *sync.WaitGroup) {
		val, isOpen := <-ch

		fmt.Println(val)
		fmt.Println(isOpen)

		wg.Done()
	} (myCh, wg)

	// Send Only
	go func(ch chan<- int, wg *sync.WaitGroup) {
		ch <- 5
		ch <- 6
		close(ch)
		wg.Done()
	} (myCh, wg)

	wg.Wait()
}