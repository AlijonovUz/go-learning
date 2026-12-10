package downloader

import (
	"context"
	"net/http"
	"sync"
)

// DownloadTask bitta yuklab olinadigan fayl manzili va saqlanadigan nomini ifodalaydi.
type DownloadTask struct {
	URL, FileName string
}

// Run vazifalarni worker pool'ga tarqatadi, kontekst bekor qilinganda
// yangi vazifa yuborishni to'xtatadi va barcha worker'lar tugagach results kanalini yopadi.
func Run(ctx context.Context, cancel context.CancelFunc, client *http.Client, urls []DownloadTask, workers int) {
	tasks := make(chan DownloadTask)
	results := make(chan string, len(urls))

	var waitGroup sync.WaitGroup

	if workers < 1 {
		workers = 1
	}

	for w := 1; w <= workers; w++ {
		waitGroup.Add(1)
		go func(id int) {
			defer waitGroup.Done()
			worker(id, ctx, client, tasks, results)
		}(w)
	}

	go func() {
		defer close(tasks)
		for _, url := range urls {
			select {
			case <-ctx.Done():
				return
			case tasks <- url:
			}
		}
	}()

	go func() {
		waitGroup.Wait()
		close(results)
	}()

	printResult(results, cancel)
}
