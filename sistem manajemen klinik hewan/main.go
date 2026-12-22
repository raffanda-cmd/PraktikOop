package main

import (
	"fmt"

	"sistem-manajemen-klinik-hewan/klinik"
)

func main() {
	pemilik, err := klinik.NewPemilik("P-01", "Raffanda", "08123456789", "Bogor")
	if err != nil {
		fmt.Println("Error pemilik:", err)
		return
	}
	_ = pemilik.UbahTelepon("08987654321")

	dokter, err := klinik.NewDokter("D-01", "Ayu", "Bedah Kecil")
	if err != nil {
		fmt.Println("Error dokter:", err)
		return
	}

	kucing, err := klinik.NewHewanPeliharaan("H-01", "Mochi", "Kucing", 14, "British Shorthair")
	if err != nil {
		fmt.Println("Error hewan peliharaan:", err)
		return
	}
	_ = kucing.UbahUmur(15)

	iguana, err := klinik.NewHewanEksotis("H-02", "Rex", "Reptil", 24, "Hutan Tropis")
	if err != nil {
		fmt.Println("Error hewan eksotis:", err)
		return
	}

	konsultasi, err := klinik.NewLayanan("L-01", "Konsultasi Dokter", 75000)
	if err != nil {
		fmt.Println("Error layanan:", err)
		return
	}

	periksa, err := klinik.NewPemeriksaan("PM-01", kucing.Hewan, dokter, "Nafsu makan turun")
	if err != nil {
		fmt.Println("Error pemeriksaan:", err)
		return
	}
	_ = periksa.TambahLayanan(konsultasi)

	if err := periksa.Selesaikan(""); err != nil {
		fmt.Println("Validasi diagnosa kosong:", err)
	}
	_ = periksa.Selesaikan("Gastritis ringan")

	bayar, err := klinik.NewPembayaran("BY-01", periksa.TotalBiaya())
	if err != nil {
		fmt.Println("Error pembayaran:", err)
		return
	}
	_ = bayar.Bayar(50000)

	fmt.Println(pemilik.Info())
	fmt.Println(dokter.Info())
	fmt.Println("Embedding:", kucing.InfoLengkap())
	fmt.Println("Komposisi:", iguana.Dasar().Info(), "|", iguana.InfoLengkap())
	fmt.Println(periksa.Info())
	fmt.Println(bayar.Info())
}