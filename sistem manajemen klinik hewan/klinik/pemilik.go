package klinik

import (
	"errors"
	"fmt"
	"strings"
)

type Pemilik struct {
	id      string
	nama    string
	telepon string
	alamat  string
}

func NewPemilik(id, nama, telepon, alamat string) (*Pemilik, error) {
	id = strings.TrimSpace(id)
	nama = strings.TrimSpace(nama)
	telepon = strings.TrimSpace(telepon)
	alamat = strings.TrimSpace(alamat)

	if id == "" {
		return nil, errors.New("ID pemilik tidak boleh kosong")
	}
	if nama == "" {
		return nil, errors.New("nama pemilik tidak boleh kosong")
	}
	if telepon == "" {
		return nil, errors.New("nomor telepon tidak boleh kosong")
	}

	return &Pemilik{
		id:      id,
		nama:    nama,
		telepon: telepon,
		alamat:  alamat,
	}, nil
}

func (p Pemilik) ID() string {
	return p.id
}

func (p Pemilik) Nama() string {
	return p.nama
}

func (p *Pemilik) UbahTelepon(teleponBaru string) error {
	teleponBaru = strings.TrimSpace(teleponBaru)
	if teleponBaru == "" {
		return errors.New("nomor telepon tidak boleh kosong")
	}
	p.telepon = teleponBaru
	return nil
}

func (p Pemilik) Info() string {
	return fmt.Sprintf("[%s] %s | Telp: %s | Alamat: %s", p.id, p.nama, p.telepon, p.alamat)
}