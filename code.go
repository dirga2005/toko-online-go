package main

import (
	"fmt"
)

const NMAX int = 100

// ================= STRUCT =================

type barang struct {
	Kode    string
	Nama    string
	Harga   int
	Stok    int
	Terjual int
}

// ================= GLOBAL ARRAY =================

var dataBarang [NMAX]barang
var jumlahBarang int

// ================= TAMBAH BARANG =================

func tambahBarang() {
	if jumlahBarang >= NMAX {
		fmt.Println("Kapasitas penyimpanan penuh.")
		return
	}

	var kode, nama string
	var harga, stok int

	fmt.Println("\n===== TAMBAH BARANG =====")

	fmt.Print("Masukkan kode barang : ")
	fmt.Scan(&kode)

	// Validasi kode unik
	if cariBarangSequential(kode) != -1 {
		fmt.Println("Kode barang sudah digunakan.")
		return
	}

	fmt.Print("Masukkan nama barang : ")
	fmt.Scan(&nama)

	fmt.Print("Masukkan harga barang : ")
	fmt.Scan(&harga)

	if harga <= 0 {
		fmt.Println("Harga harus lebih dari 0.")
		return
	}

	fmt.Print("Masukkan stok barang : ")
	fmt.Scan(&stok)

	if stok < 0 {
		fmt.Println("Stok tidak boleh negatif.")
		return
	}

	dataBarang[jumlahBarang] = barang{
		Kode:    kode,
		Nama:    nama,
		Harga:   harga,
		Stok:    stok,
		Terjual: 0,
	}

	jumlahBarang++

	fmt.Println("Barang berhasil ditambahkan.")
}

// ================= EDIT BARANG =================

func editBarang() {
	var kode string

	fmt.Println("\n===== EDIT BARANG =====")

	fmt.Print("Masukkan kode barang : ")
	fmt.Scan(&kode)

	idx := cariBarangSequential(kode)

	if idx == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	var nama string
	var harga, stok int

	fmt.Print("Nama baru : ")
	fmt.Scan(&nama)

	fmt.Print("Harga baru : ")
	fmt.Scan(&harga)

	fmt.Print("Stok baru : ")
	fmt.Scan(&stok)

	dataBarang[idx].Nama = nama
	dataBarang[idx].Harga = harga
	dataBarang[idx].Stok = stok

	fmt.Println("Data barang berhasil diubah.")
}

// ================= HAPUS BARANG =================

func hapusBarang() {
	var kode string

	fmt.Println("\n===== HAPUS BARANG =====")

	fmt.Print("Masukkan kode barang : ")
	fmt.Scan(&kode)

	idx := cariBarangSequential(kode)

	if idx == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	for i := idx; i < jumlahBarang-1; i++ {
		dataBarang[i] = dataBarang[i+1]
	}

	jumlahBarang--

	fmt.Println("Barang berhasil dihapus.")
}

// ================= SEQUENTIAL SEARCH =================

func cariBarangSequential(kode string) int {
	for i := 0; i < jumlahBarang; i++ {
		if dataBarang[i].Kode == kode {
			return i
		}
	}
	return -1
}

// ================= SORT KODE ASC =================

func sortKodeAscending() {
	for i := 0; i < jumlahBarang-1; i++ {
		min := i

		for j := i + 1; j < jumlahBarang; j++ {
			if dataBarang[j].Kode < dataBarang[min].Kode {
				min = j
			}
		}

		dataBarang[i], dataBarang[min] = dataBarang[min], dataBarang[i]
	}
}

// ================= BINARY SEARCH =================

