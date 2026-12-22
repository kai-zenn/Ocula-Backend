package filestorage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// LocalFileStorage menyimpan file di folder lokal, termasuk volume Docker yang di-mount ke folder tersebut.
type LocalFileStorage struct {
	baseDir  string
	maxBytes int64
}

var _ IFileStorage = (*LocalFileStorage)(nil)

// NewLocalFileStorage membuat penyimpanan disk dengan batas ukuran per file.
func NewLocalFileStorage(baseDir string, maxBytes int64) *LocalFileStorage {
	return &LocalFileStorage{baseDir: filepath.Clean(baseDir), maxBytes: maxBytes}
}

// Save menulis file secara atomik: isi ditulis ke berkas sementara, di-sync, lalu di-rename ke path final.
// Jika gagal di tengah jalan, berkas sementara dihapus sehingga path final tidak pernah berisi file setengah jadi.
func (s *LocalFileStorage) Save(ctx context.Context, key string, src io.Reader) (int64, error) {
	final, err := s.resolve(key)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o750); err != nil {
		return 0, fmt.Errorf("filestorage: buat folder: %w", err)
	}

	tmp := final + ".tmp-" + uuid.NewString()
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return 0, fmt.Errorf("filestorage: buka berkas sementara: %w", err)
	}

	// Dibaca hingga maxBytes+1 agar kelebihan satu byte pun terdeteksi.
	written, err := io.Copy(f, io.LimitReader(ctxReader{ctx: ctx, r: src}, s.maxBytes+1))
	if err == nil && written > s.maxBytes {
		err = ErrFileTooLarge
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return 0, err
	}

	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(tmp)
		return 0, fmt.Errorf("filestorage: pindahkan berkas: %w", err)
	}
	return written, nil
}

// Open membuka file untuk dibaca. Error membungkus fs.ErrNotExist jika file tidak ada.
func (s *LocalFileStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	full, err := s.resolve(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if err != nil {
		return nil, fmt.Errorf("filestorage: buka berkas: %w", err)
	}
	return f, nil
}

// Delete menghapus file. Jika file sudah tidak ada, tidak dianggap error.
func (s *LocalFileStorage) Delete(_ context.Context, key string) error {
	full, err := s.resolve(key)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("filestorage: hapus berkas: %w", err)
	}
	return nil
}

// resolve mengubah key relatif menjadi path absolut di dalam baseDir dan menolak key yang keluar dari folder tersebut.
func (s *LocalFileStorage) resolve(key string) (string, error) {
	if key == "" {
		return "", errors.New("filestorage: key kosong")
	}
	full := filepath.Join(s.baseDir, filepath.FromSlash(key))
	if !strings.HasPrefix(full, s.baseDir+string(filepath.Separator)) {
		return "", errors.New("filestorage: key berada di luar folder penyimpanan")
	}
	return full, nil
}

// ctxReader memeriksa pembatalan konteks di setiap pembacaan sehingga salinan berhenti saat request dibatalkan.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}
