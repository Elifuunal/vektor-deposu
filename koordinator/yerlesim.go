package koordinator

import (
	"context" // Context
	"errors"  // New
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
	"vektordeposu/kumepb"
	"vektordeposu/vektor" // Sonuc
)

// Yerlesim, kayıtların hangi düğümlerde saklanacağına karar veren ve kayıtları
// o düğümlerden geri toplayan katmandır. İstemci sunucusu (sunucu.go) yalnızca
// bu arayüzü kullanmaktadır; kume.conf'taki YERLESIM değeriyle seçilmektedir:
//
//	YERLESIM=basit   BasitYerlesim (basit_yerlesim.go): hazır, geçici
//	YERLESIM=shard   ShardYerlesim (aşağıda): ★ sizin yazacağınız
type Yerlesim interface {
	// Ekle, kaydı R düğüme yazmaktadır. nil döndüyse kayıt R düğümde fsync ile
	// yazılmış ve katalog da diske fsync ile yazılmıştır ("OK bir sözdür").
	// Hatalar: ErrVar, ErrYetersizKopya.
	Ekle(ctx context.Context, id uint64, metin string, v []byte) error

	// Getir, kaydın metnini kopyaların bulunduğu düğümlerden okumaktadır.
	// Hatalar: ErrBulunamadi (katalogda yok), ErrErisilemez (bütün kopyalar ölü).
	Getir(ctx context.Context, id uint64) (string, error)

	// Sor, soru vektörüne en yakın k kaydı bulmaktadır. cevapVeren/sorgulanan,
	// istemciye "RESULTS n 4/5" biçiminde bildirilmektedir.
	Sor(ctx context.Context, v []byte, k int) (sonuclar []vektor.Sonuc, cevapVeren, sorgulanan int, err error)

	// Toplam, katalogdaki kayıt sayısıdır (STATS çıktısının TOPLAM satırı).
	Toplam() int
}

var (
	ErrVar           = errors.New("VAR")
	ErrYetersizKopya = errors.New("YETERSIZ_KOPYA")
	ErrBulunamadi    = errors.New("NOT_FOUND")
	ErrErisilemez    = errors.New("ERISILEMEZ")
	ErrYapilmadi     = errors.New("henüz yazılmadı")
)

// ★★★ BURADAN SONRASI SİZİN YAZACAĞINIZ KISIMDIR (Görev B: shard koordinasyonu) ★★★
//
// ShardYerlesim, kayıtları shard'lara bölmekte ve her shard'ı R düğümde
// saklamaktadır. Ayrıntılar ödev dokümanının "Görev B" bölümündedir. Özet:
//
//   - Shard haritası: hangi shard hangi düğümlerde? Shard sayısını, id → shard
//     eşlemesini ve yeni katılan düğümlerin nasıl kullanılacağını kurgulayınız.
//     Yük dengesi ölçütü: 10.000 ADD sonrasında her düğümdeki kayıt sayısı
//     ortalamanın ±%20'si içinde olmalıdır.
//   - Ekle: id katalogda varsa ErrVar. Aynı id için eşzamanlı iki Ekle'den yalnızca
//     biri başarılı olmalıdır. R düğüme Kaydet isteklerini PARALEL gönderiniz
//     (zaman aşımı 3 sn); başarısız olanların yerine başka canlı düğüm deneyiniz.
//     R onay toplanamazsa ErrYetersizKopya. R onay geldiyse katalog.log'a ekleyiniz
//     → fsync → nil.
//   - Katalog: katalog.log yalnızca sona ekleme ile yazılmaktadır, biçimi sizin
//     tasarımınızdır. Koordinatör kill -9 ile öldürülüp yeniden başlatıldığında
//     katalog diskten yüklenmelidir. Katalogda olmayan bir id, bir düğümde bulunsa
//     bile hiçbir cevapta görünmemelidir.
//   - Getir: kopyaları sırayla deneyiniz (canlılar önce, her biri 1 sn zaman aşımı).
//     Hiçbiri cevap vermezse ErrErisilemez.
//   - Sor: bütün canlı düğümlere PARALEL sorunuz (zaman aşımı 2 sn), sonuçları
//     birleştiriniz, aynı id'yi bir kez sayınız, katalogda olmayanları atınız,
//     en iyi k taneyi döndürünüz (vektor.EnIyiK hazırdır).
//
// Düğümlerin listesi ve onlara gRPC istemcisi kume.go'dadır:
// kume.CanliUyeler(), kume.Uye(id), kume.Istemci(id).

type ShardYerlesim struct {
	kume     *Kume
	kopya    int    // R
	veri     string // katalog.log'un klasörü
	katalog  map[uint64]katalogKaydi
	mu       sync.RWMutex
	bekleyen map[uint64]struct{}
	harita   shardHaritasi
}

// YeniShardYerlesim, katalogu diskten yükleyip yerleşimi hazırlamaktadır.
func YeniShardYerlesim(kume *Kume, kopya int, veri string) (*ShardYerlesim, error) {
	if err := os.MkdirAll(veri, 0750); err != nil {
		return nil, err
	}

	yol := filepath.Join(veri, "katalog.log")
	dosya, err := os.OpenFile(yol, os.O_CREATE|os.O_RDWR, 0640)
	if err != nil {
		return nil, err
	}
	defer dosya.Close()

	katalog, err := kataloguYukle(dosya)
	if err != nil {
		return nil, err
	}

	return &ShardYerlesim{
		kume:    kume,
		kopya:   kopya,
		veri:    veri,
		katalog: katalog,
		harita:  shardHaritasiniKur(katalog),
	}, nil
}

