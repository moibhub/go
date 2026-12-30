package main

import (
	"fmt"
	"time"
)

/* func main() {
	c := make(chan bool)
	fmt.Println("main function started")
	go hello(c)
	<-c
	fmt.Println("main functions end")
}

func hello(c chan bool) {
	fmt.Println("hello goroutine started")
	time.Sleep(2 * time.Second)
	fmt.Println("hello goroutine finished")
	c <- true
} */

// Sending and receiving data from a channel is blocking, meaning it will wait until the other side is ready.

// in example below, the main function will not wait for the hello goroutine to finish before it ends, because there is no channel to synchronize them. The main function will end before the hello goroutine has a chance to complete its execution.
// and goroutines are asynchronous, meaning they run concurrently with the main function and other goroutines. The main function will not wait for the hello goroutine to finish before it ends, because there is no channel to synchronize them. The main function will end before the hello goroutine has a chance to complete its execution.
func main() {
	fmt.Println("main function started")
	go hello()
	fmt.Println("main functions end")
}

func hello() {
	fmt.Println("hello goroutine started")
	time.Sleep(2 * time.Second)
	fmt.Println("hello goroutine finished")
}
