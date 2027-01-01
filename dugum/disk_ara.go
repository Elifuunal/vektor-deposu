package dugum

// ★ GÖREV 2: mmap ile arama, eşlemenin büyütülmesi, Kaydet ile eşzamanlı Ara ★
//
// FİKİR
//
//  1. vektor.dat, dosyanın kendisinden DAHA BÜYÜK bir pencereyle mmap edilir
//     (kapasite). Linux'ta MAP_SHARED eşleme sayfa önbelleğinin (page cache)
//     kendisidir: dosyanın sonuna write ile eklenen baytlar, eşlemeyi yeniden
//     kurmadan aynı pencerede hemen görünür.
//  2. Dosya sonunun ötesindeki sayfalara dokunmak SIGBUS verir. Bu yüzden Ara
//     yalnızca ilk d.adet kayda bakar; d.adet ancak kayıt diske yazılıp fsync
//     yapıldıktan SONRA artırılır. Yani okunan her bayt dosyanın içindedir.
//  3. Dosya kapasiteyi aşınca eşleme büyütülür: kapasite İKİYE KATLANIR,
//     önce yeni bölge mmap, sonra eski bölge munmap edilir. Katlama sayesinde 1.000.000
//     kayıtta (1,5 GB) yalnızca ~5 kez yeniden eşleme yapılır (64 MB → 2 GB).
//
// KİLİTLER (Ara ile Kaydet aynı anda çalışabilsin diye)
//
//	yazMu (Mutex)       Kaydet'ler birbirini bekler (dosya sonuna sırayla yazılsın).
//	                    Ara bu kilide HİÇ dokunmaz: yavaş fsync aramayı bekletmez.
//	eslemeMu (RWMutex)  Ara, tarama boyunca RLock tutar; böylece okuduğu bölge
//	                    altından munmap edilemez. Birden çok Ara aynı anda
//	                    çalışabilir. Yalnızca eşleme BÜYÜTÜLÜRKEN Lock alınır
//	                    (1.000.000 kayıtta toplam ~5 kez).
//	haritaMu (RWMutex)  id → ofset haritasını korur; mikrosaniyelik tutulur.
//	adet (atomik)       Ara'nın okuyacağı tam kayıt sayısı. Kaydet, fsync'ten
//	                    ve harita güncellemesinden SONRA artırır. Ara taramaya
//	                    başlarken bir kez okur: o anda tamamlanmış kayıtları
//	                    görür, yazılmakta olan yarım kaydı asla görmez.
//
// Normal bir Kaydet'te eslemeMu hiç alınmadığından Kaydet, sürmekte olan bir
// Ara'yı beklemez (ilk sürümde tek RWMutex vardı ve 0,5 sn'lik bir Ara sürerken
// Kaydet gecikmesi 1 sn'ye çıkıyordu).

import (
	"encoding/binary" // LittleEndian
	"fmt"             // Errorf
	"math"            // Float32frombits
	"syscall"         // Mmap, Munmap, Madvise

	"vektordeposu/vektor" // Sonuc, Boyut, EnIyiK
)

// ilkKapasite, ilk eşlemenin boyudur. Sayfa boyunun (4096) katıdır.
const ilkKapasite = 64 << 20 // 64 MB ≈ 43.000 kayıt

// gerekliKapasite, en az 'boy' bayt alan pencerenin boyudur: 64 MB'tan
// başlayıp ikiye katlanır.
func gerekliKapasite(boy int64) int {
	k := int64(ilkKapasite)
	for k < boy {
		k *= 2
	}
	return int(k)
}

// esle: vektor.dat'ı 'kapasite' bayt boyunda, salt okunur eşler.
// Çağıran eslemeMu.Lock tutmalıdır (açılışta tek goroutine olduğu için gerekmez).
func (d *DiskDepo) esle(kapasite int) error {
	m, err := syscall.Mmap(int(d.vektorF.Fd()), 0, kapasite,
		syscall.PROT_READ, syscall.MAP_SHARED) // → mmap
	if err != nil {
		return err
	}
	d.esleme = m
	return nil
}

func (d *DiskDepo) eslemeyiKaldir() error {
	if d.esleme == nil {
		return nil
	}
	err := syscall.Munmap(d.esleme) // → munmap
	d.esleme = nil
	d.adet.Store(0)
	return err
}

