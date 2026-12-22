package klinik

import (
	"errors"
	"fmt"
	"strings"
)

type Dokter struct {
	id           string
	nama         string
	spesialisasi string
	aktif        bool
}

func NewDokter(id, nama, spesialisasi string) (*Dokter, error) {
	id = strings.TrimSpace(id)
	nama = strings.TrimSpace(nama)
	spesialisasi = strings.TrimSpace(spesialisasi)

	if id == "" {
		return nil, errors.New("ID dokter tidak boleh kosong")
	}
	if nama == "" {
		return nil, errors.New("nama dokter tidak boleh kosong")
	}
	if spesialisasi == "" {
		spesialisasi = "Umum"
	}

	return &Dokter{
		id:           id,
		nama:         nama,
		spesialisasi: spesialisasi,
		aktif:        true,
	}, nil
}

func (d Dokter) ID() string {
	return d.id
}

func (d Dokter) Nama() string {
	return d.nama
}

func (d Dokter) Aktif() bool {
	return d.aktif
}

func (d *Dokter) UbahStatusAktif(aktif bool) {
	d.aktif = aktif
}

func (d Dokter) Info() string {
	status := "Aktif"
	if !d.aktif {
		status = "Nonaktif"
	}
	return fmt.Sprintf("[%s] drh. %s (%s) - %s", d.id, d.nama, d.spesialisasi, status)
}