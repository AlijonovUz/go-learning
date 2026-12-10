package main

// Ichki `greet` paketini modul yo'li (`lesson/greet`) orqali ulaymiz
import "lesson/greet"

// Dastur ishga tushganda shu `main()` funksiyadan boshlanadi
func main() {
	// Export qilingan (katta harf bilan boshlangan) funksiyani chaqirish
	greet.SayHello()
}
