package main

import "time"

// 1 - misol
//func main() {
//	// string tipidagi bufersiz kanal
//	channel := make(chan string)
//
//	// Kanalga 4 ta satr ketma-ket yuboriladi
//	go func() {
//		channel <- "Go"
//		channel <- "Python"
//		channel <- "C#"
//		channel <- "PHP"
//	}()
//
//	// Kanaldan qiymatlar o'qib olinadi
//	println(<-channel)
//	println(<-channel)
//	println(<-channel)
//	println(<-channel)
//}

// 2 - misol
//func main() {
//	// int tipidagi bufersiz kanal
//	channel := make(chan int)
//	go getRandomNumber(channel)
//
//	// Kanal yopilmaguncha kelgan sonlarni o'qib chiqaradi
//	for number := range channel {
//		println(number)
//	}
//}
//
//func getRandomNumber(channel chan int) {
//	rand.Seed(time.Now().UnixNano())
//	for i := 1; i <= 3; i++ {
//		number := rand.Intn(1000)
//		time.Sleep(1 * time.Second)
//		channel <- number
//	}
//	// Yozish tugagach range sikli deadlock bo'lmasligi uchun kanalni yopamiz
//	close(channel)
//}

// 3 - misol
//func main() {
//	channel1 := make(chan string)
//	channel2 := make(chan string)
//
//	// Har 100 millisoniyada "Tez" qiymatini channel1 ga yuboradi
//	go func() {
//		for {
//			channel1 <- "Tez"
//			time.Sleep(time.Millisecond * 100)
//		}
//	}()
//
//	// Har 2 soniyada "Sekin" qiymatini channel2 ga yuboradi
//	go func() {
//		for {
//			channel2 <- "Sekin"
//			time.Sleep(time.Second * 2)
//		}
//	}()
//
//	// Ikkala kanaldan navbatma-navbat ma'lumot o'qiladi (channel2 ritmni sekinlashtiradi)
//	for {
//		println(<-channel1)
//		println(<-channel2)
//	}
//}

// 4 - misol
func main() {
	// Kiruvchi vazifalar va tayyor natijalar kanallari
	tasks := make(chan string)
	results := make(chan string)

	// Vazifalarni yuboradi va tugagach tasks kanalini yopadi
	go func() {
		tasks <- "auth tekshirish"
		tasks <- "log yozish"
		tasks <- "hisobot tayyorlash"
		close(tasks)
	}()

	// Vazifalarni olib, bajarilgan natijani results ga yuboradi va oxirida yopadi
	go func() {
		for task := range tasks {
			result := "Bajarildi: " + task
			time.Sleep(time.Second * 1)
			results <- result
		}
		close(results)
	}()

	// results yopilguncha barcha natijalarni ekranga chiqaradi
	for result := range results {
		println(result)
	}
}