// ilkEsleme: açılışta (kurtarmadan sonra) çağrılır. vektor.dat'ı eşler ve
// her kaydın ilk 8 baytından (id) vektorVar kümesini kurar.
func (d *DiskDepo) ilkEsleme() error {
	if err := d.esle(gerekliKapasite(d.vektorSon)); err != nil {
		return err
	}
	n := int(d.vektorSon / vektorKayit)
	for i := 0; i < n; i++ {
		id := binary.LittleEndian.Uint64(d.esleme[i*vektorKayit:])
		// metin.dat'ta karşılığı olmayan (yetim) vektör "var" sayılmaz: aynı id
		// yeniden gelirse Kaydet onu baştan yazar. Ara da yetimleri atlar.
		if _, ok := d.ofset[id]; ok {
			d.vektorVar[id] = true
		}
	}
	d.adet.Store(int64(n))
	return nil
}

// vektorEklendi: Kaydet, iki dosyaya yazıp fsync yaptıktan SONRA çağırır
// (yazMu tutulurken). Kaydı Ara'ya görünür yapar; dosya pencereyi aştıysa
// pencereyi ikiye katlayarak yeniden eşler.
func (d *DiskDepo) vektorEklendi(id uint64, metinOfset int64) error {
	// len(d.esleme) yalnızca yazMu + eslemeMu.Lock altında değişir; biz yazMu
	// tuttuğumuz için burada kilitsiz okumak güvenli.
	if d.vektorSon > int64(len(d.esleme)) {
		if err := d.buyut(gerekliKapasite(d.vektorSon)); err != nil {
			return err
		}
	}
	// Önce harita, SONRA adet: Ara yeni kaydı gördüğünde metni de bulabilsin.
	d.haritaMu.Lock()
	d.ofset[id] = metinOfset
	d.vektorVar[id] = true
	d.haritaMu.Unlock()
	d.adet.Store(d.vektorSon / vektorKayit)
	return nil
}

// buyut: önce daha büyük pencereyi mmap eder, sonra eskisini munmap eder; mmap
// başarısız olursa eski eşleme kullanılmaya devam eder. Lock, sürmekte
// olan bütün Ara'ların bitmesini bekler; böylece kimse eski bölgeyi okurken
// munmap yapılmaz. (Linux'a özgü mremap ile tek çağrıda da yapılabilirdi.)
func (d *DiskDepo) buyut(yeniKapasite int) error {
	d.eslemeMu.Lock()
	defer d.eslemeMu.Unlock()

	// Önce yeni ve büyük eşlemeyi oluştur.
	yeni, err := syscall.Mmap(
		int(d.vektorF.Fd()),
		0,
		yeniKapasite,
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)
	if err != nil {
		return err
	}

	// Yeni eşleme başarılıysa eski eşlemeyi kaldır.
	if d.esleme != nil {
		if err := syscall.Munmap(d.esleme); err != nil {
			_ = syscall.Munmap(yeni)
			return err
		}
	}

	// Yeni eşlemeyi aktif hâle getir.
	d.esleme = yeni

	return nil
}

// Ara: mmap edilmiş vektor.dat üzerinde brute-force iç çarpım.
func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	if len(sorgu) != vektor.Boyut {
		return nil, fmt.Errorf("sorgu vektörü %d eleman olmalıdır", vektor.Boyut)
	}
	if k <= 0 {
		return nil, nil
	}
	d.eslemeMu.RLock()
	defer d.eslemeMu.RUnlock()

	// adet, eşleme büyütüldükten SONRA artırıldığı için n kayıt her zaman
	// şu anki pencerenin içindedir; hepsi diskte tam ve dosya sınırları içinde.
	n := int(d.adet.Load())
	if n == 0 {
		return []vektor.Sonuc{}, nil
	}
	veri := d.esleme[:n*vektorKayit]
	gecerli := func(id uint64) bool { // yalnızca en iyi k'ya girecek adaylar için çağrılır
		d.haritaMu.RLock()
		_, ok := d.ofset[id]
		d.haritaMu.RUnlock()
		return ok
	}
	sonuc := TaraBayt(veri, sorgu, k, gecerli)

	for i := range sonuc {
		d.haritaMu.RLock()
		o := d.ofset[sonuc[i].ID]
		d.haritaMu.RUnlock()
		m, err := d.metinOku(o) // → pread64 (yalnızca k kez)
		if err != nil {
			return nil, err
		}
		sonuc[i].Metin = m
	}
	return sonuc, nil
}

