package pointers

func Run() {
	m1()
	m2()
	m3()
	m4()
	m5()
}

func swap(a, b *int) {
	*a, *b = *b, *a
}

func addBonus(score *int, bonus int) {
	*score += bonus
}

func m1() {
	count := 10

	ptr := &count
	println(count)
	println(ptr)
	println(*ptr)
}

func m2() {
	count := 10

	ptr := &count
	println(count)
	println(*ptr)

	*ptr = 25
	println(count)
	println(*ptr)
}

func m3() {
	a := 1
	b := 2

	swap(&a, &b)
	println(a, b)
}

func m4() {
	score := 50

	addBonus(&score, 10)
	println(score)
}

func m5() {
	var p *int
	if p == nil {
		println("p hozir nil")
	}

	val := 70
	p = &val
	println(*p)
}
