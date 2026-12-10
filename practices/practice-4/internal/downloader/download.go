package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// downloadFile HTTP javob 200 OK bo'lsa, ma'lumotlarni tmp papkasiga saqlaydi
// va saqlangan fayl yo'lini qaytaradi. Xatolik chiqsa, ochiq resurslarni tozalaydi.
func downloadFile(response *http.Response, task DownloadTask) (string, error) {
	if response.StatusCode != http.StatusOK {
		_ = response.Body.Close()
		return "", fmt.Errorf("%s uchun kutilmagan status kodi: %d", task.FileName, response.StatusCode)
	}

	if err := os.MkdirAll("tmp", 0o755); err != nil {
		_ = response.Body.Close()
		return "", fmt.Errorf("tmp papkasini yaratishda xatolik: %w", err)
	}

	destPath := filepath.Join("tmp", task.FileName)

	out, err := os.Create(destPath)
	if err != nil {
		_ = response.Body.Close()
		return "", fmt.Errorf("Fayl yaratishda xatolik: %w", err)
	}

	if _, err := io.Copy(out, response.Body); err != nil {
		_ = out.Close()
		_ = os.Remove(destPath)
		_ = response.Body.Close()
		return "", fmt.Errorf("Faylga yozishda xatolik: %w", err)
	}

	if err := out.Close(); err != nil {
		_ = response.Body.Close()
		return "", fmt.Errorf("%s faylini yopishda xatolik: %w", task.FileName, err)
	}

	if err := response.Body.Close(); err != nil {
		return "", fmt.Errorf("%s uchun javob oqimini yopishda xatolik: %w", task.FileName, err)
	}

	return destPath, nil
}
