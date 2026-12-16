package koordinator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type katalogKaydi struct {
	ID       uint64   `json:"id"`
	Shard    uint32   `json:"shard"`
	Dugumler []uint32 `json:"dugumler"`
}

// kataloguYukle, yeni açılmış katalog dosyasını başından okur.
func kataloguYukle(dosya *os.File) (map[uint64]katalogKaydi, error) {
	katalog := make(map[uint64]katalogKaydi)
	okuyucu := bufio.NewReader(dosya)
	var saglamBoyut int64

	for {
		satir, err := okuyucu.ReadBytes('\n')
		if err == io.EOF {
			if len(satir) == 0 {
				return katalog, nil
			}
			// Satır sonu eksikse son kayıt yarım yazılmıştır.
			if err := dosya.Truncate(saglamBoyut); err != nil {
				return nil, fmt.Errorf("yarım katalog kaydını kes: %w", err)
			}
			if err := dosya.Sync(); err != nil {
				return nil, fmt.Errorf("katalogu diske eşitle: %w", err)
			}
			return katalog, nil
		}
		if err != nil {
			return nil, fmt.Errorf("katalogu oku: %w", err)
		}

		var kayit katalogKaydi
		if err := json.Unmarshal(satir, &kayit); err != nil {
			return nil, fmt.Errorf("katalog ofset %d: %w", saglamBoyut, err)
		}
		katalog[kayit.ID] = kayit
		saglamBoyut += int64(len(satir))
	}
}

// katalogKaydiEkle, O_APPEND ile açılmış kataloğa tek kayıt ekler.
// Çağıran, katalog yazmalarını aynı kilitle sıraya koymalıdır.
func katalogKaydiEkle(dosya *os.File, kayit katalogKaydi) error {
	satir, err := json.Marshal(kayit)
	if err != nil {
		return fmt.Errorf("katalog kaydını kodla: %w", err)
	}
	satir = append(satir, '\n')

	bilgi, err := dosya.Stat()
	if err != nil {
		return fmt.Errorf("katalog boyutunu oku: %w", err)
	}

	_, yazmaHatasi := dosya.Write(satir)
	if yazmaHatasi == nil {
		yazmaHatasi = dosya.Sync()
	}
	if yazmaHatasi == nil {
		return nil
	}

	if err := dosya.Truncate(bilgi.Size()); err != nil {
		return fmt.Errorf("katalog kaydı yazılamadı: %w, eski boyuta dönülemedi: %w", yazmaHatasi, err)
	}
	if err := dosya.Sync(); err != nil {
		return fmt.Errorf("katalog kaydı yazılamadı: %w, geri alma diske eşitlenemedi: %w", yazmaHatasi, err)
	}
	return fmt.Errorf("katalog kaydı yazılamadı: %w", yazmaHatasi)
}
