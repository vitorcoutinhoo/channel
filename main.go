package main

import (
	"fmt"
	"time"
)

func main() {
	msg1 := make(chan string)
	msg2 := make(chan string)

	go func() {
		time.Sleep(time.Second)
		msg1 <- "ping"
	}()

	go func() {
		time.Sleep(time.Second * 2)
		msg2 <- "pong"
	}()

	for range 2 {
		select {
		case ping := <-msg1:
			fmt.Println(ping)
		case pong := <-msg2:
			fmt.Println(pong)
		}
	}
}
