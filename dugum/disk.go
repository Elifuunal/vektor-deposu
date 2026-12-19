package dugum

// DiskDepo: kayıtları diske yazan depo (Görev A).
//
// Görev A iki dosyaya bölünmüştür:
//
//	disk.go      (bu dosya, Üye 1) Dosya biçimleri, Kaydet (yazma sırası, fsync,
//	             idempotentlik), açılışta kurtarma (CRC, ftruncate), Getir, Sayi, Kapat.
//	disk_ara.go  (Üye 2) mmap ile eşleme, eşlemenin büyütülmesi, Ara.
//	             O dosya gelene kadar disk_gecici.go yerini tutar.
//
// İki dosya arasındaki sözleşme:
//
//	AcDiskDepo  kurtarmayı bitirdikten sonra d.ilkEsleme()'yi çağırır.
//	Kaydet      iki dosyaya yazıp ikisini de fsync ettikten sonra
//	            d.vektorEklendi(id, metinOfset)'i çağırır (yazMu tutulurken).
//	Kapat       eslemeMu kilidi altında d.eslemeyiKaldir()'ı çağırır.
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
// Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// İKİ DOSYANIN EŞLEŞMESİ: Kaydet çağrıları yazMu ile tek tek yapıldığı için iki
// dosyadaki kayıtlar aynı sıradadır: metin.dat'taki i. kayıt ile vektor.dat'taki
// i. kayıt aynı id'ye aittir. Kurtarma bu kurala dayanır.

import (
	"encoding/binary" // LittleEndian
	"errors"          // New
	"fmt"             // Errorf
	"hash/crc32"      // ChecksumIEEE
	"os"              // OpenFile, File
	"path/filepath"   // Join
	"sync"            // Mutex, RWMutex
	"sync/atomic"     // Int64
	"syscall"         // Fsync

	"vektordeposu/vektor" // Bayt, ErrBoyut
)

const (
	metinBaslik   = 8 + 4 + 4       // metin.dat başlığı: id + uzunluk + crc32 = 16 bayt
	vektorKayit   = 8 + vektor.Bayt // vektor.dat kaydı: id + 1536 bayt = 1544 bayt
	dosyaIzinleri = 0o644
)

var errKapali = errors.New("depo kapatılmıştır")

// fsyncCagir, Kaydet'in kullandığı fsync çağrısıdır. Normalde her zaman gerçek
// syscall.Fsync'tir. Yalnızca M2 ölçümü (disk_m2_test.go) "fsync olmadan" hızı
// görebilmek için test sırasında bunu geçici olarak boş bir fonksiyonla
// değiştirir. Küçük harfle başladığı için paket dışından değiştirilemez;
// düğüm programı (cmd/dugum) her zaman gerçek fsync kullanır.
var fsyncCagir = syscall.Fsync

type DiskDepo struct {
	klasor string

	// yazMu, Kaydet çağrılarını sıraya koyar: aynı anda iki Kaydet dosyanın
	// sonuna karışık yazmasın. Yavaş olan write + fsync bu kilit altında yapılır.
	// Ara bu kilidi hiç almaz, bu yüzden fsync sürerken de arama yapılabilir.
	yazMu sync.Mutex

	metinF    *os.File // metin.dat
	vektorF   *os.File // vektor.dat
	metinSon  int64    // metin.dat'ın boyu = bir sonraki kaydın ofseti (yazMu altında değişir)
	vektorSon int64    // vektor.dat'ın boyu (yazMu altında değişir)

	// Üye 2'nin kilitleri ve paylaşılan durum (ayrıntı: disk_ara.go):
	//
	//	eslemeMu:  'esleme'yi korur. Ara tarama boyunca RLock tutar; eşleme
	//	           büyütülürken (munmap + mmap) Lock alınır.
	//	haritaMu:  ofset ve vektorVar haritalarını korur; hep çok kısa tutulur.
	//	adet:      Ara'nın okuyacağı tam kayıt sayısı (atomik sayaç).
	eslemeMu  sync.RWMutex
	esleme    []byte // mmap edilmiş vektor.dat
	haritaMu  sync.RWMutex
	ofset     map[uint64]int64 // id → metin.dat içinde kaydın başladığı ofset
	vektorVar map[uint64]bool  // vektor.dat'ta vektörü olan id'ler (= tamamlanmış kayıtlar)
	adet      atomic.Int64
}

