package main

import (
	"context"
	"fmt"
	"os"
	"sync"
)

// LogWriter — log yozuvchi barcha obyektlar amalga oshirishi kerak bo'lgan interfeys.
type LogWriter interface {
	Write(line string)
}

// User — qayta ishlanadigan foydalanuvchi ma'lumotlari.
type User struct {
	Name string
	Age  int
}

// FileLogger — satrlarni matnli faylga yozuvchi logger.
type FileLogger struct {
	FileName string
}

// ConsoleLogger — satrlarni terminalga (konsolga) chiqaruvchi logger.
type ConsoleLogger struct{}

// Write faylni ochadi (bo'lmasa yaratadi), oxiriga qo'shib yozadi va yopadi.
func (logger *FileLogger) Write(line string) {
	file, err := os.OpenFile(logger.FileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		// Faylni ochib bo'lmasa panic chiqariladi (worker ichidagi recover ushlashi uchun).
		panic(err)
	}

	// Funksiya qaysi holatda tugashidan qat'i nazar faylni yopamiz.
	defer func() {
		if deferErr := file.Close(); deferErr != nil {
			panic(deferErr)
		}
	}()

	// Har bir yozuvni yangi qator (\n) bilan faylga qo'shamiz.
	if _, writeErr := file.WriteString(line + "\n"); writeErr != nil {
		panic(writeErr)
	}
}

// Write matnni konsolga chop etadi.
func (console *ConsoleLogger) Write(line string) {
	fmt.Println(line)
}

// alert berilgan barcha LogWriter'larga bir xil matnni yuboradi.
func alert(text string, writes ...LogWriter) {
	for _, write := range writes {
		write.Write(text)
	}
}

// checkUser foydalanuvchini tekshiradi va kontekst bekor qilinganini nazorat qiladi.
func checkUser(ctx context.Context, job User) error {
	// Agar boshqa gorutina allaqachon cancel() qilgan bo'lsa, ortiqcha tekshiruv qilmaymiz.
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// Biznes qoidasi: foydalanuvchi kamida 18 yoshda bo'lishi kerak.
	if job.Age < 18 {
		return fmt.Errorf("%s voyaga yetmagan (%d)", job.Name, job.Age)
	}

	return nil
}

func main() {
	// Kiruvchi vazifalar (foydalanuvchilar) ro'yxati.
	users := []User{
		{Name: "Ali", Age: 19},
		{Name: "Vali", Age: 20},
		{Name: "", Age: 25}, // Ataylab bo'sh ism — panic holatini sinash uchun
		{Name: "Bobur", Age: 18},
		{Name: "Sobir", Age: 15}, // Voyaga yetmagan — error holatini sinash uchun
		{Name: "Qobil", Age: 17},
	}

	// jobs — kiruvchi vazifalar kanali; results — tayyor natijalar uchun buferli kanal.
	jobs := make(chan User)
	results := make(chan string, len(users))
	var waitGroup sync.WaitGroup

	// Umumiy bekor qilish (cancellation) signali uchun context yaratamiz.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // main tugaganda resurs oqmasligi uchun kafolat.

	// 2 ta parallel worker gorutinasini ishga tushiramiz.
	for w := 1; w <= 2; w++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done() // worker tugagach WaitGroup hisoblagichini 1 taga kamaytiradi.
			worker(ctx, cancel, jobs, results)
		}()
	}

	// Producer gorutina: users slice'idagi elementlarni jobs kanaliga yuboradi.
	go func() {
		defer close(jobs) // Barcha vazifa yuborilgach yoki bekor qilingach kanalni yopamiz.
		for _, user := range users {
			select {
			case <-ctx.Done():
				// Kontekst bekor qilinsa, yangi job yubormasdan chiqamiz.
				return
			case jobs <- user:
			}
		}
	}()

	// Barcha workerlar ishni tugatgach, results kanalini yopamiz (aks holda range abadiy kutadi).
	go func() {
		waitGroup.Wait()
		close(results)
	}()

	// Tayyor natijalarni o'qib, konsol va faylga yozamiz.
	printResult(results)
	fmt.Println("Ish yakunlandi. Ma'lumotlar faylga yozildi.")
}

// worker jobs kanalidan vazifa olib, tekshiradi va natijani results kanaliga yuboradi.
func worker(ctx context.Context, cancel context.CancelFunc, jobs <-chan User, results chan<- string) {
	// Gorutina ichidagi kutilmagan panic'ni ushlab, butun dastur yiqilishining oldini olamiz.
	defer func() {
		if r := recover(); r != nil {
			alert(fmt.Sprintf("PANIC USHLANDI: %v", r), &ConsoleLogger{})
			cancel() // Boshqa worker va producer'larga to'xtash signalini yuboramiz.
		}
	}()

	for {
		select {
		case <-ctx.Done():
			// Bekor qilish signali kelsa, worker darhol to'xtaydi.
			return
		case job, ok := <-jobs:
			if !ok {
				// jobs kanali yopilgan va bo'sh bo'lsa, ish tugagan — chiqamiz.
				return
			}

			// Ism bo'sh kelsa, panic chiqaramiz (qaysi ma'lumot ekanini %+v bilan ko'rsatib).
			if job.Name == "" {
				panic(fmt.Sprintf("user ismi bo'sh keldi, ma'lumot: %+v", job))
			}

			// Foydalanuvchini tekshiramiz; xato chiqsa loglab, kontekstni bekor qilamiz.
			if err := checkUser(ctx, job); err != nil {
				alert("XATO: "+err.Error(), &ConsoleLogger{})
				cancel()
				return
			}

			// Yaroqli foydalanuvchi natijasini formatlaymiz.
			user := fmt.Sprintf("User: %s (%d)", job.Name, job.Age)

			// Natijani results kanaliga yuborishda ham kontekst bekor qilinishini tekshiramiz.
			select {
			case <-ctx.Done():
				return
			case results <- user:
			}
		}
	}
}

// printResult results kanali yopilgunicha kelgan barcha natijalarni konsol va faylga yozadi.
func printResult(results <-chan string) {
	for result := range results {
		alert(result, &ConsoleLogger{}, &FileLogger{FileName: "app.log"})
	}
}
