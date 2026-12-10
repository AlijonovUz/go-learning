package flow

func Run() {
	m1()
	m2()
	m3()
	m4()
	m5()
}

func m1() {
	temp := 30

	if temp < 0 {
		println("Sovuq")
	} else if temp <= 25 {
		println("Mo'tadil")
	} else {
		println("Issiq")
	}
}

func m2() {
	n := 3

	if n%2 == 0 {
		println("Bu son juft")
	} else {
		println("Bu son toq")
	}
}

func m3() {
	role := "admin"

	switch role {
	case "admin":
		println("To'liq ruxsat")
	case "moderator":
		println("Tahrirlash")
	case "user":
		println("Faqat o'qish")
	default:
		println("Noma'lum rol")
	}
}

func m4() {
	balance := 10

	switch {
	case balance < 0:
		println("Qarz")
	case balance > 0:
		println("Mablag' bor")
	default:
		println("Bo'sh")
	}
}

func m5() {
	language := "en"

	switch language {
	case "uz", "UZ":
		println("Salom")
	case "en", "EN":
		println("Hi")
	default:
		println("Til topilmadi!")
	}
}
