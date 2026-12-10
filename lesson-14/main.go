package main

import (
	"fmt"
	"time"
)

// Calculation kirish soni (number) va hisoblangan Fibonachchi qiymatini (result) saqlaydi.
type Calculation struct {
	number, result int
}

func main() {
	jobsCount := 40

	// Vazifalar soni oldindan aniq bo'lgani uchun buferlangan kanallardan foydalanamiz:
	// barcha 40 ta vazifa bloklanmasdan jobs'ga sig'adi, natijalar ham results'da kutib turadi.
	jobs := make(chan Calculation, jobsCount)
	results := make(chan Calculation, jobsCount)
	start := time.Now()

	// 8 ta parallel worker goroutine ishga tushiriladi; ular jobs yopilguncha (close(jobs)) ishlaydi.
	for w := 1; w <= 8; w++ {
		go jobWorker(w, jobs, results)
	}

	// Barcha vazifalarni navbatga qo'yamiz va yuborish tugagach kanalni yopamiz.
	for j := 1; j <= jobsCount; j++ {
		calculation := Calculation{j, 0}
		jobs <- calculation
	}
	close(jobs)

	// Aniq jobsCount ta natijani o'qiymiz — shu sababli bu holatda sync.WaitGroup shart bo'lmadi.
	for i := 1; i <= jobsCount; i++ {
		result := <-results
		fmt.Printf("Fib(%d)=%d\n", result.number, result.result)
	}
	close(results)

	duration := time.Since(start)
	fmt.Printf("Ish yakunlandi. Sarflangan vaqt: %v soniya\n", duration.Seconds())
}

// worker jobs kanalidan navbatdagi vazifani olib, natijani hisoblaydi va results'ga yuboradi.
func jobWorker(id int, jobs <-chan Calculation, results chan<- Calculation) {
	for job := range jobs {
		fmt.Printf("#%d - ishchi %d - ishini boshladi.\n", id, job.number)
		job.result = calculate(job.number)
		results <- job
		fmt.Printf("#%d - ishchi %d - ishini yakunladi.\n", id, job.number)
	}
}

// calculate rekursiv usulda n-Fibonachchi sonini hisoblaydi (CPU yuklamasi uchun qulay misol).
func calculate(n int) int {
	if n <= 1 {
		return n
	}

	return calculate(n-1) + calculate(n-2)
}
