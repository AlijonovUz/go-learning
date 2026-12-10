package main

import (
	"encoding/json" // JSON formatiga o‘tkazish (Marshal) va qayta o‘qish (Unmarshal) uchun
	"fmt"           // Formatlangan matn yasash va konsolga chiqarish uchun
	"os"            // Fayllar bilan ishlash (o‘qish, yozish, ochish/yopish) uchun
)

// User foydalanuvchi ma'lumotlarini saqlovchi struct.
// `json:"..."` teglari JSON kalit nomlarini belgilaydi.
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// Filter istalgan tipdagi (`T`) slaysdan berilgan shart (`predicate`) bajariladigan elementlarni ajratib oladi.
func Filter[T any](items []T, predicate func(T) bool) []T {
	// Natija uchun bo‘sh, lekin kerakli sig‘im (`len(items)`) bilan slays yaratamiz
	result := make([]T, 0, len(items))
	for _, item := range items {
		if predicate(item) { // Shart true qaytarsa, elementni yangi slaysga qo‘shamiz
			result = append(result, item)
		}
	}

	return result
}

// Map `T` tipidagi elementlarni `transform` funksiyasi yordamida `R` tipidagi yangi slaysga o‘giradi.
func Map[T any, R any](items []T, transform func(T) R) []R {
	result := make([]R, 0, len(items))
	for _, item := range items {
		result = append(result, transform(item))
	}

	return result
}

// writeJson istalgan tipdagi slaysni chiroyli formatlangan JSON ko‘rinishida faylga yozadi.
func writeJson[T any](filename string, items []T) string {
	// Struct slaysini bo‘sh joy ("") va 2 ta probel ("  ") bilan JSON baytlarga aylantiramiz
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		panic(err)
	}

	// Fayl bo‘lmasa yaratadi, bor bo‘lsa ustidan yangi ma'lumot yozadi (ruxsat: 0644)
	if writeErr := os.WriteFile(filename, data, 0644); writeErr != nil {
		panic(writeErr)
	}

	return "Faylga ma'lumot yozildi."
}

// write matnni faylning eng oxiriga (`O_APPEND`) yangi qator sifatida qo‘shib boradi.
func write(filename string, content string) string {
	// O_CREATE: yo‘q bo‘lsa yaratadi
	// O_WRONLY: faqat yozish uchun ochadi
	// O_APPEND: kursorni fayl oxiriga qo‘yadi
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}

	// Funksiya tugashidan oldin faylni albatta yopamiz va yopishdagi xatoni tekshiramiz
	defer func() {
		if deferErr := file.Close(); deferErr != nil {
			panic(deferErr)
		}
	}()

	// Matn oxiriga `\n` qo‘shib faylga yozamiz
	if _, writeErr := file.WriteString(content + "\n"); writeErr != nil {
		panic(writeErr)
	}

	return "Faylga ma'lumot yozildi."
}

// read fayldagi barcha baytlarni o‘qib, `string` ko‘rinishida qaytaradi.
func read(filename string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	return string(data)
}

func main() {
	// Boshlang‘ich foydalanuvchilar ro‘yxati
	results := []User{
		{Name: "Ali", Age: 19},
		{Name: "Vali", Age: 20},
		{Name: "Bobur", Age: 18},
		{Name: "Sobir", Age: 15},
	}
	writeJson("result.json", results)

	// Yangi foydalanuvchi qo‘shib, `result.json` ni yangilaymiz
	newUser := User{
		Name: "Qobil",
		Age:  17,
	}
	results = append(results, newUser)
	writeJson("result.json", results)

	// Fayldan JSON matnni o‘qib, `[]User` slaysiga qaytaramiz (Unmarshal)
	result := read("result.json")

	var users []User
	if err := json.Unmarshal([]byte(result), &users); err != nil {
		panic(err)
	}

	// Yoshi 18 va undan katta foydalanuvchilarni ajratib olamiz
	adults := Filter(users, func(user User) bool {
		return user.Age >= 18
	})

	// Filtrlangan `User` lardan log satrlari (`[]string`) tayyorlaymiz
	logs := Map(adults, func(user User) string {
		return fmt.Sprintf("User: %s (%d)", user.Name, user.Age)
	})

	// Har bir log satrini `app.log` fayliga qo‘shib yozamiz
	for _, log := range logs {
		write("app.log", log)
	}

	// Yakuniy log fayl mazmunini ekranga chiqaramiz
	fmt.Println(read("app.log"))
}
