package main

import "time"

func main() {
	// Kerakli funksiyani izohdan chiqarib ishga tushirish mumkin; hozir faqat testSwitch3() chaqirilgan
	//testIf()
	//testIfElse()
	//testSwitch()
	//testSwitch2()
	testSwitch3()
}

// Oddiy bitta shartli tekshiruv (if)
func testIf() {
	i := 7
	if i == 7 {
		println("Yetti") // i 7 ga teng bo'lsa ekranga chiqaradi
	}
}

// Ketma-ket shartlar zanjiri (if / else if / else)
// Shartlar yuqoridan pastga qarab tekshiriladi; birinchi mos kelgan blok bajariladi
func testIfElse() {
	points := 20000
	if points < 6000 {
		println("Silver")
	} else if points < 10000 {
		println("Gold")
	} else {
		// 6000 dan ham, 10000 dan ham katta yoki teng bo'lsa shu blok ishlaydi
		println("Platinum")
	}
}

// Qiymatga asoslangan switch
func testSwitch() {
	// time.Now().Weekday() time.Weekday turini qaytaradi (0 = Yakshanba ... 6 = Shanba)
	// int(...) orqali oddiy butun son (int) turiga o'tkazib olamiz
	weekday := int(time.Now().Weekday())
	switch weekday {
	case 0:
		println("Yakshanba")
	case 1:
		println("Dushanba")
	case 2:
		println("Seshanba")
	case 3:
		println("Chorshanba")
	case 4:
		println("Payshanba")
	case 5:
		println("Juma")
	case 6:
		println("Shanba")
	default:
		// Hech qaysi case mos kelmasa bajariladi
		println("Bunday hafta kuni mavjud emas!")
	}
}

// Shartsiz switch (switch true bilan bir xil)
// Har bir case ichida ixtiyoriy mantiqiy ifoda yozish mumkin
func testSwitch2() {
	greeting := "uz"
	switch {
	case greeting == "uz":
		println("Assalomu alaykum")
	case greeting == "en":
		println("Hello")
	default:
		println("Hozircha bu til qo'llab-quvvatlanmaydi.")
	}
}

// Bir nechta qiymatli case va fallthrough namoyishi
func testSwitch3() {
	userChoise := 5
	switch userChoise {
	case 1:
		println("C#")
	case 2, 3:
		// Vergul bilan bir nechta qiymatni bitta case ga birlashtirish mumkin
		println("Python")
	case 4, 5:
		println("PHP")
		// Go'da case oxirida avtomatik break bo'ladi;
		// fallthrough esa shartni tekshirmasdan to'g'ridan-to'g'ri keyingi (default) blokni ham bajaradi
		fallthrough
	default:
		println("Go")
	}
}
