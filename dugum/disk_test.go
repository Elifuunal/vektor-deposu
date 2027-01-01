package dugum

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"vektordeposu/vektor"
)

// araTestVektor, tohuma göre hep aynı birim vektörü üretir.
func araTestVektor(tohum uint64) []float32 {
	r := rand.New(rand.NewPCG(tohum, 42))
	v := make([]float32, vektor.Boyut)
	var t float64
	for i := range v {
		x := r.NormFloat64()
		v[i] = float32(x)
		t += x * x
	}
	boy := float32(math.Sqrt(t))
	for i := range v {
		v[i] /= boy
	}
	return v
}

func testMetin(id uint64) string { return fmt.Sprintf("metin-%d", id) }

func testAc(t *testing.T, klasor string) *DiskDepo {
	t.Helper()
	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func testKaydet(t *testing.T, d Depo, id uint64) {
	t.Helper()
	if err := d.Kaydet(id, testMetin(id), vektor.Kodla(araTestVektor(id))); err != nil {
		t.Fatal(err)
	}
}

// topluYaz, 1..n id'li kayıtları fsync'siz, doğrudan dosya biçiminde yazar.
// Büyütme sınırına binlerce fsync yapmadan yaklaşmak içindir.
func topluYaz(t *testing.T, klasor string, n int) {
	t.Helper()
	mf, err := os.Create(filepath.Join(klasor, "metin.dat"))
	if err != nil {
		t.Fatal(err)
	}
	defer mf.Close()
	vf, err := os.Create(filepath.Join(klasor, "vektor.dat"))
	if err != nil {
		t.Fatal(err)
	}
	defer vf.Close()
	mw, vw := bufio.NewWriter(mf), bufio.NewWriter(vf)
	for id := uint64(1); id <= uint64(n); id++ {
		m := []byte(testMetin(id))
		var bas [metinBaslik]byte
		binary.LittleEndian.PutUint64(bas[0:], id)
		binary.LittleEndian.PutUint32(bas[8:], uint32(len(m)))
		binary.LittleEndian.PutUint32(bas[12:], crc32.ChecksumIEEE(m))
		mw.Write(bas[:])
		mw.Write(m)
		vw.Write(bas[:8])
		vw.Write(vektor.Kodla(araTestVektor(id)))
	}
	// bufio ilk yazma hatasını saklar ve Flush'ta döndürür.
	if err := mw.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := vw.Flush(); err != nil {
		t.Fatal(err)
	}
}

// Ara, hazır BellekDepo ile aynı sonucu vermeli; kapatıp açınca da değişmemeli.
func TestAraBellekDepoIleAyni(t *testing.T) {
	klasor := t.TempDir()
	d := testAc(t, klasor)
	b := YeniBellekDepo()
	for id := uint64(1); id <= 200; id++ {
		testKaydet(t, d, id)
		testKaydet(t, b, id)
	}
	karsilastir := func() {
		t.Helper()
		for q := uint64(1000); q < 1010; q++ {
			sorgu := araTestVektor(q)
			bek, _ := b.Ara(sorgu, 10)
			son, err := d.Ara(sorgu, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(son) != len(bek) {
				t.Fatalf("%d sonuç geldi, %d bekleniyordu", len(son), len(bek))
			}
			for i := range bek {
				if son[i].ID != bek[i].ID || son[i].Metin != bek[i].Metin {
					t.Fatalf("sorgu %d, sıra %d: %+v, beklenen %+v", q, i, son[i], bek[i])
				}
			}
		}
	}
	karsilastir()
	if err := d.Kapat(); err != nil {
		t.Fatal(err)
	}
	d = testAc(t, klasor)
	defer d.Kapat()
	karsilastir()
}

func TestKaydetIdempotent(t *testing.T) {
	d := testAc(t, t.TempDir())
	defer d.Kapat()
	testKaydet(t, d, 7)
	metinSon, vektorSon := d.metinSon, d.vektorSon
	testKaydet(t, d, 7)
	if d.metinSon != metinSon || d.vektorSon != vektorSon {
		t.Fatal("aynı id ikinci kez diske yazıldı")
	}
	if d.Sayi() != 1 {
		t.Fatalf("Sayi=%d, beklenen 1", d.Sayi())
	}
}

// Ara'lar sürerken Kaydet 64 MB sınırını aşar; eşleme o sırada büyütülür.
// Asıl değeri -race ile çalıştırıldığında ortaya çıkar.
func TestEszamanliAraVeBuyutme(t *testing.T) {
	klasor := t.TempDir()
	n := ilkKapasite/vektorKayit - 5 // sınıra 5 kayıt kala
	topluYaz(t, klasor, n)
	d := testAc(t, klasor)
	defer d.Kapat()
	if len(d.esleme) != ilkKapasite {
		t.Fatalf("ilk eşleme %d bayt, beklenen %d", len(d.esleme), ilkKapasite)
	}

	dur := make(chan struct{})
	var wg sync.WaitGroup
	for g := uint64(0); g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sorgu := araTestVektor(1_000_000 + g)
			for {
				select {
				case <-dur:
					return
				default:
				}
				son, err := d.Ara(sorgu, 10)
				if err != nil || len(son) != 10 {
					t.Errorf("Ara: %d sonuç, hata: %v", len(son), err)
					return
				}
				for _, s := range son {
					if s.Metin != testMetin(s.ID) {
						t.Errorf("id %d için yanlış metin: %q", s.ID, s.Metin)
						return
					}
				}
			}
		}()
	}

	for i := 1; i <= 15; i++ {
		id := uint64(n + i)
		if err := d.Kaydet(id, testMetin(id), vektor.Kodla(araTestVektor(id))); err != nil {
			t.Errorf("Kaydet: %v", err)
			break
		}
		// Kaydet döndüyse kayıt hemen bulunmalı.
		son, err := d.Ara(araTestVektor(id), 1)
		if err != nil || len(son) != 1 || son[0].ID != id {
			t.Errorf("yeni kayıt %d bulunamadı: %+v, hata: %v", id, son, err)
			break
		}
	}
	close(dur)
	wg.Wait()

	if len(d.esleme) != 2*ilkKapasite {
		t.Fatalf("eşleme %d bayt, beklenen %d", len(d.esleme), 2*ilkKapasite)
	}
}

