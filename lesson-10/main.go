package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
	go display("Hello World!")
	go display("What's up?")

	fmt.Scanln()
}

func display(n string) {
	for i := 1; true; i++ {
		fmt.Println(n, strconv.Itoa(i))
		time.Sleep(1 + time.Second)
	}
}
