// Mavzu: Xaritalar (Maps) — kalit-qiymat (key-value) juftliklari
package main

func main() {
	// Map literal: kaliti string, qiymati int bo'lgan map yaratish va boshlang'ich qiymatlar berish
	status := map[string]int{
		"ok":           200,
		"bad_request":  400,
		"not_found":    404,
		"server_error": 500,
	}

	// Kalit bo'yicha qiymatni o'qish -> 200
	println(status["ok"])

	// delete() funksiyasi orqali map dan "ok" kaliti va uning qiymatini o'chirish
	delete(status, "ok")

	// "comma ok" idiomi: kalit map ichida haqiqatan bor-yo'qligini tekshirish
	// Kalit o'chirilgani sababli val = 0 (int ning nol qiymati), ok = false qaytadi
	val, ok := status["ok"]
	println(val, ok) // 0 false

	// len() funksiyasi map ichida qolgan kalit-qiymat juftliklari sonini qaytaradi -> 3
	println(len(status))
}
