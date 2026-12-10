package main

func operators6() {
	// Oddiy butun son o'zgaruvchisi: xotirada alohida joy ajratiladi va unga 4 qiymat yoziladi
	a := 4

	// & (address-of): 'a' turgan xotira manzilini oladi.
	// 'b' endi qiymatni emas, o'sha manzilni saqlaydigan ko'rsatkich (*int)
	b := &a

	// * (dereference): 'b' ko'rsatib turgan manzildagi qiymatni o'qiydi -> 4
	println(*b)

	// 'b' ulanib turgan haqiqiy xotira katagidagi qiymatni 7 ga o'zgartiradi.
	// Nusxa emas, asl manzildagi ma'lumot o'zgargani uchun 'a' ham o'zgaradi
	*b = 7

	// 'a' ham o'sha xotira katagiga qaraganligi sababli endi 7 chiqaradi
	println(a)
}
