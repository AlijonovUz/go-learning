// arifmetik operatorlar

package main

import "fmt"

func operators1() {
	a := 64
	b := 20

	// qo'shish
	result1 := a + b
	fmt.Printf("a + b ning natijasi = %d", result1)

	// ayrish
	result2 := a - b
	fmt.Printf("\na - b ning natijasi = %d", result2)

	// ko'paytirish
	result3 := a * b
	fmt.Printf("\na * b ning natijasi = %d", result3)

	// bo'lish
	result4 := a / b
	fmt.Printf("\na / b ning natijasi = %d\n", result4)
}
