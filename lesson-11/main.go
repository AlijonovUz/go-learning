package main

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	// Bir nechta goroutine tugashini kutish uchun WaitGroup o'zgaruvchisi
	var waitGroup sync.WaitGroup

	// 3 ta parallel goroutine ishga tushirilishini hisoblagichga (counter) kiritamiz
	waitGroup.Add(3)

	// 1-goroutine: display funksiyasini alohida oqimda ishga tushiramiz;
	// WaitGroup ichkariga berilmaydi, toki display faqat o'z vazifasini bajarsin
	go func() {
		display("Hello World!")
		waitGroup.Done() // Vazifa tugagach counter'ni 1 taga kamaytiramiz
	}()

	// 2-goroutine: xuddi shu funksiyani boshqa matn bilan parallel chaqiramiz
	go func() {
		display("What's up bro?")
		waitGroup.Done()
	}()

	// 3-goroutine: yulduzchali naqsh chiqaradigan alohida funksiyani parallel ishga tushiramiz
	go func() {
		newDisplay()
		waitGroup.Done()
	}()

	// Counter 0 ga tushmaguncha main funksiyani kutib turadi (deadlock bo'lmasligi uchun Done ishlashi shart)
	waitGroup.Wait()
}

func newDisplay() {
	for i := 1; i <= 5; i++ {
		// Go'da stringni '*' bilan ko'paytirib bo'lmaydi, shuning uchun strings.Repeat ishlatiladi
		println(strings.Repeat("*", i))
		time.Sleep(1 * time.Second)
	}
}

func display(text string) {
	for i := 1; i <= 5; i++ {
		// i (int) ni stringga o'tkazib, matn bilan yonma-yon chiqaramiz
		println(strconv.Itoa(i), text)
		time.Sleep(1 * time.Second)
	}
}