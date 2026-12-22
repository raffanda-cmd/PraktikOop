package klinik

import (
	"errors"
	"fmt"
	"strings"
)

type Pembayaran struct {
	id           string
	totalTagihan int
	terbayar     int
	lunas        bool
}

func NewPembayaran(id string, totalTagihan int) (*Pembayaran, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("ID pembayaran tidak boleh kosong")
	}
	if totalTagihan < 0 {
		return nil, errors.New("total tagihan tidak boleh negatif")
	}

	return &Pembayaran{
		id:           id,
		totalTagihan: totalTagihan,
		lunas:        totalTagihan == 0,
	}, nil
}

func (pb *Pembayaran) Bayar(nominal int) error {
	if nominal <= 0 {
		return errors.New("nominal pembayaran harus lebih dari 0")
	}
	pb.terbayar += nominal
	if pb.terbayar >= pb.totalTagihan {
		pb.lunas = true
	}
	return nil
}

func (pb Pembayaran) SisaTagihan() int {
	sisa := pb.totalTagihan - pb.terbayar
	if sisa < 0 {
		return 0
	}
	return sisa
}

func (pb Pembayaran) Lunas() bool {
	return pb.lunas
}

func (pb Pembayaran) Info() string {
	status := "Belum Lunas"
	if pb.lunas {
		status = "Lunas"
	}
	return fmt.Sprintf(
		"Pembayaran [%s] Tagihan: Rp%d | Terbayar: Rp%d | Sisa: Rp%d | %s",
		pb.id, pb.totalTagihan, pb.terbayar, pb.SisaTagihan(), status,
	)
}