package main

import (
	"fmt"
	"time"
)

// Sanalarni formatlash uchun doimiy (constant) shablonlar.
// Go'da referent sana har doim "02.01.2006 15:04:05" bo'ladi.
const Date = "02.01.2006"
const DateTime = "02.01.2006 15:04"

// User — foydalanuvchi ma'lumotlarini saqlovchi asosiy struct
type User struct {
	Name       string     // Majburiy maydon (bo'sh qoldirilsa "" bo'ladi)
	Bio, Phone *string    // Ixtiyoriy maydonlar: pointer (*) bo'lgani uchun qiymat berilmasa nil bo'ladi
	Age        int        // Yosh
	Experience Experience // Ichki (nested) struct — ish tajribasi
}

// Experience — ish tajribasi ma'lumotlari uchun struct
type Experience struct {
	Name      string     // Ish joyi nomi
	Position  string     // Lavozimi
	StartDate time.Time  // Ish boshlagan sana (majburiy)
	EndDate   *time.Time // Tugatgan sana (ixtiyoriy: hozir ham ishlayotgan bo'lsa nil qoladi)
}

// stringOrDefault — *string ko'rsatkichni tekshiradi:
// agar nil bo'lsa fallback (standart matn) qaytaradi, aks holda haqiqiy qiymatini (*ptr) ochib beradi.
func stringOrDefault(ptr *string, fallback string) string {
	if ptr == nil {
		return fallback
	}
	return *ptr
}

// dateOrDefault — *time.Time ko'rsatkichni tekshiradi:
// agar nil yoki bo'sh (IsZero) bo'lsa fallback qaytaradi, aks holda berilgan shablonda formatlaydi.
func dateOrDefault(ptr *time.Time, layout string, fallback string) string {
	if ptr == nil || ptr.IsZero() {
		return fallback
	}
	return ptr.Format(layout)
}

func main() {
	// time.Date orqali aniq sana yaratish (yil, oy, kun, soat, daqiqa, soniya, nanosoniya, vaqt mintaqasi)
	startDate := time.Date(2025, time.November, 3, 0, 0, 0, 0, time.UTC)
	// endDate := time.Date(2026, time.September, 3, 0, 0, 0, 0, time.UTC)

	// Ixtiyoriy maydonlarni (Bio, Phone, EndDate) tashlab ketish uchun
	// maydon nomlari (Field: value) bilan struct yaratamiz.
	user := User{
		Name: "Ali",
		Age:  19,
		Experience: Experience{
			Name:      "Najot Ta'lim",
			Position:  "Backend Mentor",
			StartDate: startDate,
			// EndDate berilmagani uchun avtomatik nil bo'ladi;
			// agar tugagan sana bo'lsa, manzili beriladi: EndDate: &endDate
		},
	}

	// nil bo'lishi mumkin bo'lgan maydonlarni xavfsiz o'qish
	bio := stringOrDefault(user.Bio, "Mavjud emas")
	phone := stringOrDefault(user.Phone, "Mavjud emas")
	endDate := dateOrDefault(user.Experience.EndDate, Date, "Hozirgacha")

	fmt.Println(bio, phone, endDate)
}