func binarySearch(kode string) int {
	low := 0
	high := jumlahBarang - 1

	for low <= high {
		mid := (low + high) / 2

		if dataBarang[mid].Kode == kode {
			return mid
		} else if dataBarang[mid].Kode < kode {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1
}

// ================= PENCARIAN =================

func menuCariBarang() {
	var pilihan int
	var kode string
	var idx int

	fmt.Println("\n===== MENU PENCARIAN =====")
	fmt.Println("1. Sequential Search")
	fmt.Println("2. Binary Search")
	fmt.Print("Pilih metode : ")
	fmt.Scan(&pilihan)

	fmt.Print("Masukkan kode barang : ")
	fmt.Scan(&kode)

	if pilihan == 1 {
		idx = cariBarangSequential(kode)
	} else if pilihan == 2 {
		sortKodeAscending()
		idx = binarySearch(kode)
	} else {
		fmt.Println("Pilihan tidak valid.")
		return
	}

	if idx == -1 {
		fmt.Println("Barang tidak ditemukan.")
	} else {
		fmt.Println("\nBarang ditemukan:")
		fmt.Println("Kode    :", dataBarang[idx].Kode)
		fmt.Println("Nama    :", dataBarang[idx].Nama)
		fmt.Println("Harga   :", dataBarang[idx].Harga)
		fmt.Println("Stok    :", dataBarang[idx].Stok)
		fmt.Println("Terjual :", dataBarang[idx].Terjual)
	}
}

// ================= SELECTION SORT STOK ASC =================

func selectionSortStokAsc() {
	for i := 0; i < jumlahBarang-1; i++ {
		min := i

		for j := i + 1; j < jumlahBarang; j++ {
			if dataBarang[j].Stok < dataBarang[min].Stok {
				min = j
			}
		}

		dataBarang[i], dataBarang[min] = dataBarang[min], dataBarang[i]
	}
}

// ================= SELECTION SORT STOK DESC =================

func selectionSortStokDesc() {
	for i := 0; i < jumlahBarang-1; i++ {
		max := i

		for j := i + 1; j < jumlahBarang; j++ {
			if dataBarang[j].Stok > dataBarang[max].Stok {
				max = j
			}
		}

		dataBarang[i], dataBarang[max] = dataBarang[max], dataBarang[i]
	}
}

// ================= INSERTION SORT HARGA ASC =================

func insertionSortHargaAsc() {
	for i := 1; i < jumlahBarang; i++ {
		key := dataBarang[i]
		j := i - 1

		for j >= 0 && dataBarang[j].Harga > key.Harga {
			dataBarang[j+1] = dataBarang[j]
			j--
		}

		dataBarang[j+1] = key
	}
}

// ================= INSERTION SORT HARGA DESC =================

func insertionSortHargaDesc() {
	for i := 1; i < jumlahBarang; i++ {
		key := dataBarang[i]
		j := i - 1

		for j >= 0 && dataBarang[j].Harga < key.Harga {
			dataBarang[j+1] = dataBarang[j]
			j--
		}

		dataBarang[j+1] = key
	}
}

// ================= TAMPILKAN BARANG =================

func tampilkanBarang() {
	if jumlahBarang == 0 {
		fmt.Println("Data barang masih kosong.")
		return
	}

	var pilihan, urutan int

	fmt.Println("\n===== SORTING DATA =====")
	fmt.Println("1. Berdasarkan Stok")
	fmt.Println("2. Berdasarkan Harga")
	fmt.Print("Pilihan : ")
	fmt.Scan(&pilihan)

	fmt.Println("1. Ascending")
	fmt.Println("2. Descending")
	fmt.Print("Urutan : ")
	fmt.Scan(&urutan)

	if pilihan == 1 && urutan == 1 {
		selectionSortStokAsc()
	} else if pilihan == 1 && urutan == 2 {
		selectionSortStokDesc()
	} else if pilihan == 2 && urutan == 1 {
		insertionSortHargaAsc()
	} else if pilihan == 2 && urutan == 2 {
		insertionSortHargaDesc()
	}

	fmt.Println("\n==============================================================")
	fmt.Printf("%-10s %-15s %-10s %-10s %-10s\n",
		"Kode", "Nama", "Harga", "Stok", "Terjual")
	fmt.Println("==============================================================")

	for i := 0; i < jumlahBarang; i++ {
		fmt.Printf("%-10s %-15s %-10d %-10d %-10d\n",
			dataBarang[i].Kode,
			dataBarang[i].Nama,
			dataBarang[i].Harga,
			dataBarang[i].Stok,
			dataBarang[i].Terjual)
	}

	fmt.Println("==============================================================")
}

// ================= TRANSAKSI =================

func transaksi() {
	var kode string
	var jumlah int

	fmt.Println("\n===== TRANSAKSI =====")

	fmt.Print("Masukkan kode barang : ")
	fmt.Scan(&kode)

	idx := cariBarangSequential(kode)

	if idx == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	fmt.Println("Nama Barang :", dataBarang[idx].Nama)
	fmt.Println("Harga       :", dataBarang[idx].Harga)
	fmt.Println("Stok        :", dataBarang[idx].Stok)

	fmt.Print("Jumlah beli : ")
	fmt.Scan(&jumlah)

	if jumlah <= 0 {
		fmt.Println("Jumlah tidak valid.")
		return
	}

	if jumlah > dataBarang[idx].Stok {
		fmt.Println("Stok tidak mencukupi.")
		return
	}

	total := jumlah * dataBarang[idx].Harga

	dataBarang[idx].Stok -= jumlah
	dataBarang[idx].Terjual += jumlah

	fmt.Println("Transaksi berhasil.")
	fmt.Println("Total bayar : Rp", total)
}

// ================= TOTAL PENDAPATAN =================

func hitungPendapatan() {
	total := 0

	for i := 0; i < jumlahBarang; i++ {
		total += dataBarang[i].Harga * dataBarang[i].Terjual
	}

	fmt.Println("\n===== LAPORAN PENDAPATAN =====")
	fmt.Println("Total Pendapatan : Rp", total)
}

// ================= TOTAL BARANG =================

func totalBarang() {
	total := 0

	for i := 0; i < jumlahBarang; i++ {
		total += dataBarang[i].Stok
	}

	fmt.Println("Total seluruh stok barang :", total)
}

// ================= STOK HABIS =================

func tampilBarangStokHabis() {
	fmt.Println("\n===== BARANG STOK HABIS =====")

	ada := false

	for i := 0; i < jumlahBarang; i++ {
		if dataBarang[i].Stok == 0 {
			fmt.Println(dataBarang[i].Kode, "-", dataBarang[i].Nama)
			ada = true
		}
	}

	if !ada {
		fmt.Println("Tidak ada barang dengan stok habis.")
	}
}

// ================= DATA AWAL =================

func dataAwal() {
	dataBarang[0] = barang{"B001", "Mouse", 50000, 10, 0}
	dataBarang[1] = barang{"B002", "Keyboard", 150000, 5, 0}
	dataBarang[2] = barang{"B003", "Monitor", 2000000, 3, 0}

	jumlahBarang = 3
}

// ================= MAIN =================

func main() {

	dataAwal()

	var pilihan int

	for {
		fmt.Println("\n========== TOKO ONLINE ==========")
		fmt.Println("1. Tambah Barang")
		fmt.Println("2. Edit Barang")
		fmt.Println("3. Hapus Barang")
		fmt.Println("4. Tampilkan Barang")
		fmt.Println("5. Cari Barang")
		fmt.Println("6. Transaksi Penjualan")
		fmt.Println("7. Hitung Pendapatan")
		fmt.Println("8. Total Seluruh Stok")
		fmt.Println("9. Barang Stok Habis")
		fmt.Println("0. Keluar")

		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahBarang()
		} else if pilihan == 2 {
			editBarang()
		} else if pilihan == 3 {
			hapusBarang()
		} else if pilihan == 4 {
			tampilkanBarang()
		} else if pilihan == 5 {
			menuCariBarang()
		} else if pilihan == 6 {
			transaksi()
		} else if pilihan == 7 {
			hitungPendapatan()
		} else if pilihan == 8 {
			totalBarang()
		} else if pilihan == 9 {
			tampilBarangStokHabis()
		} else if pilihan == 0 {
			fmt.Println("Program selesai.")
			return
		} else {
			fmt.Println("Menu tidak valid.")
		}
	}
}
