package main

import "strconv"

func main() {
	// 1 - uslub, oddiy for loop
	for i := 1; i < 10; i++ {
		println(i)
	}

	// 2 - uslub, infinite loop
	counter := 1
	for {
		println(strconv.Itoa(counter) + " Hello World")

		if counter > 5 {
			break
		}

		counter++
	}

	// 3 - uslub, while loop'iga o'xshab
	i := 1
	for i < 10 {
		println(i)
		i++
	}

	// 4 - uslub, for - range yordamida to'plamlar bo'ylab yurib chiqish

	// qator elementlari bo'ylab range bilan yurib chiqish
	myArray := [4]string{"Go", "Python", "C#", "PHP"}
	for i, v := range myArray {
		println(i, v)
	}

	// map elementlari bo'ylab range bilan yurib chiqish
	myMap := map[int]string{
		1: "Go",
		2: "Python",
		3: "C#",
		4: "PHP",
	}

	for k, v := range myMap {
		println(k, v)
	}

}
