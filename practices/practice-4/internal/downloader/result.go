package downloader

import (
	"context"
	"fmt"
	"practice/internal/logger"
)

// printResult natijalar kanalini o'qib, loglarni konsol va faylga yozadi.
// Kutilmagan panic yuz bersa, uni tutib oladi, loglaydi va kontekstni bekor qiladi.
func printResult(results <-chan string, cancel context.CancelFunc) {
	defer func() {
		if err := recover(); err != nil {
			logger.Write(fmt.Sprintf("Xatolik (panic): %v", err), &logger.ConsoleLogger{}, &logger.FileLogger{})
			if cancel != nil {
				cancel()
			}
		}
	}()

	for result := range results {
		logger.Write(result, &logger.ConsoleLogger{}, &logger.FileLogger{})
	}
}
