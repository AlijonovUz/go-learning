package main

import "fmt"

// Filter berilgan shartga (predicate) mos keladigan elementlarni ajratib,
// yangi []T slice qaytaradi. Kirish va chiqish tipi bir xil (T).
func Filter[T any](items []T, predicate func(T) bool) []T {
	var result []T
	for _, item := range items {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// Map har bir T elementni transform funksiyasi yordamida R tipiga o'tkazib,
// yangi []R slice hosil qiladi. T va R bir xil yoki har xil tip bo'lishi mumkin.
func Map[T any, R any](items []T, transform func(T) R) []R {
	var result []R
	for _, item := range items {
		result = append(result, transform(item))
	}
	return result
}

// User filtr va transformatsiya misollarida ishlatiladigan namuna struktura.
type User struct {
	Name string
	Age  int
}

func main() {
	users := []User{
		{Name: "Ali", Age: 17},
		{Name: "Vali", Age: 18},
		{Name: "Bobur", Age: 22},
		{Name: "Sardor", Age: 15},
	}

	// 1-bosqich (Filter): faqat yoshi 18 va undan katta foydalanuvchilarni olamiz ([]User -> []User).
	adults := Filter(users, func(user User) bool {
		return user.Age >= 18
	})

	// 2-bosqich (Map): saralangan foydalanuvchilardan faqat ismlarni ajratamiz ([]User -> []string).
	adultNames := Map(adults, func(user User) string {
		return user.Name
	})

	// Ichma-ich chaqiruv: avval juft sonlar filtrlanadi ([]int -> []int),
	// keyin har biri kvadratga ko'paytiriladi ([]int -> []int).
	evenSquares := Map(
		Filter([]int{1, 2, 3, 4, 5, 6}, func(i int) bool {
			return i%2 == 0
		}),
		func(n int) int {
			return n * n
		},
	)

	fmt.Println("Voyaga yetganlar:", adultNames)
	fmt.Println("Juft sonlar kvadratlari:", evenSquares)
}