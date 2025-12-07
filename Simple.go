package main

import "fmt"

func main() {
var tinggi float64
var berat float64
var gender string
var ideal float64

// --- Input Jenis Kelamin ---
fmt.Println("Pilih Jenis Kelamin:")
fmt.Println("1. Pria")
fmt.Println("2. Wanita")
fmt.Print("Masukkan pilihan (1/2): ")
fmt.Scan(&gender)

// --- Input Data Badan ---
fmt.Print("Masukkan tinggi badan (cm): ")
fmt.Scan(&tinggi)

fmt.Print("Masukkan berat badan (kg): ")
fmt.Scan(&berat)

// --- Logika Rumus Broca ---
var genderName string

// Konversi pilihan 1/2 ke string Pria/Wanita dan terapkan rumus Broca
if gender == "1" {
	ideal = (tinggi - 100) - (0.10 * (tinggi - 100))
	genderName = "Pria"
} else if gender == "2" {
	ideal = (tinggi - 100) - (0.15 * (tinggi - 100))
	genderName = "Wanita"
}

// --- Tentukan Status Berat Badan ---
var status string
// Kita bisa menggunakan toleransi 10% untuk status ideal, tapi untuk sederhana, kita pakai perbandingan langsung.

if berat < ideal {
	status = "Berat badan kurang"
} else if berat >= ideal && berat <= ideal+5 { // Memberi sedikit range toleransi sekitar 5 kg
	status = "Berat badan ideal"
} else {
	status = "Berat badan berlebih"
}

// --- Output Hasil ---
fmt.Println("\n-----------------------------")
fmt.Println("Jenis Kelamin:", genderName)
fmt.Println("Tinggi badan :", tinggi, "cm")
fmt.Println("Berat badan  :", berat, "kg")
fmt.Printf("Berat ideal  : %.2f kg\n", ideal) // Menggunakan Printf untuk format desimal 2 angka
fmt.Println("Status       :", status)
fmt.Println("-----------------------------")
}
