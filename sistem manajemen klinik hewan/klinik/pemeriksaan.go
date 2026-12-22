package klinik

import (
	"errors"
	"fmt"
	"strings"
)

type Pemeriksaan struct {
	id       string
	hewan    *Hewan
	dokter   *Dokter
	keluhan  string
	diagnosa string
	layanan  []*Layanan
	selesai  bool
}

func NewPemeriksaan(id string, hewan *Hewan, dokter *Dokter, keluhan string) (*Pemeriksaan, error) {
	id = strings.TrimSpace(id)
	keluhan = strings.TrimSpace(keluhan)

	if id == "" {
		return nil, errors.New("ID pemeriksaan tidak boleh kosong")
	}
	if hewan == nil || dokter == nil {
		return nil, errors.New("pemeriksaan harus memiliki hewan dan dokter")
	}
	if !dokter.Aktif() {
		return nil, errors.New("dokter sedang tidak aktif")
	}
	if keluhan == "" {
		return nil, errors.New("keluhan tidak boleh kosong")
	}

	return &Pemeriksaan{
		id:      id,
		hewan:   hewan,
		dokter:  dokter,
		keluhan: keluhan,
	}, nil
}

func (p *Pemeriksaan) TambahLayanan(l *Layanan) error {
	if p.selesai {
		return errors.New("pemeriksaan sudah selesai, layanan tidak bisa ditambah")
	}
	if l == nil {
		return errors.New("layanan tidak boleh kosong")
	}
	p.layanan = append(p.layanan, l)
	return nil
}

func (p *Pemeriksaan) TotalBiaya() int {
	total := 0
	for _, l := range p.layanan {
		total += l.Tarif()
	}
	return total
}

func (p *Pemeriksaan) Selesaikan(diagnosa string) error {
	diagnosa = strings.TrimSpace(diagnosa)
	if diagnosa == "" {
		return errors.New("diagnosa tidak boleh kosong ketika pemeriksaan diselesaikan")
	}
	p.diagnosa = diagnosa
	p.selesai = true
	return nil
}

func (p Pemeriksaan) Info() string {
	diag := p.diagnosa
	if diag == "" {
		diag = "(belum diisi)"
	}
	return fmt.Sprintf(
		"Pemeriksaan [%s]\n  Hewan   : %s\n  Dokter  : %s\n  Keluhan : %s\n  Diagnosa: %s\n  Biaya   : Rp%d",
		p.id, p.hewan.Info(), p.dokter.Info(), p.keluhan, diag, p.TotalBiaya(),
	)
}