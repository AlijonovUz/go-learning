package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Job bitta tekshiriladigan URL vazifasini ifodalaydi.
type Job struct {
	URL string
}

// Result bitta URL bo'yicha HTTP javob yoki xato natijasini saqlaydi.
type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func main() {
	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://go.dev",
		"https://stackoverflow.com",
		"https://example.com",
		"https://not-existing-site-12345.uz",
	}

	// Buferlanmagan kanallar: worker'lar vazifani oladi, natijani esa printResults o'qiydi.
	jobs := make(chan Job)
	results := make(chan Result)
	start := time.Now()

	var waitGroup sync.WaitGroup

	// 8 ta parallel worker goroutine'ni ishga tushiramiz.
	for w := 1; w <= 8; w++ {
		waitGroup.Add(1)
		go func(id int) {
			defer waitGroup.Done()
			worker(id, jobs, results)
		}(w)
	}

	// Vazifalarni alohida goroutine'da yuboramiz, aks holda main jobs'da bloklanib,
	// printResults'ga o'ta olmay qolishi mumkin.
	go func() {
		for _, url := range urls {
			jobs <- Job{url}
		}
		close(jobs) // Barcha vazifalar yuborildi — worker'lardagi range sikli tugaydi.
	}()

	// Barcha worker'lar tugagach results'ni yopamiz, shunda printResults sikldan chiqa oladi.
	go func() {
		waitGroup.Wait()
		close(results)
	}()

	// Kelgan natijalarni real vaqtda konsolga chiqaradi.
	printResults(results)

	duration := time.Since(start)
	fmt.Printf("Ish yakunlandi. Jami sarflangan vaqt: %v soniya\n", duration.Seconds())
}

// worker jobs kanalidan URL olib, HTTP GET so'rov yuboradi va natijani results'ga qaytaradi.
func worker(id int, jobs <-chan Job, results chan<- Result) {
	client := http.Client{
		Timeout: 3 * time.Second,
	}

	for job := range jobs {
		start := time.Now()
		response, err := client.Get(job.URL)

		if err != nil {
			results <- Result{
				URL:      job.URL,
				Duration: time.Since(start),
				Err:      err,
			}
			continue
		}

		statusCode := response.StatusCode
		response.Body.Close() // Tarmoq ulanish resursini bo'shatish uchun body'ni yopamiz.

		results <- Result{
			URL:        job.URL,
			StatusCode: statusCode,
			Duration:   time.Since(start),
		}
	}
}

// printResults results kanali yopilguncha kelgan barcha natijalarni formatlab chop etadi.
func printResults(results <-chan Result) {
	for result := range results {
		if result.Err != nil {
			fmt.Printf("%-35s -> XATO: %v (%v)\n", result.URL, result.Err, result.Duration)
		} else {
			fmt.Printf("%-35s -> %v (%v)\n", result.URL, result.StatusCode, result.Duration)
		}
	}
}