// AcDiskDepo, klasördeki dosyaları açar (yoksa oluşturur), kurtarma adımlarını
// uygular ve vektor.dat'ı mmap ile eşler.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	d := &DiskDepo{
		klasor:    klasor,
		ofset:     map[uint64]int64{},
		vektorVar: map[uint64]bool{},
	}

	// O_APPEND: her write dosyanın sonuna eklenir (append-only).
	// O_RDWR:   hem yazacağız hem pread/mmap ile okuyacağız.
	// O_CREATE: dosya yoksa oluşturulur. (Go, O_CLOEXEC'i kendisi ekler.)
	bayrak := os.O_RDWR | os.O_CREATE | os.O_APPEND
	var err error
	if d.metinF, err = os.OpenFile(filepath.Join(klasor, "metin.dat"), bayrak, dosyaIzinleri); err != nil { // → openat
		return nil, fmt.Errorf("metin.dat açılamadı: %w", err)
	}
	if d.vektorF, err = os.OpenFile(filepath.Join(klasor, "vektor.dat"), bayrak, dosyaIzinleri); err != nil { // → openat
		d.dosyalariKapat()
		return nil, fmt.Errorf("vektor.dat açılamadı: %w", err)
	}

	// Dosyalar yeni oluşturulduysa, dosya adları klasörün içindeki girişlerdir.
	// Klasör fsync edilmezse elektrik kesilince dosya adı kaybolabilir.
	if err = klasoruFsync(klasor); err != nil {
		d.dosyalariKapat()
		return nil, err
	}

	if err = d.kurtar(); err != nil {
		d.dosyalariKapat()
		return nil, err
	}

	// Üye 2: vektor.dat'ı eşler, vektorVar'ı ve adet'i kurar (disk_ara.go).
	if err = d.ilkEsleme(); err != nil {
		d.dosyalariKapat()
		return nil, fmt.Errorf("mmap: %w", err)
	}
	return d, nil
}

// kurtar, kill -9 sonrasında iki dosyayı tutarlı hale getirir.
//
//  1. metin.dat baştan okunur; her kaydın başlığı ve CRC'si doğrulanır. İlk
//     yarım ya da bozuk kayıtta durulur.
//  2. vektor.dat'ın boyu 1544'e bölünür; artan baytlar yarım kayıttır.
//  3. İki dosya kayıt kayıt eşleştirilir: i. metin kaydının id'si ile i. vektör
//     kaydının id'si aynı olmalıdır. Eşleşen baştaki kısım geçerlidir; iki dosya
//     da bu noktadan itibaren ftruncate ile kesilir.
//
// Örnek: metin yazılmış ama vektör yazılamadan süreç öldürülmüşse metin.dat'ta
// bir fazla kayıt vardır. Bu kayıt için Kaydet hiç nil döndürmediğinden
// (koordinatöre OK gitmediğinden) silinmesi sözü bozmaz; koordinatör tekrar
// denediğinde kayıt baştan yazılır.
func (d *DiskDepo) kurtar() error {
	// --- 1. metin.dat ---
	metinVeri, err := dosyayiOku(d.metinF)
	if err != nil {
		return fmt.Errorf("metin.dat okunamadı: %w", err)
	}
	var idler []uint64   // dosyadaki sırayla id'ler
	var ofsetler []int64 // her kaydın başladığı ofset
	o := 0               // şu an okuduğumuz yer
	for o+metinBaslik <= len(metinVeri) {
		id := binary.LittleEndian.Uint64(metinVeri[o : o+8])
		uzunluk := int(binary.LittleEndian.Uint32(metinVeri[o+8 : o+12]))
		crc := binary.LittleEndian.Uint32(metinVeri[o+12 : o+16])
		son := o + metinBaslik + uzunluk
		if son > len(metinVeri) {
			break // metin yarım kalmış
		}
		if crc32.ChecksumIEEE(metinVeri[o+metinBaslik:son]) != crc {
			break // kayıt bozuk
		}
		idler = append(idler, id)
		ofsetler = append(ofsetler, int64(o))
		o = son
	}
	gecerliMetin := int64(o) // buradan sonrası yarım ya da bozuk

	// --- 2. vektor.dat ---
	st, err := d.vektorF.Stat() // → fstat
	if err != nil {
		return fmt.Errorf("vektor.dat fstat: %w", err)
	}
	vektorBoyu := st.Size()
	vektorAdet := int(vektorBoyu / vektorKayit) // tam kayıt sayısı

	// --- 3. eşleştirme ---
	n := 0
	var idBayt [8]byte
	for n < len(idler) && n < vektorAdet {
		if _, err := d.vektorF.ReadAt(idBayt[:], int64(n)*vektorKayit); err != nil { // → pread64
			return fmt.Errorf("vektor.dat okunamadı: %w", err)
		}
		if binary.LittleEndian.Uint64(idBayt[:]) != idler[n] {
			break
		}
		n++
	}
	if n < len(idler) {
		gecerliMetin = ofsetler[n] // n. kayıttan sonraki metinlerin vektörü yok
	}
	gecerliVektor := int64(n) * vektorKayit

	// --- kesme: kesilen kısım hiç onaylanmamış kayıtlardır ---
	if gecerliMetin != int64(len(metinVeri)) {
		if err := kesVeFsync(d.metinF, gecerliMetin); err != nil {
			return fmt.Errorf("metin.dat kesilemedi: %w", err)
		}
	}
	if gecerliVektor != vektorBoyu {
		if err := kesVeFsync(d.vektorF, gecerliVektor); err != nil {
			return fmt.Errorf("vektor.dat kesilemedi: %w", err)
		}
	}

	for i := 0; i < n; i++ {
		d.ofset[idler[i]] = ofsetler[i]
		d.vektorVar[idler[i]] = true // iki dosyada da tam olan kayıt
	}
	d.metinSon = gecerliMetin
	d.vektorSon = gecerliVektor
	return nil
}

