package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const NMax = 100

type Resep struct {
	ID          int    `json:"id"`
	Judul       string `json:"judul"`
	Kategori    string `json:"kategori"`
	BahanUtama  string `json:"bahan_utama"`
	Komposisi   string `json:"komposisi"`
	Langkah     string `json:"langkah"`
	Durasi      int    `json:"durasi"`
	SearchCount int    `json:"search_count"`
}

type TabResep [NMax]Resep

var dataResep TabResep
var nData int

func muatData() {
	file, err := os.Open("resep.json")
	if err == nil {
		defer file.Close()
		decoder := json.NewDecoder(file)
		var temp []Resep
		decoder.Decode(&temp)

		nData = 0
		for i := 0; i < len(temp) && i < NMax; i++ {
			dataResep[i] = temp[i]
			nData++
		}
	}
}

func simpanData() {
	file, _ := os.Create("resep.json")
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.Encode(dataResep[:nData])
}

func bacaTeks(reader *bufio.Reader) string {
	teks, _ := reader.ReadString('\n')
	return strings.TrimSpace(teks)
}

func selectionSortJudul(asc bool) {
	for i := 0; i < nData-1; i++ {
		idx := i
		for j := i + 1; j < nData; j++ {
			if asc {
				if strings.ToLower(dataResep[j].Judul) < strings.ToLower(dataResep[idx].Judul) {
					idx = j
				}
			} else {
				if strings.ToLower(dataResep[j].Judul) > strings.ToLower(dataResep[idx].Judul) {
					idx = j
				}
			}
		}
		temp := dataResep[i]
		dataResep[i] = dataResep[idx]
		dataResep[idx] = temp
	}
}

func insertionSortDurasi(asc bool) {
	for i := 1; i < nData; i++ {
		temp := dataResep[i]
		j := i - 1
		geser := true

		for j >= 0 && geser {
			if asc {
				if dataResep[j].Durasi > temp.Durasi {
					dataResep[j+1] = dataResep[j]
					j--
				} else {
					geser = false
				}
			} else {
				if dataResep[j].Durasi < temp.Durasi {
					dataResep[j+1] = dataResep[j]
					j--
				} else {
					geser = false
				}
			}
		}
		dataResep[j+1] = temp
	}
}

func sortBahanUtamaAsc() {
	for i := 1; i < nData; i++ {
		temp := dataResep[i]
		j := i - 1
		geser := true
		for j >= 0 && geser {
			if strings.ToLower(dataResep[j].BahanUtama) > strings.ToLower(temp.BahanUtama) {
				dataResep[j+1] = dataResep[j]
				j--
			} else {
				geser = false
			}
		}
		dataResep[j+1] = temp
	}
}

func sequentialSearchBahan(kunci string) {
	kunci = strings.ToLower(strings.TrimSpace(kunci))
	ada := false

	fmt.Printf("\n--- HASIL SEQUENTIAL SEARCH BAHAN: '%s' ---\n", kunci)
	for i := 0; i < nData; i++ {
		if strings.Contains(strings.ToLower(dataResep[i].BahanUtama), kunci) {
			dataResep[i].SearchCount++
			fmt.Printf("ID: %d | %s (Durasi: %d mnt) - Bahan: %s\n", dataResep[i].ID, dataResep[i].Judul, dataResep[i].Durasi, dataResep[i].BahanUtama)
			ada = true
		}
	}
	if ada {
		simpanData()
	} else {
		fmt.Println("Resep tidak ditemukan.")
	}
}

