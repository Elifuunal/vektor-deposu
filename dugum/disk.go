package dugum

// DiskDepo: kayıtları diske yazan depo.
//
// Bu dosya iki parçaya bölünmüştür:
//
//	disk.go      (bu dosya) Görev 1: dosya biçimleri, Kaydet, kurtarma, Getir.
//	             Buradaki sürüm, 2. görevin test edilebilmesi için yazılmış
//	             SADE bir sürümdür; 1. görevi yapan arkadaş kendi sürümünü koyabilir.
//	             2. görevin ondan beklediği tek şey: Kaydet'in sonunda
//	             d.vektorEklendi(...) çağrılması (aşağıya bakınız).
//	disk_ara.go  Görev 2: mmap ile eşleme, eşlemenin büyütülmesi, Ara, kilitler.
//
// DOSYALAR (ikisi de yalnızca sona ekleme ile yazılır, little-endian):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)

import (
	"encoding/binary" // LittleEndian
	"errors"          // New
	"hash/crc32"      // ChecksumIEEE
	"os"              // OpenFile, File
	"path/filepath"   // Join
	"sync"            // Mutex, RWMutex
	"sync/atomic"     // Int64

	"vektordeposu/vektor" // Bayt
)

const (
	metinBaslik = 8 + 4 + 4       // id + uzunluk + crc32
	vektorKayit = 8 + vektor.Bayt // 1544
)

type DiskDepo struct {
	klasor string

	// yazMu, Kaydet çağrılarını sıraya koyar: aynı anda iki Kaydet dosyanın
	// sonuna karışık yazmasın. Ara bu kilidi HİÇ almaz, bu yüzden fsync
	// sürerken bile arama yapılabilir.
	yazMu sync.Mutex

	metinF    *os.File
	vektorF   *os.File
	metinSon  int64 // metin.dat'ın sonu (yalnızca yazMu altında değişir)
	vektorSon int64 // vektor.dat'ın sonu (yalnızca yazMu altında değişir)

	// Görev 2'nin kilitleri ve paylaşılan durum (ayrıntı: disk_ara.go):
	//
	//	eslemeMu: yalnızca 'esleme'yi korur. Ara tarama boyunca RLock tutar;
	//	          eşleme büyütülürken (munmap+mmap) Lock alınır. Nadirdir.
	//	haritaMu: ofset ve vektorVar haritalarını korur; hep çok kısa tutulur.
	//	adet:     atomik sayaç; Ara'nın okuyacağı TAM kayıt sayısı.
	eslemeMu  sync.RWMutex
	esleme    []byte // mmap edilmiş bölge
	haritaMu  sync.RWMutex
	ofset     map[uint64]int64 // id → metin.dat'taki kaydın başı
	vektorVar map[uint64]bool  // vektor.dat'ta vektörü olan id'ler (= tamamlanmış kayıtlar)
	adet      atomic.Int64
}

// AcDiskDepo, dosyaları açar (yoksa oluşturur), kurtarma yapar ve vektor.dat'ı eşler.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return nil, err
	}
	d := &DiskDepo{
		klasor:    klasor,
		ofset:     map[uint64]int64{},
		vektorVar: map[uint64]bool{},
	}
	var err error
	if d.metinF, err = os.OpenFile(filepath.Join(klasor, "metin.dat"), os.O_RDWR|os.O_CREATE, 0o644); err != nil {
		return nil, err
	}
	if d.vektorF, err = os.OpenFile(filepath.Join(klasor, "vektor.dat"), os.O_RDWR|os.O_CREATE, 0o644); err != nil {
		d.metinF.Close()
		return nil, err
	}
	if err := d.metinKurtar(); err != nil {
		d.Kapat()
		return nil, err
	}
	if err := d.vektorKurtar(); err != nil {
		d.Kapat()
		return nil, err
	}
	// Görev 2: vektor.dat'ı belleğe eşle ve hangi id'lerin vektörü olduğunu oku.
	if err := d.ilkEsleme(); err != nil {
		d.Kapat()
		return nil, err
	}
	return d, nil
}

// metinKurtar: metin.dat'ı baştan okur, CRC'yi doğrular, sondaki yarım/bozuk
// kaydı ftruncate ile keser. (Görev 1 — sade sürüm.)
func (d *DiskDepo) metinKurtar() error {
	st, err := d.metinF.Stat()
	if err != nil {
		return err
	}
	boy := st.Size()
	var bas [metinBaslik]byte
	var o int64
	for o+metinBaslik <= boy {
		if _, err := d.metinF.ReadAt(bas[:], o); err != nil { // → pread64
			return err
		}
		id := binary.LittleEndian.Uint64(bas[0:])
		n := int64(binary.LittleEndian.Uint32(bas[8:]))
		crc := binary.LittleEndian.Uint32(bas[12:])
		if o+metinBaslik+n > boy {
			break // yarım kayıt
		}
		m := make([]byte, n)
		if _, err := d.metinF.ReadAt(m, o+metinBaslik); err != nil {
			return err
		}
		if crc32.ChecksumIEEE(m) != crc {
			break // bozuk kayıt: buradan sonrasını kes
		}
		d.ofset[id] = o // aynı id iki kez varsa sonuncusu geçerli
		o += metinBaslik + n
	}
	if o != boy {
		if err := d.metinF.Truncate(o); err != nil { // → ftruncate
			return err
		}
	}
	d.metinSon = o
	return nil
}

