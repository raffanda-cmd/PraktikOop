package klinik

import (
	"errors"
	"fmt"
	"strings"
)

type Hewan struct {
	id    string
	nama  string
	jenis string
	umur  int
}

func NewHewan(id, nama, jenis string, umur int) (*Hewan, error) {
	id = strings.TrimSpace(id)
	nama = strings.TrimSpace(nama)
	jenis = strings.TrimSpace(jenis)

	if id == "" {
		return nil, errors.New("ID hewan tidak boleh kosong")
	}
	if nama == "" {
		return nil, errors.New("nama hewan tidak boleh kosong")
	}
	if jenis == "" {
		return nil, errors.New("jenis hewan tidak boleh kosong")
	}
	if umur < 0 {
		return nil, errors.New("umur hewan tidak boleh negatif")
	}

	return &Hewan{
		id:    id,
		nama:  nama,
		jenis: jenis,
		umur:  umur,
	}, nil
}

func (h Hewan) ID() string {
	return h.id
}

func (h Hewan) Nama() string {
	return h.nama
}

func (h *Hewan) UbahUmur(umurBaru int) error {
	if umurBaru < 0 {
		return errors.New("umur hewan tidak boleh negatif")
	}
	h.umur = umurBaru
	return nil
}

func (h Hewan) Info() string {
	return fmt.Sprintf("[%s] %s (%s) - Umur: %d bln", h.id, h.nama, h.jenis, h.umur)
}

// Embedding: field & method Hewan ter-promote
type HewanPeliharaan struct {
	*Hewan
	ras string
}

func NewHewanPeliharaan(id, nama, jenis string, umur int, ras string) (*HewanPeliharaan, error) {
	h, err := NewHewan(id, nama, jenis, umur)
	if err != nil {
		return nil, err
	}
	ras = strings.TrimSpace(ras)
	if ras == "" {
		ras = "Campuran"
	}
	return &HewanPeliharaan{Hewan: h, ras: ras}, nil
}

func (hp HewanPeliharaan) InfoLengkap() string {
	return fmt.Sprintf("%s | Ras: %s", hp.Info(), hp.ras)
}

// Komposisi eksplisit: field biasa (bukan embedding)
type HewanEksotis struct {
	dasar   *Hewan
	habitat string
}

func NewHewanEksotis(id, nama, jenis string, umur int, habitat string) (*HewanEksotis, error) {
	h, err := NewHewan(id, nama, jenis, umur)
	if err != nil {
		return nil, err
	}
	habitat = strings.TrimSpace(habitat)
	if habitat == "" {
		habitat = "Tidak diketahui"
	}
	return &HewanEksotis{dasar: h, habitat: habitat}, nil
}

func (he HewanEksotis) Dasar() *Hewan {
	return he.dasar
}

func (he HewanEksotis) InfoLengkap() string {
	return fmt.Sprintf("%s | Habitat: %s", he.dasar.Info(), he.habitat)
}