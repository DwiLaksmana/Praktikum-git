package main

import "fmt"

//HALO
func cetakHalo(a int) int{
	if a == 0{
	return 0
	}
	fmt.Println("Halo yang ke-" , a)
	return cetakHalo(a - 1)
}

//JUMLAH
func jumlah(b int) int{
	if b == 0{
		return 0
	}
	return b + jumlah(b - 1)
}

//HITUNG DIGIT
func hitungDigit(c int) int{
	if c == 0{
		return 0
	}
	return 1 + hitungDigit(c / 10)
}

func main() {
	var a, b, c int

	fmt.Println("fungsi halo n kali")
	fmt.Println("masukkan jumlah n: ")
	fmt.Scan(&a)
	cetakHalo(a)
	//
	fmt.Println("\nfungsi penjumlahan n bilangan")
	fmt.Println("masukkan jumlah n: ")
	fmt.Scan(&b)
	fmt.Println(jumlah(b), "\n")
	//
	fmt.Println("fungsi hitung digit bilangan n")
	fmt.Println("masukkan bilangan n: ")
	fmt.Scan(&c)
	fmt.Println(hitungDigit(c))
}