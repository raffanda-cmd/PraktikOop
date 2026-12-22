package klinik

import "testing"

func TestNewPemilikValidasi(t *testing.T) {
	if _, err := NewPemilik("", "Raffanda", "08123", "Bogor"); err == nil {
		t.Fatal("diharapkan error untuk ID pemilik kosong")
	}
	if _, err := NewPemilik("P-01", "", "08123", "Bogor"); err == nil {
		t.Fatal("diharapkan error untuk nama pemilik kosong")
	}
	if _, err := NewPemilik("P-01", "Raffanda", "", "Bogor"); err == nil {
		t.Fatal("diharapkan error untuk telepon kosong")
	}

	p, err := NewPemilik("P-01", "Raffanda", "08123", "Bogor")
	if err != nil {
		t.Fatalf("tidak diharapkan error: %v", err)
	}
	if err := p.UbahTelepon(" "); err == nil {
		t.Fatal("diharapkan error saat mengubah telepon menjadi kosong")
	}
	if err := p.UbahTelepon("08999"); err != nil {
		t.Fatalf("gagal ubah telepon: %v", err)
	}
}

func TestHewanDanVarian(t *testing.T) {
	if _, err := NewHewan("H-01", "Mochi", "Kucing", -1); err == nil {
		t.Fatal("diharapkan error untuk umur negatif")
	}

	hp, err := NewHewanPeliharaan("H-01", "Mochi", "Kucing", 12, "Persia")
	if err != nil {
		t.Fatalf("gagal buat HewanPeliharaan: %v", err)
	}
	if hp.ID() != "H-01" {
		t.Fatalf("promoted ID salah: got %s, want H-01", hp.ID())
	}
	if err := hp.UbahUmur(-3); err == nil {
		t.Fatal("diharapkan error saat UbahUmur negatif")
	}
	if err := hp.UbahUmur(14); err != nil {
		t.Fatalf("gagal UbahUmur: %v", err)
	}

	he, err := NewHewanEksotis("H-02", "Rex", "Reptil", 24, "Hutan Tropis")
	if err != nil {
		t.Fatalf("gagal buat HewanEksotis: %v", err)
	}
	if he.Dasar() == nil || he.Dasar().ID() != "H-02" {
		t.Fatal("komposisi eksplisit Dasar() tidak sesuai")
	}
}

func TestPemeriksaanAturanBisnis(t *testing.T) {
	dokter, err := NewDokter("D-01", "Ayu", "Umum")
	if err != nil {
		t.Fatalf("gagal buat dokter: %v", err)
	}
	hewan, err := NewHewan("H-01", "Mochi", "Kucing", 12)
	if err != nil {
		t.Fatalf("gagal buat hewan: %v", err)
	}

	dokter.UbahStatusAktif(false)
	if _, err := NewPemeriksaan("PM-01", hewan, dokter, "Batuk"); err == nil {
		t.Fatal("diharapkan error saat dokter nonaktif")
	}

	dokter.UbahStatusAktif(true)
	pm, err := NewPemeriksaan("PM-01", hewan, dokter, "Batuk")
	if err != nil {
		t.Fatalf("gagal buat pemeriksaan: %v", err)
	}

	layanan, err := NewLayanan("L-01", "Konsultasi", 75000)
	if err != nil {
		t.Fatalf("gagal buat layanan: %v", err)
	}
	if err := pm.TambahLayanan(layanan); err != nil {
		t.Fatalf("gagal tambah layanan: %v", err)
	}
	if pm.TotalBiaya() != 75000 {
		t.Fatalf("total biaya salah: got %d, want 75000", pm.TotalBiaya())
	}

	if err := pm.Selesaikan(""); err == nil {
		t.Fatal("diharapkan error saat diagnosa kosong")
	}
	if err := pm.Selesaikan("ISPA ringan"); err != nil {
		t.Fatalf("gagal menyelesaikan pemeriksaan: %v", err)
	}
	if err := pm.TambahLayanan(layanan); err == nil {
		t.Fatal("diharapkan error menambah layanan setelah pemeriksaan selesai")
	}
}

func TestPembayaranAlurPelunasan(t *testing.T) {
	if _, err := NewPembayaran("BY-01", -1000); err == nil {
		t.Fatal("diharapkan error untuk tagihan negatif")
	}

	pb, err := NewPembayaran("BY-01", 100000)
	if err != nil {
		t.Fatalf("gagal buat pembayaran: %v", err)
	}
	if err := pb.Bayar(0); err == nil {
		t.Fatal("diharapkan error untuk nominal bayar <= 0")
	}
	if err := pb.Bayar(40000); err != nil {
		t.Fatalf("gagal bayar cicilan: %v", err)
	}
	if pb.Lunas() || pb.SisaTagihan() != 60000 {
		t.Fatalf("status/sisa tidak sesuai: lunas=%v sisa=%d", pb.Lunas(), pb.SisaTagihan())
	}

	if err := pb.Bayar(60000); err != nil {
		t.Fatalf("gagal pelunasan: %v", err)
	}
	if !pb.Lunas() || pb.SisaTagihan() != 0 {
		t.Fatalf("seharusnya lunas dengan sisa 0: lunas=%v sisa=%d", pb.Lunas(), pb.SisaTagihan())
	}
}