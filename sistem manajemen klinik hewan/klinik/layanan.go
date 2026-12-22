package klinik

import (
	"errors"
	"fmt"
	"strings"
)

type Layanan struct {
	kode  string
	nama  string
	tarif int
}

func NewLayanan(kode, nama string, tarif int) (*Layanan, error) {
	kode = strings.TrimSpace(kode)
	nama = strings.TrimSpace(nama)

	if kode == "" {
		return nil, errors.New("kode layanan tidak boleh kosong")
	}
	if nama == "" {
		return nil, errors.New("nama layanan tidak boleh kosong")
	}
	if tarif < 0 {
		return nil, errors.New("tarif layanan tidak boleh negatif")
	}

	return &Layanan{kode: kode, nama: nama, tarif: tarif}, nil
}

func (l Layanan) Kode() string {
	return l.kode
}

func (l Layanan) Nama() string {
	return l.nama
}

func (l Layanan) Tarif() int {
	return l.tarif
}

func (l *Layanan) UbahTarif(tarifBaru int) error {
	if tarifBaru < 0 {
		return errors.New("tarif layanan tidak boleh negatif")
	}
	l.tarif = tarifBaru
	return nil
}

func (l Layanan) Info() string {
	return fmt.Sprintf("[%s] %s - Rp%d", l.kode, l.nama, l.tarif)
}