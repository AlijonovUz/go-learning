package operators

import (
	"fmt"
	"strconv"
)

func Run() {
	m1()
	m2()
	m3()
	m4()
	m5()
}

func m1() {
	a := 17
	b := 5

	fmt.Printf("a + b = %d\n", a+b)
	fmt.Printf("a - b = %d\n", a-b)
	fmt.Printf("a * b = %d\n", a*b)
	fmt.Printf("a / b = %d\n", a/b)
	fmt.Printf("a %% b = %d\n", a%b)
}

func m2() {
	price := 19.99
	qty := 3

	result := price * float64(qty) // 19.99 * 3.0 = 59.97

	fmt.Printf("\n19.99 * 3 = %d\n", int(result)) // natija int tipida bo'ladi: 59
}

func m3() {
	x := 42
	s := "42"

	strFromInt := strconv.Itoa(x)
	intFromStr, err := strconv.Atoi(s)

	fmt.Printf("strFromInt: %q (%T)\n", strFromInt, strFromInt)
	fmt.Printf("intFromStr: %q (%T), err: %v\n", intFromStr, intFromStr, err)
}

func m4() {
	a := 10
	b := 20

	a, b = b, a

	fmt.Printf("a = %v, b = %v\n", a, b)
}

func m5() {
	c := complex(3, 4)

	fmt.Printf("c = %v\nReal: %v\nImag: %v\n", c, real(c), imag(c))
}
