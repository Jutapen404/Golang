package main

import "fmt"

func main() {
	// Loop utama program, akan berjalan terus sampai break
	for {
		var tinggi float64
		var berat float64
		var gender string
		var ideal float64

		fmt.Println("\n=============================")
		fmt.Println("🌟 Program Hitung Berat Badan Ideal (Rumus Broca) 🌟")
		fmt.Println("=============================")

		// --- Input Jenis Kelamin ---
		fmt.Println("Pilih Jenis Kelamin:")
		fmt.Println("1. Pria")
		fmt.Println("2. Wanita")
		fmt.Print("Masukkan pilihan (1/2): ")
		fmt.Scan(&gender)

		// Validasi input gender sederhana
		if gender != "1" && gender != "2" {
			fmt.Println("Pilihan tidak valid. Silakan masukkan 1 atau 2.")
			continue // Kembali ke awal loop
		}

		// --- Input Data Badan ---
		fmt.Print("Masukkan tinggi badan (cm): ")
		fmt.Scan(&tinggi)

		fmt.Print("Masukkan berat badan (kg): ")
		fmt.Scan(&berat)

		// --- Logika Rumus Broca ---
		var genderName string

		// Konversi pilihan 1/2 ke string Pria/Wanita dan terapkan rumus Broca
		if gender == "1" {
			// Pria: (Tinggi - 100) - 10% dari (Tinggi - 100)
			ideal = (tinggi - 100) - (0.10 * (tinggi - 100))
			genderName = "Pria"
		} else if gender == "2" {
			// Wanita: (Tinggi - 100) - 15% dari (Tinggi - 100)
			ideal = (tinggi - 100) - (0.15 * (tinggi - 100))
			genderName = "Wanita"
		}

		// --- Tentukan Status Berat Badan ---
		var status string

		// Batas atas dan bawah untuk kategori "ideal" (toleransi +/- 5 kg dari berat ideal)
		batasBawah := ideal - 5
		batasAtas := ideal + 5

		if berat < batasBawah {
			status = "Berat badan kurang (Underweight)"
		} else if berat >= batasBawah && berat <= batasAtas {
			status = "Berat badan ideal (Healthy Weight)"
		} else {
			status = "Berat badan berlebih (Overweight/Obesity)"
		}

		// --- Output Hasil ---
		fmt.Println("\n-----------------------------")
		fmt.Println("📋 Hasil Perhitungan:")
		fmt.Println("Jenis Kelamin:", genderName)
		fmt.Println("Tinggi badan :", tinggi, "cm")
		fmt.Println("Berat badan  :", berat, "kg")
		fmt.Printf("Berat ideal  : %.2f kg (Toleransi %.2f kg hingga %.2f kg)\n", ideal, batasBawah, batasAtas)
		fmt.Println("Status       :", status)
		fmt.Println("-----------------------------")

		// --- Opsi Lanjutan (Loop Control) ---
		var ulangi string
		fmt.Print("\nApakah Anda ingin menghitung lagi? (y/n): ")
		fmt.Scan(&ulangi)

		// Hentikan loop jika pengguna memasukkan 'n' atau 'N'
		if ulangi == "n" || ulangi == "N" {
			fmt.Println("\nTerima kasih telah menggunakan program. Sampai jumpa!")
			break // Keluar dari loop 'for' tak terbatas
		}
		// Jika bukan 'n' atau 'N', loop akan berlanjut ke iterasi berikutnya
	}
}
