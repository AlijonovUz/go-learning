package downloader

import (
	"context"
	"fmt"
	"net/http"
)

// worker vazifalar kanalidan bittadan DownloadTask olib, HTTP so'rov orqali
// faylni yuklaydi va natija yoki xato xabarini results kanaliga yuboradi.
func worker(id int, ctx context.Context, client *http.Client, tasks <-chan DownloadTask, results chan<- string) {
	for task := range tasks {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, task.URL, nil)
		if err != nil {
			results <- fmt.Sprintf("[worker %d] %s so‘rov yaratishda xatolik: %v", id, task.URL, err)
			continue
		}

		response, err := client.Do(request)
		if err != nil {
			results <- fmt.Sprintf("[worker %d] %s yuklanmadi: %v", id, task.URL, err)
			continue
		}

		savedPath, err := downloadFile(response, task)
		if err != nil {
			results <- fmt.Sprintf("[worker %d] %s xatolik: %v", id, task.URL, err)
			continue
		}

		results <- fmt.Sprintf("[worker %d] %s -> %s yuklandi", id, task.URL, savedPath)
	}
}