// Kaydet, kaydı önce metin.dat'a, sonra vektor.dat'a ekler; her birinden sonra
// fsync çağırır. Ancak ikisi de diske indikten sonra nil döner ("OK bir sözdür").
func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	if len(v) != vektor.Bayt {
		return vektor.ErrBoyut
	}

	d.yazMu.Lock() // aynı anda tek yazar
	defer d.yazMu.Unlock()
	if d.metinF == nil {
		return errKapali
	}

	// İdempotentlik: aynı id daha önce kaydedildiyse diske yazmadan nil dön.
	// vektorVar yalnızca yazMu tutulurken değiştiği için burada okumak güvenli.
	if d.vektorVar[id] {
		return nil
	}

	// metin.dat kaydı: [id][uzunluk][crc32][metin]
	m := []byte(metin)
	mKayit := make([]byte, metinBaslik+len(m))
	binary.LittleEndian.PutUint64(mKayit[0:8], id)
	binary.LittleEndian.PutUint32(mKayit[8:12], uint32(len(m)))
	binary.LittleEndian.PutUint32(mKayit[12:16], crc32.ChecksumIEEE(m))
	copy(mKayit[metinBaslik:], m)

	// vektor.dat kaydı: [id][1536 bayt vektör]
	vKayit := make([]byte, vektorKayit)
	binary.LittleEndian.PutUint64(vKayit[0:8], id)
	copy(vKayit[8:], v)

	metinOfset := d.metinSon

	// Adım 1: metin.dat sonuna ekle → fsync
	if err := sonunaEkle(d.metinF, &d.metinSon, mKayit); err != nil {
		return fmt.Errorf("metin.dat: %w", err)
	}

	// Adım 2: vektor.dat sonuna ekle → fsync
	if err := sonunaEkle(d.vektorF, &d.vektorSon, vKayit); err != nil {
		// Metin yazılmış ama vektör yazılamadı: metni de geri al ki iki dosya
		// eşleşmeye devam etsin.
		kesVeFsync(d.metinF, metinOfset)
		d.metinSon = metinOfset
		return fmt.Errorf("vektor.dat: %w", err)
	}

	// Adım 3: İki kayıt da diskte. Üye 2'nin fonksiyonu kaydı Ara ve Getir için
	// görünür yapar (gerekirse mmap eşlemesini büyütür). Ancak bundan sonra nil.
	return d.vektorEklendi(id, metinOfset)
}

