package logger

import (
	"fmt"
	"os"
	"path/filepath"
)

// LogWriter bitta log qatorini biror manzilga (konsol, fayl va h.k.) yozuvchi interfeys.
type LogWriter interface {
	Write(line string)
}

// FileLogger loglarni ko'rsatilgan katalog va faylga qo'shib yozadi.
// Dir bo'sh bo'lsa "logs", FileName bo'sh bo'lsa "app.log" ishlatiladi.
type FileLogger struct {
	Dir, FileName string
}

// ConsoleLogger loglarni standart chiqishga (konsolga) chop etadi.
type ConsoleLogger struct{}

// Write berilgan log qatorini fayl oxiriga qo'shadi.
// Xatolik yuz bersa, chaqiruvchi tomondagi recover mexanizmi tutib olishi uchun panic chiqaradi.
func (logger *FileLogger) Write(line string) {
	dir := logger.Dir
	if dir == "" {
		dir = "logs"
	}

	name := logger.FileName
	if name == "" {
		name = "app.log"
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}

	destPath := filepath.Join(dir, name)

	file, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		panic(err)
	}

	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			panic(closeErr)
		}
	}()

	if _, err := file.WriteString(line + "\n"); err != nil {
		panic(err)
	}
}

// Write berilgan log qatorini konsolga chiqaradi.
func (logger *ConsoleLogger) Write(line string) {
	fmt.Println(line)
}

// Write bitta log qatorini bir nechta LogWriter implementatsiyasiga yuboradi;
// nil qiymatli writer'lar xavfsiz o'tkazib yuboriladi.
func Write(line string, writes ...LogWriter) {
	for _, write := range writes {
		if write != nil {
			write.Write(line)
		}
	}
}
