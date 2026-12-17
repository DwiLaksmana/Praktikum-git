package main

import "fmt"

func main() {

	// m := [4][4] int { //mulai dari 1
	// 	{1,2,3,4},
	// 	{5,6,7,8},
	// 	{9,0,1,2},
	// 	{3,4,5,6},
	// }
	//fmt.Println(nilai[0][1]) //mulai dari 0, jadi nilai[0][1] = 2, dibacanya turun dulu baru kesamping

	// for i := 0; i < len(m); i++ {
	// 	for j := 0; j < len(m[i]); j++ {
	// 		fmt.Printf("%d ", m[i][j])
	// 	}
	// 	fmt.Println()
	// }

//user input jumlah baris kolom dan isi array

	// var baris,kolom int
	// fmt.Println("masukkan baris")
	// fmt.Scanln(&baris)
	// fmt.Println("masukkan kolom")
	// fmt.Scanln(&kolom)

	// var m [][] int
	// m = make([][]int, baris)
	// for i := 0; i < baris; i++ {
	// 	m[i] = make([]int, kolom)
	// 	for j := 0; j < kolom; j++ {
	// 		fmt.Printf("masukkan nilai [%d][%d]: ", i, j)
	// 		fmt.Scanln(&m[i][j])
	// 	}
	// }

	// fmt.Println(m)

//hitung total angka

	// for j := 0; j < len(m[0]); j++ {
	// 	total := 0
	// 	for i := 0; i < len(m); i++ {
	// 		total += m[i][j]
	// 	}
	// 	fmt.Printf("Total kolom %d: %d\n", j, total)
	// }

//max
	// max,min  := m[0][0], m[0][0]
	// for i := range m {
	// 	for j := range m[i] {
	// 		if m[i][j] > max {max = m[i][j]}
	// 		if m[i][j] < min {min = m[i][j]}
	// 	}

	// }
	// fmt.Println(max,min)

//jumlah 2 matriks

	a:= [2][2]int{{1,2},{3,4}}
	b:= [2][2]int{{5,6},{7,8}}
	var c [2][2]int
	for i := range a {
		for j := range a[i] {
			c[i][j] = a[i][j] + b[i][j]
		}
	}
	fmt.Println(c)
}