// sonunaEkle, b'yi dosyanın sonuna write ile yazar, sonra fsync çağırır.
// Hata olursa dosyayı eski boyuna keser; böylece sonda yarım kayıt kalmaz ve
// sonraki kayıtlar kaymaz. Başarılıysa *son'u yeni boya ilerletir.
func sonunaEkle(f *os.File, son *int64, b []byte) error {
	if _, err := f.Write(b); err != nil { // → write (O_APPEND: dosyanın sonuna)
		kesVeFsync(f, *son)
		return err
	}
	if err := fsyncCagir(int(f.Fd())); err != nil { // → fsync
		kesVeFsync(f, *son)
		return err
	}
	*son += int64(len(b))
	return nil
}

// Getir, id → ofset haritasından metin.dat'taki yeri bulur ve pread ile okur.
func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	d.haritaMu.RLock()
	o, ok := d.ofset[id]
	ok = ok && d.vektorVar[id] // yalnızca tamamlanmış (iki dosyada da olan) kayıtlar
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

// metinOku, o ofsetteki metin.dat kaydının metnini pread ile okur ve CRC'yi
// yeniden doğrular. pread dosyanın konumunu değiştirmediği için birden çok
// goroutine aynı dosyayı aynı anda okuyabilir. Ara da bunu kullanır.
func (d *DiskDepo) metinOku(o int64) (string, error) {
	var bas [metinBaslik]byte
	if _, err := d.metinF.ReadAt(bas[:], o); err != nil { // → pread64
		return "", fmt.Errorf("metin.dat başlığı okunamadı: %w", err)
	}
	uzunluk := binary.LittleEndian.Uint32(bas[8:12])
	crc := binary.LittleEndian.Uint32(bas[12:16])
	m := make([]byte, uzunluk)
	if _, err := d.metinF.ReadAt(m, o+metinBaslik); err != nil { // → pread64
		return "", fmt.Errorf("metin.dat okunamadı: %w", err)
	}
	if crc32.ChecksumIEEE(m) != crc {
		return "", fmt.Errorf("metin.dat ofset %d: CRC tutmuyor", o)
	}
	return string(m), nil
}

// Sayi, depodaki tamamlanmış kayıt sayısıdır.
func (d *DiskDepo) Sayi() int {
	d.haritaMu.RLock()
	defer d.haritaMu.RUnlock()
	return len(d.vektorVar)
}

// Kapat, eşlemeyi kaldırır (munmap) ve dosyaları kapatır (close).
func (d *DiskDepo) Kapat() error {
	d.yazMu.Lock() // süren bir Kaydet varsa bitmesini bekle
	defer d.yazMu.Unlock()
	d.eslemeMu.Lock() // süren Ara'lar bitsin
	defer d.eslemeMu.Unlock()
	err := d.eslemeyiKaldir() // → munmap (disk_ara.go)
	if e := d.dosyalariKapat(); err == nil {
		err = e
	}
	return err
}

func (d *DiskDepo) dosyalariKapat() error {
	var ilkHata error
	for _, f := range []**os.File{&d.metinF, &d.vektorF} {
		if *f != nil {
			if err := (*f).Close(); err != nil && ilkHata == nil { // → close
				ilkHata = err
			}
			*f = nil
		}
	}
	return ilkHata
}

// --- Yardımcılar ---

// dosyayiOku, dosyanın tamamını pread ile belleğe okur (yalnızca açılışta).
func dosyayiOku(f *os.File) ([]byte, error) {
	st, err := f.Stat() // → fstat
	if err != nil {
		return nil, err
	}
	b := make([]byte, st.Size())
	if _, err := f.ReadAt(b, 0); err != nil { // → pread64
		return nil, err
	}
	return b, nil
}

// kesVeFsync, dosyayı verilen boya keser ve bunu kalıcı yapar.
func kesVeFsync(f *os.File, boy int64) error {
	if err := f.Truncate(boy); err != nil { // → ftruncate
		return err
	}
	return syscall.Fsync(int(f.Fd())) // → fsync
}

// klasoruFsync, klasörü açıp fsync eder; yeni oluşturulan dosyaların klasör
// girişlerinin de diske inmesini sağlar.
func klasoruFsync(klasor string) error {
	k, err := os.Open(klasor) // → openat
	if err != nil {
		return fmt.Errorf("klasör açılamadı: %w", err)
	}
	defer k.Close()
	if err := k.Sync(); err != nil { // → fsync
		return fmt.Errorf("klasör fsync: %w", err)
	}
	return nil
}