// vektorKurtar: vektor.dat boyu 1544'ün katı değilse sondaki yarım kaydı keser.
func (d *DiskDepo) vektorKurtar() error {
	st, err := d.vektorF.Stat()
	if err != nil {
		return err
	}
	boy := st.Size()
	tam := boy - boy%vektorKayit
	if tam != boy {
		if err := d.vektorF.Truncate(tam); err != nil { // → ftruncate
			return err
		}
	}
	d.vektorSon = tam
	return nil
}

// Kaydet: 1) metin.dat + fsync  2) vektor.dat + fsync  3) bellekteki durumu güncelle.
func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	if len(v) != vektor.Bayt {
		return vektor.ErrBoyut
	}
	d.yazMu.Lock()
	defer d.yazMu.Unlock()

	// vektorVar yalnızca yazMu altındayken değiştiği için burada okumak güvenli.
	if d.vektorVar[id] {
		return nil // idempotent
	}

	// 1) metin.dat
	m := []byte(metin)
	kayit := make([]byte, metinBaslik+len(m))
	binary.LittleEndian.PutUint64(kayit[0:], id)
	binary.LittleEndian.PutUint32(kayit[8:], uint32(len(m)))
	binary.LittleEndian.PutUint32(kayit[12:], crc32.ChecksumIEEE(m))
	copy(kayit[metinBaslik:], m)
	metinOfset := d.metinSon
	if err := d.sonaYaz(d.metinF, &d.metinSon, kayit); err != nil {
		return err
	}

	// 2) vektor.dat
	vk := make([]byte, vektorKayit)
	binary.LittleEndian.PutUint64(vk[0:], id)
	copy(vk[8:], v)
	if err := d.sonaYaz(d.vektorF, &d.vektorSon, vk); err != nil {
		return err
	}

	// 3) Görev 2: kayıt artık diskte; Ara'nın görebilmesi için durumu güncelle
	// (gerekirse eşlemeyi büyütür).
	return d.vektorEklendi(id, metinOfset)
}

// sonaYaz: kaydı dosyanın sonuna yazar ve fsync yapar. Hata olursa dosyayı
// eski boyuna geri keser; böylece sonraki kayıtlar kaymaz.
func (d *DiskDepo) sonaYaz(f *os.File, son *int64, b []byte) error {
	if _, err := f.WriteAt(b, *son); err != nil { // → pwrite64
		f.Truncate(*son)
		return err
	}
	if err := f.Sync(); err != nil { // → fsync
		f.Truncate(*son)
		return err
	}
	*son += int64(len(b))
	return nil
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	d.haritaMu.RLock()
	o, ok := d.ofset[id]
	ok = ok && d.vektorVar[id]
	d.haritaMu.RUnlock()
	if !ok {
		return "", false, nil
	}
	m, err := d.metinOku(o)
	if err != nil {
		return "", false, err
	}
	return m, true, nil
}

// metinOku: metin.dat'ta o ofsetteki kaydın metnini pread ile okur.
func (d *DiskDepo) metinOku(o int64) (string, error) {
	var bas [metinBaslik]byte
	if _, err := d.metinF.ReadAt(bas[:], o); err != nil { // → pread64
		return "", err
	}
	n := binary.LittleEndian.Uint32(bas[8:])
	m := make([]byte, n)
	if _, err := d.metinF.ReadAt(m, o+metinBaslik); err != nil {
		return "", err
	}
	if crc32.ChecksumIEEE(m) != binary.LittleEndian.Uint32(bas[12:]) {
		return "", errors.New("metin.dat: crc uyuşmuyor")
	}
	return string(m), nil
}

func (d *DiskDepo) Sayi() int {
	d.haritaMu.RLock()
	defer d.haritaMu.RUnlock()
	return len(d.vektorVar)
}

// Kapat: munmap ve close.
func (d *DiskDepo) Kapat() error {
	d.yazMu.Lock()
	defer d.yazMu.Unlock()
	d.eslemeMu.Lock()
	defer d.eslemeMu.Unlock()
	err := d.eslemeyiKaldir() // → munmap
	if d.metinF != nil {
		d.metinF.Close()
		d.metinF = nil
	}
	if d.vektorF != nil {
		d.vektorF.Close()
		d.vektorF = nil
	}
	return err
}
