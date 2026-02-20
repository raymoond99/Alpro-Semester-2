package main

import "fmt"

var daurUlang = map[string]string{
	"plastik":    "Daur ulang dengan metode pemrosesan termal (proses incineration).",
	"kertas":     "Daur ulang dengan metode pemrosesan mekanis.",
	"kaca":       "Daur ulang dengan pemanasan dan peleburan.",
	"logam":      "Daur ulang dengan proses pemanasan dan pemisahan logam.",
	"elektronik": "Daur ulang dengan metode pemisahan bahan elektronik.",
	"organik":    "Daur ulang dengan komposting.",
}

var kategoriSampah = map[string]string{
	"plastik":      "Non-Organik",
	"kertas":       "Non-Organik",
	"kaca":         "Non-Organik",
	"logam":        "Non-Organik",
	"elektronik":   "Non-Organik",
	"organik":      "Organik",
	"baterai":      "B3 (Berbahaya dan Beracun)",
	"limbah medis": "B3 (Berbahaya dan Beracun)",
	"pesticida":    "B3 (Berbahaya dan Beracun)",
}

var dataSampah []string

func main() {
	fmt.Println("Selamat datang di Aplikasi Pengelolaan Sampah!")
	for {
		tampilkanMenu()
	}
}

func tampilkanMenu() {
	fmt.Println("\nMenu:")
	fmt.Println("1. Masukkan Jenis Sampah (Create)")
	fmt.Println("2. Lihat Data Sampah (Read)")
	fmt.Println("3. Update Data Sampah")
	fmt.Println("4. Hapus Data Sampah (Delete)")
	fmt.Println("5. Keluar")

	var pilihan int
	fmt.Print("Pilih menu: ")
	fmt.Scanln(&pilihan)

	switch pilihan {
	case 1:
		masukkanJenisSampah()
	case 2:
		lihatDataSampah()
	case 3:
		updateDataSampah()
	case 4:
		hapusDataSampah()
	case 5:
		fmt.Println("Terima kasih!")
		return
	default:
		fmt.Println("Pilihan tidak dikenali.")
	}
}

func masukkanJenisSampah() {
	var sampah string
	fmt.Print("Masukkan jenis sampah (misalnya plastik, kertas, organik, baterai, limbah medis): ")
	fmt.Scanln(&sampah)

	// Cari kategori sampah
	kategori, adaKategori := kategoriSampah[sampah]
	if !adaKategori {
		fmt.Println("Jenis sampah tidak dikenali.")
		return
	}

	// Cari metode daur ulang
	metode, adaMetode := daurUlang[sampah]
	if !adaMetode {
		fmt.Println("Metode daur ulang tidak tersedia untuk jenis sampah ini.")
		return
	}

	// Tampilkan hasil
	fmt.Printf("Sampah jenis '%s' termasuk dalam kategori '%s'.\n", sampah, kategori)
	fmt.Printf("Metode daur ulang untuk sampah ini: %s\n", metode)

	// Menambahkan sampah ke daftar
	dataSampah = append(dataSampah, sampah)
}

func lihatDataSampah() {
	if len(dataSampah) == 0 {
		fmt.Println("Belum ada data sampah yang dimasukkan.")
	} else {
		fmt.Println("Data Sampah yang telah dimasukkan:")
		for i, sampah := range dataSampah {
			fmt.Printf("%d. %s\n", i+1, sampah)
		}
	}
}

func updateDataSampah() {
	if len(dataSampah) == 0 {
		fmt.Println("Tidak ada data sampah untuk diupdate.")
		return
	}

	// Menampilkan data sampah
	lihatDataSampah()

	// Meminta user memilih data yang ingin diupdate
	var nomor int
	fmt.Print("Pilih nomor sampah yang ingin diupdate: ")
	fmt.Scanln(&nomor)

	// Validasi input
	if nomor < 1 || nomor > len(dataSampah) {
		fmt.Println("Nomor sampah tidak valid.")
		return
	}

	// Meminta user untuk memasukkan jenis sampah baru
	var sampahBaru string
	fmt.Print("Masukkan jenis sampah baru: ")
	fmt.Scanln(&sampahBaru)

	// Update data sampah
	dataSampah[nomor-1] = sampahBaru
	fmt.Println("Data sampah berhasil diperbarui.")
}

func hapusDataSampah() {
	if len(dataSampah) == 0 {
		fmt.Println("Tidak ada data sampah untuk dihapus.")
		return
	}

	// Menampilkan data sampah
	lihatDataSampah()

	// Meminta user memilih data yang ingin dihapus
	var nomor int
	fmt.Print("Pilih nomor sampah yang ingin dihapus: ")
	fmt.Scanln(&nomor)

	// Validasi input
	if nomor < 1 || nomor > len(dataSampah) {
		fmt.Println("Nomor sampah tidak valid.")
		return
	}

	// Hapus data sampah
	dataSampah = append(dataSampah[:nomor-1], dataSampah[nomor:]...)
	fmt.Println("Data sampah berhasil dihapus.")
}
