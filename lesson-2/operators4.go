package main

import "fmt"

func operators4() {
	// Ikkilik tizimdagi qiymatlari:
	// a = 10 -> 1010
	// b = 13 -> 1101
	a := 10
	b := 13

	// Bitwise AND (&): ikkala sonda ham 1 bo'lgan bitlarni qoldiradi (1010 & 1101 = 1000 -> 8)
	result1 := a & b
	fmt.Printf("a & b ning natijasi = %d\n", result1)

	// Bitwise OR (|): kamida bittasida 1 bo'lgan bitlarni birlashtiradi (1010 | 1101 = 1111 -> 15)
	result2 := a | b
	fmt.Printf("a | b ning natijasi = %d\n", result2)

	// Bitwise XOR (^): bitlar har xil bo'lsa 1, bir xil bo'lsa 0 qaytaradi (1010 ^ 1101 = 0111 -> 7)
	result3 := a ^ b
	fmt.Printf("a ^ b ning natijasi = %d\n", result3)

	// Left Shift (<<): a ning bitlarini b marta chapga suradi (10 * 2^13 = 81920)
	result4 := a << b
	fmt.Printf("a << b ning natijasi = %d\n", result4)

	// Right Shift (>>): a ning bitlarini b marta o'ngga suradi (10 / 2^13 = 0)
	result5 := a >> b
	fmt.Printf("a >> b ning natijasi = %d\n", result5)

	// Bit Clear / AND NOT (&^): b da 1 turgan pozitsiyalarni a da 0 ga tushiradi (1010 &^ 1101 = 0010 -> 2)
	result6 := a &^ b
	fmt.Printf("a &^ b ning natijasi = %d\n", result6)

	// iota 0 dan boshlab har qatorda 1 ga oshadi va har bir ruxsatga alohida bit ajratadi
	const (
		Read   = 1 << iota // 1 << 0 = 0001 (1)
		Write  = 1 << iota // 1 << 1 = 0010 (2)
		Edit   = 1 << iota // 1 << 2 = 0100 (4)
		Delete = 1 << iota // 1 << 3 = 1000 (8)
	)

	// Foydalanuvchiga Read, Edit va Delete ruxsatlarini bitwise OR (|) orqali biriktiramiz
	// Natija: 0001 | 0100 | 1000 = 1101 (13)
	userRole := Read | Edit | Delete

	// Bitwise AND (&) bilan ruxsat borligini tekshiramiz: natija 0 dan farqli bo'lsa, ruxsat bor
	if userRole&Read != 0 {
		fmt.Println("O'qish mumkin.")
	}

	if userRole&Edit != 0 {
		fmt.Println("O'zgartirish mumkin.")
	}

	// Mavjud ruxsatlarga Write (0010) ni qo'shamiz: 1101 | 0010 = 1111
	userRole = userRole | Write
	fmt.Printf("Yangi qiymat (ikkilik): %04b\n", userRole) // 1111

	// Edit (0100) ruxsatini olib tashlaymiz: 1111 &^ 0100 = 1011
	userRole = userRole &^ Edit
	fmt.Printf("Edit olingandan keyin: %04b\n", userRole) // 1011
}
