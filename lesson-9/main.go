package main

import (
	"fmt"
)

func main() {
	// Navbat (Queue) metodlarini bosqichma-bosqich tekshirish
	testQueue()
}

func testQueue() {
	// 1. Yangi bo'sh navbat yaratish
	queue := NewQueue()
	fmt.Println("Boshlang'ich holatda bo'shmi?", queue.IsEmpty()) // true
	fmt.Println("Boshlang'ich o'lcham:", queue.Size())            // 0

	// 2. Element qo'shish (Enqueue) va tozalash (Clear) ni tekshirish
	queue.Enqueue(100)
	fmt.Println("100 qo'shilgandan keyin o'lcham:", queue.Size()) // 1
	queue.Clear()
	fmt.Println("Clear'dan keyin bo'shmi?", queue.IsEmpty()) // true

	// 3. Ketma-ket (method chaining) element qo'shish
	queue.Enqueue(20).Enqueue(10)
	fmt.Println("Tartiblanishdan oldin:", queue)

	// 4. Navbatdagi elementlarni o'sish tartibida saralash
	queue.SortQueue()
	fmt.Println("SortQueue'dan keyin:", queue)

	// 5. Eng oldingi elementni o'chirmasdan ko'rish (Peek)
	firstPeek, err := queue.Peek()
	if err != nil {
		fmt.Println("Peek xatosi:", err)
	} else {
		fmt.Println("Birinchi element (Peek):", firstPeek) // 10
	}

	// 6. Eng oldingi elementni navbatdan chiqarib olish (Dequeue)
	removed, err := queue.Dequeue()
	if err != nil {
		fmt.Println("Dequeue xatosi:", err)
	} else {
		fmt.Println("Chiqarilgan element (Dequeue):", removed) // 10
	}

	// 7. Dequeue'dan keyin yangi birinchi elementni tekshirish
	afterDequeuePeek, err := queue.Peek()
	if err != nil {
		fmt.Println("Peek xatosi:", err)
	} else {
		fmt.Println("Dequeue'dan keyingi birinchi element:", afterDequeuePeek) // 20
	}

	// 8. Element mavjudligini (Contains) va joriy o'lchamni (Size) tekshirish
	fmt.Println("210 bor-yo'qligi:", queue.Contains(210)) // false
	fmt.Println("20 bor-yo'qligi:", queue.Contains(20))   // true
	fmt.Println("Yakuniy o'lcham:", queue.Size())         // 1
}

// Queue — FIFO (birinchi kirgan birinchi chiqadi) tamoyilida ishlovchi navbat tuzilmasi
type Queue struct {
	data []int // Navbat elementlarini saqlovchi slice
}

// NewQueue — bo'sh Queue yaratib, uning ko'rsatkichini (*Queue) qaytaradi
func NewQueue() *Queue {
	return &Queue{
		data: []int{},
	}
}

// IsEmpty — navbatda element yo'qligini tekshiradi
func (queue *Queue) IsEmpty() bool {
	return len(queue.data) == 0
}

// Peek — eng oldingi (birinchi) elementni o'chirmasdan qaytaradi; bo'sh bo'lsa xato beradi
func (queue *Queue) Peek() (int, error) {
	if queue.IsEmpty() {
		return 0, fmt.Errorf("Queue is empty.")
	}

	return queue.data[0], nil
}

// Enqueue — navbat oxiriga yangi element qo'shadi va zanjirsimon chaqirish uchun *Queue qaytaradi
func (queue *Queue) Enqueue(n int) *Queue {
	queue.data = append(queue.data, n)
	return queue
}

// Dequeue — eng oldingi elementni navbatdan o'chirib, o'zini qaytaradi; bo'sh bo'lsa xato beradi
func (queue *Queue) Dequeue() (int, error) {
	if queue.IsEmpty() {
		return 0, fmt.Errorf("Queue is empty.")
	}

	element := queue.data[0]
	queue.data = queue.data[1:] // Birinchi elementdan keyingi qismini qoldiramiz
	return element, nil
}

// SortQueue — navbatdagi elementlarni o'sish tartibida saralaydi (pointer receiver asl slice'ni o'zgartiradi)
func (queue *Queue) SortQueue() {
	n := len(queue.data)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if queue.data[j] > queue.data[j+1] {
				queue.data[j], queue.data[j+1] = queue.data[j+1], queue.data[j]
			}
		}
	}
}

// Size — navbatdagi joriy elementlar sonini qaytaradi
func (queue *Queue) Size() int {
	return len(queue.data)
}

// Clear — navbat ichidagi barcha elementlarni tozalaydi
func (queue *Queue) Clear() {
	queue.data = []int{}
}

// Contains — berilgan n soni navbatda bor-yo'qligini tekshiradi
func (queue *Queue) Contains(n int) bool {
	for _, v := range queue.data {
		if v == n {
			return true
		}
	}

	return false
}