func binarySearchBahan(kunci string) {
	kunci = strings.ToLower(strings.TrimSpace(kunci))
	sortBahanUtamaAsc()

	kiri := 0
	kanan := nData - 1
	ketemu := -1

	for kiri <= kanan && ketemu == -1 {
		tengah := (kiri + kanan) / 2
		bahanTengah := strings.ToLower(dataResep[tengah].BahanUtama)

		if bahanTengah == kunci {
			ketemu = tengah
		} else if bahanTengah < kunci {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	fmt.Printf("\n--- HASIL BINARY SEARCH BAHAN: '%s' ---\n", kunci)
	if ketemu != -1 {
		dataResep[ketemu].SearchCount++
		simpanData()
		fmt.Printf("ID: %d | %s (Durasi: %d mnt) - Bahan: %s\n", dataResep[ketemu].ID, dataResep[ketemu].Judul, dataResep[ketemu].Durasi, dataResep[ketemu].BahanUtama)
	} else {
		fmt.Println("Resep dengan bahan tersebut tidak ditemukan.")
	}
}

func binarySearchID(idCari int) int {
	for i := 1; i < nData; i++ {
		temp := dataResep[i]
		j := i - 1
		geser := true
		for j >= 0 && geser {
			if dataResep[j].ID > temp.ID {
				dataResep[j+1] = dataResep[j]
				j--
			} else {
				geser = false
			}
		}
		dataResep[j+1] = temp
	}

	kiri := 0
	kanan := nData - 1
	ketemu := -1
	for kiri <= kanan && ketemu == -1 {
		tengah := (kiri + kanan) / 2
		if dataResep[tengah].ID == idCari {
			ketemu = tengah
		} else if dataResep[tengah].ID < idCari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return ketemu
}

func tampilkanData() {
	if nData == 0 {
		fmt.Println("\nBelum ada data resep.")
	} else {
		fmt.Println("\n-----------------------------------------------------------------------------------------")
		fmt.Printf("%-4s | %-18s | %-15s | %-15s | %-8s | %-6s\n", "ID", "Judul", "Kategori", "Bahan Utama", "Durasi", "Dicari")
		fmt.Println("-----------------------------------------------------------------------------------------")
		for i := 0; i < nData; i++ {
			fmt.Printf("%-4d | %-18s | %-15s | %-15s | %-4d mnt | %-5dx\n", dataResep[i].ID, dataResep[i].Judul, dataResep[i].Kategori, dataResep[i].BahanUtama, dataResep[i].Durasi, dataResep[i].SearchCount)
		}
		fmt.Println("-----------------------------------------------------------------------------------------")
	}
}

func tambahResep(reader *bufio.Reader) {
	if nData >= NMax {
		fmt.Println("Kapasitas penuh!")
	} else {
		fmt.Println("\n--- TAMBAH DATA RESEP ---")
		newID := 1
		if nData > 0 {
			newID = dataResep[nData-1].ID + 1
		}

		dataResep[nData].ID = newID
		fmt.Print("Judul Resep: ")
		dataResep[nData].Judul = bacaTeks(reader)
		fmt.Print("Kategori: ")
		dataResep[nData].Kategori = bacaTeks(reader)
		fmt.Print("Bahan Utama: ")
		dataResep[nData].BahanUtama = bacaTeks(reader)
		fmt.Print("Komposisi: ")
		dataResep[nData].Komposisi = bacaTeks(reader)
		fmt.Print("Langkah: ")
		dataResep[nData].Langkah = bacaTeks(reader)
		fmt.Print("Durasi Masak (menit): ")
		fmt.Scanln(&dataResep[nData].Durasi)
		dataResep[nData].SearchCount = 0

		nData++
		simpanData()
		fmt.Println("Resep berhasil ditambahkan!")
	}
}

func ubahResep(reader *bufio.Reader) {
	tampilkanData()
	if nData > 0 {
		var idCari int
		fmt.Print("\nMasukkan ID Resep yang ingin diubah: ")
		fmt.Scanln(&idCari)

		idx := binarySearchID(idCari)
		if idx != -1 {
			fmt.Println("(*Ketik lalu Enter untuk mengubah, langsung Enter untuk abaikan)")
			fmt.Printf("Judul baru (%s): ", dataResep[idx].Judul)
			inp := bacaTeks(reader)
			if inp != "" {
				dataResep[idx].Judul = inp
			}

			fmt.Printf("Bahan utama baru (%s): ", dataResep[idx].BahanUtama)
			inp2 := bacaTeks(reader)
			if inp2 != "" {
				dataResep[idx].BahanUtama = inp2
			}

			fmt.Printf("Durasi baru (%d mnt): ", dataResep[idx].Durasi)
			var inp3 int
			fmt.Scanln(&inp3)
			if inp3 != 0 {
				dataResep[idx].Durasi = inp3
			}
			simpanData()
			fmt.Println("Data berhasil diubah!")
		} else {
			fmt.Println("ID tidak ditemukan!")
		}
	}
}

func hapusResep() {
	tampilkanData()
	if nData > 0 {
		var idCari int
		fmt.Print("\nMasukkan ID Resep yang ingin dihapus: ")
		fmt.Scanln(&idCari)

		idx := binarySearchID(idCari)
		if idx != -1 {
			for i := idx; i < nData-1; i++ {
				dataResep[i] = dataResep[i+1]
			}
			nData--
			simpanData()
			fmt.Println("Data berhasil dihapus!")
		} else {
			fmt.Println("ID tidak ditemukan!")
		}
	}
}

type KategoriStat struct {
	Nama   string
	Jumlah int
}

func tampilkanStatistik() {
	if nData == 0 {
		fmt.Println("Belum ada data untuk dianalisis.")
	} else {
		var arrKat [NMax]KategoriStat
		var nKat int = 0

		for i := 0; i < nData; i++ {
			kategoriSkrg := dataResep[i].Kategori
			ditemukan := false

			for j := 0; j < nKat && !ditemukan; j++ {
				if arrKat[j].Nama == kategoriSkrg {
					arrKat[j].Jumlah++
					ditemukan = true
				}
			}

			if !ditemukan {
				arrKat[nKat].Nama = kategoriSkrg
				arrKat[nKat].Jumlah = 1
				nKat++
			}
		}

		fmt.Println("\n=== STATISTIK JUMLAH RESEP PER KATEGORI ===")
		for i := 0; i < nKat; i++ {
			fmt.Printf("- Kategori %-15s: %d Resep\n", arrKat[i].Nama, arrKat[i].Jumlah)
		}

		maxIdx := 0
		for i := 1; i < nData; i++ {
			if dataResep[i].SearchCount > dataResep[maxIdx].SearchCount {
				maxIdx = i
			}
		}

		fmt.Println("\n=== MENU YANG PALING SERING DICARI ===")
		if dataResep[maxIdx].SearchCount > 0 {
			fmt.Printf("Resep Terpopuler: %s (Sebanyak %d kali)\n", dataResep[maxIdx].Judul, dataResep[maxIdx].SearchCount)
		} else {
			fmt.Println("Belum ada resep yang pernah dicari.")
		}
	}
}

func main() {
	muatData()
	reader := bufio.NewReader(os.Stdin)
	berjalan := true

	for berjalan {
		fmt.Println("\n==========================================")
		fmt.Println("        APLIKASI RESEPKU (ALPRO 2)        ")
		fmt.Println("==========================================")
		fmt.Println("1. Tambah Data Resep")
		fmt.Println("2. Tampilkan Semua Resep")
		fmt.Println("3. Ubah Data (Edit by ID)")
		fmt.Println("4. Hapus Data (Delete by ID)")
		fmt.Println("5. Urutkan Judul (A-Z) - Selection Sort")
		fmt.Println("6. Urutkan Judul (Z-A) - Selection Sort")
		fmt.Println("7. Urutkan Durasi (Cepat-Lama) - Insertion Sort")
		fmt.Println("8. Urutkan Durasi (Lama-Cepat) - Insertion Sort")
		fmt.Println("9. Cari via Bahan Baku (Sequential Search)")
		fmt.Println("10. Cari via Bahan Baku (Binary Search)")
		fmt.Println("11. Lihat Statistik Aplikasi")
		fmt.Println("0. Keluar")
		fmt.Println("==========================================")
		fmt.Print("Pilih menu: ")

		var pilihan int
		fmt.Scanln(&pilihan)

		if pilihan == 1 {
			tambahResep(reader)
		} else if pilihan == 2 {
			tampilkanData()
		} else if pilihan == 3 {
			ubahResep(reader)
		} else if pilihan == 4 {
			hapusResep()
		} else if pilihan == 5 {
			selectionSortJudul(true)
			fmt.Println("\nData diurutkan: Judul A-Z")
			tampilkanData()
		} else if pilihan == 6 {
			selectionSortJudul(false)
			fmt.Println("\nData diurutkan: Judul Z-A")
			tampilkanData()
		} else if pilihan == 7 {
			insertionSortDurasi(true)
			fmt.Println("\nData diurutkan: Durasi Tercepat")
			tampilkanData()
		} else if pilihan == 8 {
			insertionSortDurasi(false)
			fmt.Println("\nData diurutkan: Durasi Terlama")
			tampilkanData()
		} else if pilihan == 9 {
			fmt.Print("Masukkan kata kunci bahan utama (Sequential): ")
			kunci := bacaTeks(reader)
			if kunci != "" {
				sequentialSearchBahan(kunci)
			}
		} else if pilihan == 10 {
			fmt.Print("Masukkan nama bahan utama persis (Binary): ")
			kunci := bacaTeks(reader)
			if kunci != "" {
				binarySearchBahan(kunci)
			}
		} else if pilihan == 11 {
			tampilkanStatistik()
		} else if pilihan == 0 {
			simpanData()
			fmt.Println("Terima kasih telah menggunakan aplikasi!")
			berjalan = false
		} else {
			fmt.Println("Pilihan tidak valid, coba lagi.")
		}
	}
}
