package filestorage

import (
	"context"
	"errors"
	"io"
)

// ErrFileTooLarge dikembalikan saat isi file melebihi batas ukuran yang dikonfigurasi.
var ErrFileTooLarge = errors.New("filestorage: file melebihi batas ukuran")

// IFileStorage mendefinisikan penyimpanan file lampiran.
// Implementasi saat ini berbasis disk lokal. Antarmuka ini memudahkan pindah ke penyimpanan lain nanti.
type IFileStorage interface {
	// Save menulis isi src ke key, lalu mengembalikan ukuran yang benar-benar tersimpan.
	Save(ctx context.Context, key string, src io.Reader) (sizeBytes int64, err error)
	// Open membuka file untuk dibaca. Error membungkus fs.ErrNotExist jika file tidak ada.
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete menghapus file. Error fs.ErrNotExist diabaikan.
	Delete(ctx context.Context, key string) error
}
