package main

import "fmt"

func hitungSkor(namaPeserta string, namaJuara *string, soalMaks *int, waktuMin *int) {
	var jumlahSoal, totalWaktu, waktuInput int

	// Loop untuk membaca 8 waktu pengerjaan soal
	for i := 0; i < 8; i++ {
		fmt.Scan(&waktuInput) // Membaca waktu pengerjaan setiap soal
		if waktuInput < 301 { // Soal dihitung jika dikerjakan dalam 5 menit
			jumlahSoal++
			totalWaktu += waktuInput
		}
	}

	// Menentukan pemenang berdasarkan jumlah soal dan waktu minimum
	if jumlahSoal > *soalMaks {
		*soalMaks = jumlahSoal
		*waktuMin = totalWaktu
		*namaJuara = namaPeserta
	} else if jumlahSoal == *soalMaks && totalWaktu < *waktuMin {
		*waktuMin = totalWaktu
		*namaJuara = namaPeserta
	}
}

func main() {
	var namaInput string
	var pemenangAkhir string
	var soalTerbanyak int
	var waktuTercepat int = 999999 // Nilai awal besar agar bisa dikalahkan oleh input

	for {
		fmt.Scan(&namaInput)        // Membaca nama peserta
		if namaInput == "Selesai" { // Jika input adalah "Selesai", hentikan loop
			break
		}

		// Panggil fungsi hitungSkor dengan nama peserta yang baru diinput
		hitungSkor(namaInput, &pemenangAkhir, &soalTerbanyak, &waktuTercepat)
	}

	// Output pemenang, jumlah soal yang diselesaikan, dan total waktu
	fmt.Printf("%s %d %d\n", pemenangAkhir, soalTerbanyak, waktuTercepat)
}
