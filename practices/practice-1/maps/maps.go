package maps

func Run() {
	m1()
	m2()
	m3()
	m4()
	m5()
}

func m1() {
	countries := make(map[string]string)

	countries["Uzbekistan"] = "Tashkent"
	countries["Kazakhstan"] = "Astana"
	countries["Kyrgyzstan"] = "Bishkek"

	println(countries["Uzbekistan"])
}

func products() map[string]int {
	result := map[string]int{"olma": 12000, "banan": 20000}
	return result
}

func m2() {
	val, ok := products()["banan"]
	println(val, ok)
}

func m3() {
	product := products()

	delete(product, "olma")
	println(len(product))
}

func m4() {
	product := products()
	product["olma"] = 15000
	println(product["olma"])
}

func m5() {
	var m map[string]int

	//m["x"] = 10

	val, ok := m["x"]

	println(val, ok)
}
