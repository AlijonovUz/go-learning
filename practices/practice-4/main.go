package main

import (
	"context"
	"net/http"
	"time"

	"practice/internal/downloader"
)

// main yuklanadigan fayllar ro'yxatini tayyorlaydi, HTTP mijoz va timeout
// kontekstini sozlaydi hamda worker pool orqali fayllarni parallel yuklaydi.
func main() {
	urls := []downloader.DownloadTask{
		{
			URL:      "https://picsum.photos/id/1015/800/600",
			FileName: "mountain.jpg",
		},
		{
			URL:      "https://picsum.photos/id/1025/800/600",
			FileName: "dog.jpg",
		},
		{
			URL:      "https://picsum.photos/id/1043/800/600",
			FileName: "nature.jpg",
		},
		{
			URL:      "https://httpstat.us/404",
			FileName: "missing.jpg",
		},
	}

	// Har bir HTTP so'rov uchun alohida kutish chegarasi.
	client := http.Client{
		Timeout: 3 * time.Second,
	}

	// Umumiy jarayon va so'rov kontekstini vaqt bo'yicha cheklash.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	downloader.Run(ctx, cancel, &client, urls, 4)
}