// TaraBayt, vektor.dat biçimindeki bayt dizisini (mmap bölgesi YA DA read ile
// okunmuş tampon) baştan sona tarar ve en yüksek skorlu k kaydı döndürür.
// M1 ölçümünde read ve mmap sürümleri tam olarak aynı hesabı yapsın diye
// dışa açıktır. gecerli nil olabilir; değilse yalnızca true dönen id'ler alınır.
//
// Bütün sonuçları bir diziye toplayıp sıralamak (1.000.000 eleman) yerine,
// en iyi k tanesi küçük, sıralı bir dizide tutulur: her kayıt için en kötü
// sonuçla karşılaştırma yapılır, çoğu kayıt ilk karşılaştırmada elenir.
func TaraBayt(veri []byte, sorgu []float32, k int, gecerli func(uint64) bool) []vektor.Sonuc {
	n := len(veri) / vektorKayit
	eniyi := make([]vektor.Sonuc, 0, k+1)
	for i := 0; i < n; i++ {
		r := veri[i*vektorKayit : (i+1)*vektorKayit]
		var s float32
		v := r[8 : 8+vektor.Bayt]
		for j := 0; j < vektor.Boyut; j++ {
			s += math.Float32frombits(binary.LittleEndian.Uint32(v[j*4:])) * sorgu[j]
		}
		if len(eniyi) == k && !dahaIyi(s, binary.LittleEndian.Uint64(r), eniyi[k-1]) {
			continue // en kötüden bile kötü: ele
		}
		id := binary.LittleEndian.Uint64(r)
		if gecerli != nil && !gecerli(id) {
			continue
		}
		// Yetim kalıp yeniden kaydedilen id dosyada iki kez bulunabilir;
		// sonuçlarda bir kez görünsün.
		tekrar := false
		for _, e := range eniyi {
			if e.ID == id {
				tekrar = true
				break
			}
		}
		if tekrar {
			continue
		}
		// Sıralı yere yerleştir (insertion sort; k ≤ 100).
		eniyi = append(eniyi, vektor.Sonuc{ID: id, Skor: s})
		p := len(eniyi) - 1
		for p > 0 && dahaIyi(s, id, eniyi[p-1]) {
			eniyi[p] = eniyi[p-1]
			p--
		}
		eniyi[p] = vektor.Sonuc{ID: id, Skor: s}
		if len(eniyi) > k {
			eniyi = eniyi[:k]
		}
	}
	return eniyi
}

// dahaIyi: vektor.EnIyiK ile aynı sıra: büyük skor önce, eşitse küçük id önce.
func dahaIyi(skor float32, id uint64, b vektor.Sonuc) bool {
	if skor != b.Skor {
		return skor > b.Skor
	}
	return id < b.ID
}

// OnbellektenAt, yalnızca ölçüm (M1 soğuk önbellek) içindir. Eşlenmiş sayfalar
// posix_fadvise(DONTNEED) ile atılamaz (çekirdek, bir sürecin sayfa tablosunda
// duran sayfaya dokunmaz). Bu yüzden önce madvise(MADV_DONTNEED) ile bu sürecin
// sayfa tablosu girişleri silinir, sonra dosya sayfa önbelleğinden atılır.
// Ardından ilk Ara, sayfaları major page fault ile diskten okur.
func (d *DiskDepo) OnbellektenAt() error {
	d.eslemeMu.Lock()
	defer d.eslemeMu.Unlock()
	if d.esleme != nil {
		if err := syscall.Madvise(d.esleme, syscall.MADV_DONTNEED); err != nil { // → madvise
			return err
		}
	}
	const POSIX_FADV_DONTNEED = 4
	_, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, d.vektorF.Fd(), 0, 0, POSIX_FADV_DONTNEED, 0, 0) // → fadvise64
	if e != 0 {
		return e
	}
	return nil
}
