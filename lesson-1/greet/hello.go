package greet

import "fmt"

// SayHello tashqi paketlardan (masalan, main) chaqiriladigan funksiya.
// Go'da bosh harf bilan boshlangan nomlar eksport qilingan (public) hisoblanadi.
func SayHello() {
	printInternal()
}

// printInternal faqat shu `greet` paketi ichida ishlatiladi.
// Kichik harf bilan boshlangani uchun boshqa paketlardan ko'rinmaydi.
func printInternal() {
	fmt.Println("Hello World")
}
