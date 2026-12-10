// asosiy turlar (basic types)
package main

import "fmt"

func types() {
	// 1. INTEGER (Butun sonlar)
	// uint8: faqat musbat butun sonlar (0 dan 255 gacha)
	var X uint8 = 225
	fmt.Println(X+1, X) // 226 225

	// int16: manfiy va musbat butun sonlar (-32768 dan 32767 gacha)
	var Y int16 = 32765
	fmt.Println(Y - 2) // 32763

	// 2. FLOAT (O'nli kasr sonlar)
	// := orqali e'lon qilinganda Go kasr sonlarga standart float64 turini beradi
	a := 20.45
	b := 34.89
	c := b - a
	fmt.Printf("Natija: %f\n", c)      // %f - o'nli kasr ko'rinishida chiqaradi
	fmt.Printf("c ning turi: %T\n", c) // %T - o'zgaruvchining turini (float64) ko'rsatadi

	// 3. COMPLEX (Kompleks sonlar: haqiqiy + mavhum qism)
	// complex128: haqiqiy va mavhum qismlari float64 dan iborat (standart kompleks tur)
	var d complex128 = complex(6, 2) // 6 + 2i
	// complex64: haqiqiy va mavhum qismlari float32 dan iborat
	var e complex64 = complex(9, 2) // 9 + 2i

	fmt.Println(d) // (6+2i)
	fmt.Println(e) // (9+2i)
	fmt.Printf("d ning turi: %T va e ning turi: %T\n", d, e)
	fmt.Printf("d ning haqiqiy qismi: %v, mavhum qismi: %v\n", real(d), imag(d)) // 6 va 2

	// 4. BOOLEAN (Mantiqiy tur: true yoki false)
	// Go'da satrlarni taqqoslashda katta-kichik harflar farqlanadi (case-sensitive)
	str1 := "VirtualDars"
	str2 := "virtualDars"
	str3 := "virtualdars"

	result1 := str1 == str2 // false ('V' != 'v')
	result2 := str1 == str3 // false
	fmt.Println(result1)
	fmt.Println(result2)
	fmt.Printf("result1 ning turi: %T va result2 ning turi: %T\n", result1, result2) // bool

	// 5. STRING (Matnlar) va CONST (O'zgarmas qiymatlar)
	str := "VirtualDars"
	fmt.Printf("str matnning uzunligi: %d\n", len(str)) // len() - baytlar sonini qaytaradi (11)
	fmt.Printf("Matn: %s\n", str)                       // %s - matn ko'rinishida chiqaradi
	fmt.Printf("str ning turi: %T\n", str)              // string

	// const: qiymatini keyinchalik o'zgartirib bo'lmaydigan o'zgarmas (konstanta)
	const PI = 3.14
}
