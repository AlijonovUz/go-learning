package collections

import (
	"fmt"
	"sort"
)

// Run collections modulidagi barcha 5 ta mashqni ketma-ket ishga tushiradi
func Run() {
	m1()
	m2()
	m3()
	m4()
	m5()
}

// m1 qat'iy uzunlikdagi [4]string massiv yaratib, uning uzunligi va oxirgi elementini chiqaradi
func m1() {
	languages := [4]string{"uz", "en", "ru", "ar"}

	fmt.Printf("Uzunligi: %v\nOxirgi til kodi: %v\n", len(languages), languages[len(languages)-1])
}

// m2 massiv qiymat bo'yicha ko'chirilishini ko'rsatadi: copyNum o'zgarsa ham numbers o'zgarmaydi
func m2() {
	numbers := [...]int{10, 20, 30}

	copyNum := numbers
	copyNum[0] = 99

	fmt.Println(numbers, copyNum)
}

// m3 bo'sh (nil) slice'ga append yordamida element qo'shib, yakuniy len va cap qiymatlarini chiqaradi
func m3() {
	var nums []int

	for i := 1; i <= 5; i++ {
		nums = append(nums, i)
	}

	fmt.Printf("Uzunligi: %v\nCap: %v\n", len(nums), cap(nums))
}

// m4 slice'dan [start:end] va [:end] sintaksislari bilan kesmalar (subslice) olib chiqaradi
func m4() {
	nums := []int{1, 2, 3, 4, 5, 6}

	fmt.Printf("Birinchi kesma: %v\nIkkinchi kesma: %v\n", nums[1:4], nums[:3])
}

// m5 sonlar slice'ini o'sish tartibida joyida (in-place) saralaydi
func m5() {
	nums := []int{88, 45, 92, 60, 75}

	sort.Ints(nums)
	fmt.Println(nums)
}
