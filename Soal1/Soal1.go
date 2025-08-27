package main

import (
	"fmt"
	"math/big"
)

// factorial menghitung faktorial menggunakan rekursi
func factorial(n int) *big.Int {
	if n == 0 || n == 1 {
		return big.NewInt(1)
	}
	
	result := big.NewInt(int64(n))
	prev := factorial(n - 1)
	return result.Mul(result, prev)
}

// factorialIterative menghitung faktorial menggunakan iterasi
func factorialIterative(n int) *big.Int {
	if n == 0 || n == 1 {
		return big.NewInt(1)
	}
	
	result := big.NewInt(1)
	for i := 2; i <= n; i++ {
		temp := big.NewInt(int64(i))
		result.Mul(result, temp)
	}
	return result
}

// powerOfTwo menghitung 2^n
func powerOfTwo(n int) *big.Int {
	base := big.NewInt(2)
	exp := big.NewInt(int64(n))
	result := big.NewInt(1)
	
	// Menggunakan metode eksponen cepat
	return result.Exp(base, exp, nil)
}

// f implementasi fungsi f(n) = n! + 2^n
func f(n int) *big.Int {
	factorialN := factorial(n)
	powerN := powerOfTwo(n)
	
	result := big.NewInt(0)
	return result.Add(factorialN, powerN)
}

// printSeparator mencetak garis pemisah
func printSeparator(length int) {
	for i := 0; i < length; i++ {
		fmt.Print("-")
	}
	fmt.Println()
}

func main() {
	fmt.Println("Program Faktorial dalam Go")
	printSeparator(50)
	
	// Test angka untuk pengujian
	testNumbers := []int{0, 1, 5, 10, 15, 20}
	
	fmt.Println("\n Pengujian Fungsi Faktorial:")
	printSeparator(40)
	
	for _, num := range testNumbers {
		recursiveResult := factorial(num)
		iterativeResult := factorialIterative(num)
		
		fmt.Printf("Faktorial dari %d:\n", num)
		fmt.Printf("  Rekursif:  %s\n", recursiveResult.String())
		fmt.Printf("  Iteratif:  %s\n", iterativeResult.String())
		
		// Verifikasi kedua metode memberikan hasil sama
		if recursiveResult.Cmp(iterativeResult) == 0 {
			fmt.Printf(" Kedua metode cocok\n\n")
		} else {
			fmt.Printf("Metode tidak cocok!\n\n")
		}
	}
	
	fmt.Println("Fungsi f(n) = (n!) + (2^n):")
	printSeparator(40)
	
	for i := 0; i <= 10; i++ {
		factorialResult := factorial(i)
		powerResult := powerOfTwo(i)
		fResult := f(i)
		
		fmt.Printf("f(%d) = %s! + 2^%d\n", i, factorialResult.String(), i)
		fmt.Printf("     = %s + %s\n", factorialResult.String(), powerResult.String())
		fmt.Printf("     = %s\n\n", fResult.String())
	}
	
	// Demo dengan input pengguna
	fmt.Println("Kalkulator Faktorial Interaktif:")
	printSeparator(40)
	
	var input int
	fmt.Print("Masukkan angka untuk menghitung faktorial: ")
	_, err := fmt.Scanf("%d", &input)
	
	if err != nil {
		fmt.Printf("Error: Input tidak valid - %v\n", err)
		return
	}
	
	if input < 0 {
		fmt.Println("Error: Faktorial tidak didefinisikan untuk bilangan negatif")
		return
	}
	
	if input > 100 {
		fmt.Println(" Warning: Angka sangat besar, hasil mungkin memakan waktu lama...")
	}
	
	fmt.Printf("\n Hasil untuk n = %d:\n", input)
	factorialResult := factorial(input)
	powerResult := powerOfTwo(input)
	fResult := f(input)
	
	fmt.Printf("Faktorial(%d) = %s\n", input, factorialResult.String())
	fmt.Printf("2^%d = %s\n", input, powerResult.String())
	fmt.Printf("f(%d) = %s\n", input, fResult.String())
	
	// Informasi tambahan
	fmt.Printf("\nInformasi tambahan:\n")
	fmt.Printf("Jumlah digit dalam %d! = %d\n", input, len(factorialResult.String()))
	fmt.Printf("Jumlah digit dalam 2^%d = %d\n", input, len(powerResult.String()))
	fmt.Printf("Jumlah digit dalam f(%d) = %d\n", input, len(fResult.String()))
}