// Metni kaybolmuş vektör aramada görünmemeli; id yeniden kaydedilebilmeli ve
// sonuçlarda bir kez çıkmalı.
func TestYetimVektor(t *testing.T) {
	klasor := t.TempDir()
	d := testAc(t, klasor)
	testKaydet(t, d, 1)
	kesim := d.metinSon
	testKaydet(t, d, 2)
	d.Kapat()
	if err := os.Truncate(filepath.Join(klasor, "metin.dat"), kesim); err != nil {
		t.Fatal(err)
	}

	d = testAc(t, klasor)
	defer d.Kapat()
	if d.Sayi() != 1 {
		t.Fatalf("Sayi=%d, beklenen 1", d.Sayi())
	}
	son, err := d.Ara(araTestVektor(2), 10)
	if err != nil || len(son) != 1 || son[0].ID != 1 {
		t.Fatalf("yetim vektör atlanmadı: %+v, hata: %v", son, err)
	}
	testKaydet(t, d, 2)
	if m, ok, err := d.Getir(2); err != nil || !ok || m != testMetin(2) {
		t.Fatalf("Getir(2): %q %v %v", m, ok, err)
	}
	son, err = d.Ara(araTestVektor(2), 10)
	if err != nil || len(son) != 2 || son[0].ID != 2 || son[1].ID != 1 {
		t.Fatalf("beklenen id'ler 2, 1; gelen: %+v, hata: %v", son, err)
	}
}

// Çökmede yarım kalan son vektör kaydı açılışta kesilmeli.
func TestYarimVektorKesilir(t *testing.T) {
	klasor := t.TempDir()
	d := testAc(t, klasor)
	testKaydet(t, d, 1)
	testKaydet(t, d, 2)
	d.Kapat()
	yol := filepath.Join(klasor, "vektor.dat")
	if err := os.Truncate(yol, 2*vektorKayit-100); err != nil {
		t.Fatal(err)
	}
	d = testAc(t, klasor)
	defer d.Kapat()
	st, err := os.Stat(yol)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != vektorKayit || d.Sayi() != 1 {
		t.Fatalf("boy=%d Sayi=%d, beklenen %d ve 1", st.Size(), d.Sayi(), vektorKayit)
	}
	testKaydet(t, d, 2)
	if d.Sayi() != 2 {
		t.Fatalf("Sayi=%d, beklenen 2", d.Sayi())
	}
}
