package main

import "fmt"

//HALO
func cetakHalo (n int) int{
	if n == 0{
	return 0
	}
	fmt.Println("Halo")
	return cetakHalo(n - 1)
}

//JUMLAH
func jumlah(n int) int{
	if n == 0{
		return 0
	}
	return n + jumlah(n - 1)
}

//HITUNG DIGIT
func hitungDigit(n int) int{
	if n == 0{
		return 0
	}
	return 1 + hitungDigit(n / 10)
}

func main() {
	cetakHalo(5)
	fmt.Println(jumlah(5))
	fmt.Println(hitungDigit(123456789))
}