package main

import (
	"errors"
	"math"
)

func main() {
	// Boshlang'ich qiymatlar
	a := 10
	b := 20

	// Oddiy qiymat qaytaruvchi funksiyani chaqirish
	result := sum(a, b)
	println(result)

	// Ikki qiymat (natija va error) qaytaruvchi funksiyani tekshirish
	result2, err := sqrt(81)
	if err != nil {
		println(err)
	} else {
		println(result2)
	}

	// swap qiymat nusxasi bilan ishlaydi: tashqi a va b o'zgarmaydi
	println(a, b)
	println(swap(a, b))
	println(a, b)

	// swapByref ko'rsatkich (&a, &b) orqali asl a va b ni joyida almashtiradi
	println(a, b)
	println(swapByref(&a, &b))
	println(a, b)

	// MakeAdder a ni eslab qoluvchi (closure) funksiya qaytaradi; add(b) chaqirilganda a + b hisoblanadi
	add := MakeAdder(a)
	println(add(b))
}

// swap qiymat bo'yicha (by value) nusxa olib, almashtirilgan juftlikni qaytaradi
func swap(a, b int) (int, int) {
	a, b = b, a
	return a, b
}

// swapByref ko'rsatkich (pointer) orqali asl o'zgaruvchilar qiymatini to'g'ridan-to'g'ri almashtiradi
func swapByref(a, b *int) (int, int) {
	*a, *b = *b, *a
	return *a, *b
}

// sum ikkita butun son yig'indisini qaytaradi
func sum(a, b int) int {
	return a + b
}

// sqrt manfiy bo'lmagan sonning kvadrat ildizini, manfiy sonda esa xatolikni qaytaradi
func sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, errors.New("Manfiy son uchun aniq emas!")
	}

	return math.Sqrt(x), nil
}

// MakeAdder x qiymatini o'zida saqlab qoladigan va har chaqirilganda y ni qo'shib qaytaruvchi funksiya (closure) yaratadi
func MakeAdder(x int) func(y int) int {
	return func(y int) int {
		return x + y
	}
}
