// function modular
package main

import "fmt"

// func tampilkanNilai(nama string, nilai int){
// 	fmt.Println(nama,nilai)
// }

// func tambah(a int, b int) int {
// 	return a + b
// }

// func operasi (a int, b int) (int, int) {
// 	return a + b, a - b
// }


// func main() {
// 	jumlah,selisih := operasi(10,5)
// 	fmt.Println("jumlah:", jumlah)
// 	fmt.Println("selisih:", selisih)
// }


// ubahh

// func ubah(x int) int {
// 	x = 100
// 	return x
// }
// func main(){
// 	angka :=10
// 	fmt.Println(ubah(angka))
// }

// POINTER

// func main() {
// angka := 5
// p := &angka
// fmt.Println(*p)
// *p = 100
// fmt.Println(angka)
// }

//case

func hemat(harga int) int {
	return 10*harga/100
}
func akhir(harga int, diskon int) int {
	return harga - diskon
}



func main() {
	harga := 0
	fmt.Println("masukkan harga barang: ")
	fmt.Scanln(&harga)
	fmt.Println("anda hemat:", (hemat(harga)))
	fmt.Println("harga akhir:", akhir(harga,hemat(harga)))
}