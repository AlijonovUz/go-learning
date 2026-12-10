// Mavzu: Massivlar (Arrays) va Dilimlar / Kesmalar (Slices)
package main

import (
	"fmt"
	"sort"
)

func main() {
	// Kerakli funksiyani izohdan chiqarib ishga tushirish mumkin; hozir lastTest() chaqirilgan
	//testArrays()
	//testArrays2()
	//testArrays3()
	//testArrays4()
	//testArrays5()
	//testArrays6()

	//testSlices()
	//testSlices2()
	//testSlices3()

	lastTest()
}

// Qat'iy uzunlikli massivni e'lon qilish va indekslar bo'yicha qiymat berish
func testArrays() {
	var myArray [3]int // 3 ta int elementdan iborat array (boshlang'ich qiymatlari: [0 0 0])

	myArray[0] = 1
	myArray[1] = 2
	myArray[2] = 3

	fmt.Println(myArray)    // [1 2 3] - fmt.Println butun massivni chop eta oladi
	fmt.Println(myArray[1]) // 2 - 1-indeksdagi element
	fmt.Println(myArray[2]) // 3 - 2-indeksdagi element
}

// Arrayni e'lon qilish va qiymatlarini bir qatorda berish
func testArrays2() {
	myArray := [3]int{1, 2, 3}
	fmt.Println(myArray) // [1 2 3]
}

// [...] uzunlikni kompilyatorga sanashni topshiradi; natijada baribir [6]int array hosil bo'ladi
func testArrays3() {
	myArray := [...]int{1, 2, 3, 4, 5, 6}
	myArray2 := [6]int{1, 2, 3, 4, 5, 6}
	fmt.Println(myArray == myArray2) // true - tiplari ([6]int) va elementlari bir xil
}

// Ikki o'lchamli massiv (2 qator, 2 ustun)
func testArrays4() {
	myArray := [2][2]string{{"Go", "Python"}, {"C#", "PHP"}}
	// 0-qator ({"Go", "Python"}) ichidagi 1-indeksdagi element -> "Python"
	fmt.Println(myArray[0][1])
}

// Array qiymat (value) bo'yicha nusxalanadi: newArray o'zgarsa, asl array o'zgarmaydi
func testArrays5() {
	array := [3]int{1, 2, 3}

	newArray := array // Butun massiv nusxalanadi
	fmt.Println(array)
	fmt.Println(newArray)

	newArray[2] = 4       // Faqat newArray ning 2-indeksi o'zgaradi
	fmt.Println(array)    // [1 2 3]
	fmt.Println(newArray) // [1 2 4]
}

// Array manzili (&array) orqali ishlash: asl array bevosita o'zgaradi
func testArrays6() {
	array := [3]int{1, 2, 3}

	newArray := &array // newArray ning tipi *[3]int (massivga ko'rsatkich)
	fmt.Println(array)
	fmt.Println(*newArray)

	// Go'da ko'rsatkich orqali elementga murojaat qilganda (*newArray)[2] o'rniga newArray[2] deb yozish qulay
	newArray[2] = 4
	fmt.Println(array)     // [1 2 4] - asl massiv ham o'zgardi
	fmt.Println(*newArray) // [1 2 4]
}

// Slice - dinamik o'lchamli tuzilma; append yangi element qo'shadi va yangilangan slice qaytaradi
func testSlices() {
	mySlices := []int{1, 2, 3, 4}

	mySlices = append(mySlices, 5) // Natijani o'zgaruvchiga qayta biriktirish shart

	fmt.Println(len(mySlices)) // 5 - slice uzunligi
}

// Massivdan slice kesib olish [1:3] -> 1- va 2-indekslarni oladi (3-indeks kirmaydi)
func testSlices2() {
	myArray := [5]string{"Go", "Python", "C#", "PHP", "Java"}

	mySlices := myArray[1:3] // ["Python" "C#"]
	fmt.Println(mySlices)
}

// sort.Ints slice elementlarini o'sish tartibida joyida (in-place) saralaydi
func testSlices3() {
	mySlices := []int{4, 2, 5, 3, 1}

	sort.Ints(mySlices)
	fmt.Println(mySlices) // [1 2 3 4 5]
}

// []any (bo'sh interfeys slice'i) orqali bir slice ichida har xil turdagi qiymatlarni saqlash
func lastTest() {
	myArray := []any{1, "Go", true}
	fmt.Println(myArray) // [1 Go true]
}