func (y *ShardYerlesim) Ekle(ctx context.Context, id uint64, metin string, v []byte) error {
	y.mu.Lock()
	if _, varMi := y.katalog[id]; varMi {
		y.mu.Unlock()
		return ErrVar
	}
	if _, suruyor := y.bekleyen[id]; suruyor {
		y.mu.Unlock()
		return ErrVar
	}
	if y.bekleyen == nil {
		y.bekleyen = make(map[uint64]struct{})
	}
	y.bekleyen[id] = struct{}{}
	y.mu.Unlock()

	defer func() {
		y.mu.Lock()
		delete(y.bekleyen, id)
		y.mu.Unlock()
	}()

	shard := kaydinShardi(id)
	dugumler, err := y.kopyalariYaz(ctx, shard, id, metin, v)
	if err != nil {
		return err
	}

	kayit := katalogKaydi{ID: id, Shard: shard, Dugumler: dugumler}
	y.mu.Lock()
	defer y.mu.Unlock()

	yol := filepath.Join(y.veri, "katalog.log")
	dosya, err := os.OpenFile(yol, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	defer dosya.Close()

	if err := katalogKaydiEkle(dosya, kayit); err != nil {
		return err
	}
	y.katalog[id] = kayit
	y.harita.kayitEkle(kayit)
	return nil
}

func (y *ShardYerlesim) Getir(ctx context.Context, id uint64) (string, error) {
	y.mu.RLock()
	kayit, varMi := y.katalog[id]
	y.mu.RUnlock()
	if !varMi {
		return "", ErrBulunamadi
	}

	canlilar := make(map[uint32]bool)
	for _, uye := range y.kume.CanliUyeler() {
		canlilar[uye.ID] = true
	}

	var canliKopyalar, digerKopyalar []uint32
	for _, dugumID := range kayit.Dugumler {
		if canlilar[dugumID] {
			canliKopyalar = append(canliKopyalar, dugumID)
		} else {
			digerKopyalar = append(digerKopyalar, dugumID)
		}
	}

	for _, dugumID := range append(canliKopyalar, digerKopyalar...) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		istemci, err := y.kume.Istemci(dugumID)
		if err != nil {
			continue
		}

		istekCtx, iptal := context.WithTimeout(ctx, time.Second)
		cevap, err := istemci.Getir(istekCtx, &kumepb.GetirIstek{Id: id})
		iptal()
		if err == nil && cevap.Bulundu {
			return cevap.Metin, nil
		}
	}

	return "", ErrErisilemez
}

func (y *ShardYerlesim) Sor(ctx context.Context, v []byte, k int) ([]vektor.Sonuc, int, int, error) {
	if k <= 0 {
		return nil, 0, 0, nil
	}

	canlilar := y.kume.CanliUyeler()
	type dugumCevabi struct {
		sonuclar []vektor.Sonuc
		err      error
	}
	cevaplar := make(chan dugumCevabi, len(canlilar))
	for _, uye := range canlilar {
		go func(dugumID uint32) {
			sonuclar, err := y.dugumdeAra(ctx, dugumID, v, uint32(k))
			cevaplar <- dugumCevabi{sonuclar: sonuclar, err: err}
		}(uye.ID)
	}

	tekil := make(map[uint64]vektor.Sonuc)
	cevapVeren := 0
	for range canlilar {
		cevap := <-cevaplar
		if cevap.err != nil {
			continue
		}
		cevapVeren++
		for _, sonuc := range cevap.sonuclar {
			eski, varMi := tekil[sonuc.ID]
			if !varMi || sonuc.Skor > eski.Skor {
				tekil[sonuc.ID] = sonuc
			}
		}
	}

	hepsi := make([]vektor.Sonuc, 0, len(tekil))
	for _, sonuc := range tekil {
		hepsi = append(hepsi, sonuc)
	}
	sort.Slice(hepsi, func(i, j int) bool {
		if hepsi[i].Skor == hepsi[j].Skor {
			return hepsi[i].ID < hepsi[j].ID
		}
		return hepsi[i].Skor > hepsi[j].Skor
	})
	return hepsi[:min(k, len(hepsi))], cevapVeren, len(canlilar), nil
}

func (y *ShardYerlesim) dugumdeAra(ctx context.Context, dugumID uint32, v []byte, k uint32) ([]vektor.Sonuc, error) {
	istemci, err := y.kume.Istemci(dugumID)
	if err != nil {
		return nil, err
	}
	ctx, iptal := context.WithTimeout(ctx, 2*time.Second)
	defer iptal()

	for sinir := k; ; sinir *= 2 {
		cevap, err := istemci.Ara(ctx, &kumepb.AraIstek{Vektor: v, K: sinir})
		if err != nil {
			return nil, err
		}

		sonuclar := make([]vektor.Sonuc, 0, k)
		y.mu.RLock()
		for _, kayit := range cevap.Sonuclar {
			if _, varMi := y.katalog[kayit.Id]; varMi {
				sonuclar = append(sonuclar, vektor.Sonuc{
					ID: kayit.Id, Skor: kayit.Skor, Metin: kayit.Metin,
				})
			}
			if uint32(len(sonuclar)) == k {
				break
			}
		}
		y.mu.RUnlock()

		if uint32(len(sonuclar)) == k ||
			uint64(len(cevap.Sonuclar)) < uint64(sinir) ||
			sinir > ^uint32(0)/2 {
			return sonuclar, nil
		}
		// Katalog dışı kayıtlar ilk sırayı doldurduysa daha geniş bir liste iste.
	}
}

func (y *ShardYerlesim) Toplam() int {
	y.mu.RLock()
	defer y.mu.RUnlock()
	return len(y.katalog)
}
