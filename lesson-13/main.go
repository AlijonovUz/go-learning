package main

import "time"

func main() {
	// Ikki xil tezlikda ma'lumot yuboradigan bufersiz kanallar
	channel1 := make(chan string)
	channel2 := make(chan string)

	// Har 1 soniyada "Tez" yuboruvchi goroutine
	go func() {
		for {
			channel1 <- "Tez"
			time.Sleep(time.Second * 1)
		}
	}()

	// Har 3 soniyada "Sekin" yuboruvchi goroutine
	go func() {
		for {
			channel2 <- "Sekin"
			time.Sleep(time.Second * 3)
		}
	}()

	// select qaysi kanal birinchi tayyor bo'lsa, o'shani darhol o'qiydi
	for {
		select {
		case message1 := <-channel1:
			println(message1)
		case message2 := <-channel2:
			println(message2)
		}
	}
}
