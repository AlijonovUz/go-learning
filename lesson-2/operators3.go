package main

// operators3 taqqoslash (!=, <=) va mantiqiy (&&, ||, !) operatorlarni namoyish etadi.
func operators3() {
	var a int = 100
	var b int = 20

	// Mantiqiy "VA" (&&): ikkala shart ham true bo'lsa kiradi.
	// a != b (true) && a <= b (false) -> natija false, blok ishlamaydi.
	if a != b && a <= b {
		println(true)
	}

	// Mantiqiy "YOKI" (||): kamida bitta shart true bo'lsa kiradi.
	// a != b (true) || a <= b (false) -> natija true, blok ishlaydi.
	if a != b || a <= b {
		println(true)
	}

	// Mantiqiy "INKOR" (!): ifoda natijasini teskarisiga o'giradi.
	// a == b (false), !(false) -> true, blok ishlaydi.
	if !(a == b) {
		println(true)
	}
}
