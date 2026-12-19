package dugum

// Üye 1 (yazma ve kurtarma) testleri. Kayıtlar Getir ile doğrulanır; Ara ve
// mmap testleri Üye 2'nindir (disk_ara.go ile birlikte gelir).

import (
	"bufio"
	"fmt"
	"hash/crc32"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"vektordeposu/vektor"
)

// testVektor, id'den türetilen birim uzunlukta bir vektör üretir.
func testVektor(id uint64) []float32 {
	r := rand.New(rand.NewSource(int64(id)))
	v := make([]float32, vektor.Boyut)
	var t float64
	for i := range v {
		v[i] = float32(r.NormFloat64())
		t += float64(v[i]) * float64(v[i])
	}
	for i := range v {
		v[i] /= float32(math.Sqrt(t))
	}
	return v
}

func kaydet(t *testing.T, d *DiskDepo, id uint64) {
	t.Helper()
	if err := d.Kaydet(id, fmt.Sprintf("kayıt %d: bir varmış bir yokmuş", id), vektor.Kodla(testVektor(id))); err != nil {
		t.Fatalf("Kaydet(%d): %v", id, err)
	}
}

func ac(t *testing.T, klasor string) *DiskDepo {
	t.Helper()
	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatalf("AcDiskDepo: %v", err)
	}
	return d
}

func boyut(t *testing.T, yol string) int64 {
	t.Helper()
	st, err := os.Stat(yol)
	if err != nil {
		t.Fatal(err)
	}
	return st.Size()
}

func hepsiOkunur(t *testing.T, d *DiskDepo, idler []uint64) {
	t.Helper()
	for _, id := range idler {
		m, ok, err := d.Getir(id)
		if err != nil || !ok || m != fmt.Sprintf("kayıt %d: bir varmış bir yokmuş", id) {
			t.Fatalf("Getir(%d) = %q, %v, %v", id, m, ok, err)
		}
	}
}

func TestTemel(t *testing.T) {
	d := ac(t, t.TempDir())
	defer d.Kapat()
	for id := uint64(1); id <= 20; id++ {
		kaydet(t, d, id)
	}
	if d.Sayi() != 20 {
		t.Fatalf("Sayi = %d", d.Sayi())
	}
	hepsiOkunur(t, d, []uint64{1, 7, 20})
	if _, ok, _ := d.Getir(999); ok {
		t.Fatal("olmayan id bulundu")
	}
	if err := d.Kaydet(30, "x", make([]byte, 10)); err == nil {
		t.Fatal("yanlış boyutlu vektör kabul edildi")
	}
}

func TestIdempotent(t *testing.T) {
	k := t.TempDir()
	d := ac(t, k)
	defer d.Kapat()
	kaydet(t, d, 42)
	m1, v1 := boyut(t, filepath.Join(k, "metin.dat")), boyut(t, filepath.Join(k, "vektor.dat"))
	if err := d.Kaydet(42, "başka metin", vektor.Kodla(testVektor(1))); err != nil {
		t.Fatal(err)
	}
	if boyut(t, filepath.Join(k, "metin.dat")) != m1 || boyut(t, filepath.Join(k, "vektor.dat")) != v1 || d.Sayi() != 1 {
		t.Fatal("aynı id ikinci kez yazıldı")
	}
	if v1 != vektorKayit {
		t.Fatalf("vektor.dat boyutu %d", v1)
	}
}

func TestYenidenAcilis(t *testing.T) {
	k := t.TempDir()
	d := ac(t, k)
	for id := uint64(1); id <= 50; id++ {
		kaydet(t, d, id)
	}
	d.Kapat()
	d = ac(t, k)
	defer d.Kapat()
	if d.Sayi() != 50 {
		t.Fatalf("Sayi = %d", d.Sayi())
	}
	hepsiOkunur(t, d, []uint64{1, 25, 50})
	kaydet(t, d, 51)
	hepsiOkunur(t, d, []uint64{51})
}

func dosyaSonunaEkle(t *testing.T, yol string, b []byte) {
	t.Helper()
	f, err := os.OpenFile(yol, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(b)
	f.Close()
}

func TestYarimKayitlarKesilir(t *testing.T) {
	k := t.TempDir()
	d := ac(t, k)
	for id := uint64(1); id <= 10; id++ {
		kaydet(t, d, id)
	}
	d.Kapat()
	mBoy, vBoy := boyut(t, filepath.Join(k, "metin.dat")), boyut(t, filepath.Join(k, "vektor.dat"))
	dosyaSonunaEkle(t, filepath.Join(k, "metin.dat"), []byte{11, 0, 0, 0, 0, 0, 0, 0, 50, 0}) // yarım başlık
	dosyaSonunaEkle(t, filepath.Join(k, "vektor.dat"), make([]byte, 700))                     // yarım vektör

	d = ac(t, k)
	defer d.Kapat()
	if boyut(t, filepath.Join(k, "metin.dat")) != mBoy || boyut(t, filepath.Join(k, "vektor.dat")) != vBoy {
		t.Fatal("yarım kayıtlar kesilmedi")
	}
	hepsiOkunur(t, d, []uint64{1, 10})
	kaydet(t, d, 11) // kesilen yerden devam edilebilmeli
	d.Kapat()
	d = ac(t, k)
	hepsiOkunur(t, d, []uint64{1, 10, 11})
}

func TestBozukCRC(t *testing.T) {
	k := t.TempDir()
	d := ac(t, k)
	for id := uint64(1); id <= 5; id++ {
		kaydet(t, d, id)
	}
	sonOfset := d.ofset[5]
	d.Kapat()
	// 5. kaydın metninin ilk baytını boz
	f, _ := os.OpenFile(filepath.Join(k, "metin.dat"), os.O_WRONLY, 0)
	f.WriteAt([]byte{'X'}, sonOfset+metinBaslik)
	f.Close()

	d = ac(t, k)
	defer d.Kapat()
	if d.Sayi() != 4 {
		t.Fatalf("Sayi = %d, 4 bekleniyordu", d.Sayi())
	}
	if boyut(t, filepath.Join(k, "metin.dat")) != sonOfset || boyut(t, filepath.Join(k, "vektor.dat")) != 4*vektorKayit {
		t.Fatal("bozuk kayıt ve vektörü kesilmedi")
	}
	hepsiOkunur(t, d, []uint64{1, 4})
}

// Metin yazılmış, vektör yazılamadan süreç ölmüş: fazla metin kaydı atılmalıdır.
func TestVektoruOlmayanMetin(t *testing.T) {
	k := t.TempDir()
	d := ac(t, k)
	for id := uint64(1); id <= 3; id++ {
		kaydet(t, d, id)
	}
	d.Kapat()
	m := []byte("vektörü yazılamamış metin")
	kayit := make([]byte, metinBaslik+len(m))
	kayit[0] = 99
	kayit[8] = byte(len(m))
	crc := crc32IEEE(m)
	kayit[12], kayit[13], kayit[14], kayit[15] = byte(crc), byte(crc>>8), byte(crc>>16), byte(crc>>24)
	copy(kayit[metinBaslik:], m)
	mBoy := boyut(t, filepath.Join(k, "metin.dat"))
	dosyaSonunaEkle(t, filepath.Join(k, "metin.dat"), kayit)

	d = ac(t, k)
	defer d.Kapat()
	if _, ok, _ := d.Getir(99); ok || d.Sayi() != 3 || boyut(t, filepath.Join(k, "metin.dat")) != mBoy {
		t.Fatal("vektörü olmayan metin kaydı atılmadı")
	}
	kaydet(t, d, 99) // koordinatör tekrar denediğinde yazılabilmeli
	hepsiOkunur(t, d, []uint64{1, 3, 99})
}

// TestKill9: alt süreç sürekli Kaydet yapar ve nil dönen her id'yi stdout'a
// basar. Ana test bir süre sonra alt süreci kill -9 ile öldürür, depoyu yeniden
// açar ve OK almış (basılmış) her id'nin okunabildiğini doğrular.
func TestKill9(t *testing.T) {
	if k := os.Getenv("DISKDEPO_COCUK"); k != "" {
		d, err := AcDiskDepo(k)
		if err != nil {
			fmt.Println("HATA", err)
			os.Exit(1)
		}
		bas, _ := strconv.ParseUint(os.Getenv("DISKDEPO_BAS"), 10, 64)
		for id := bas; ; id++ {
			if err := d.Kaydet(id, fmt.Sprintf("kayıt %d: bir varmış bir yokmuş", id), vektor.Kodla(testVektor(id))); err != nil {
				fmt.Println("HATA", err)
				os.Exit(1)
			}
			fmt.Println(id)
		}
	}

	k := t.TempDir()
	var onaylilar []uint64
	bas := uint64(1)
	for tur := 0; tur < 3; tur++ {
		cmd := exec.Command(os.Args[0], "-test.run=^TestKill9$")
		cmd.Env = append(os.Environ(), "DISKDEPO_COCUK="+k, "DISKDEPO_BAS="+strconv.FormatUint(bas, 10))
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(out)
		zaman := time.After(300 * time.Millisecond)
	oku:
		for sc.Scan() {
			id, err := strconv.ParseUint(sc.Text(), 10, 64)
			if err != nil {
				t.Fatalf("alt süreç: %s", sc.Text())
			}
			onaylilar = append(onaylilar, id)
			bas = id + 1
			select {
			case <-zaman:
				break oku
			default:
			}
		}
		cmd.Process.Signal(syscall.SIGKILL) // kill -9
		cmd.Wait()
		// pipe'ta kalan, öldürülmeden önce onaylanmış id'leri de al
		for sc.Scan() {
			if id, err := strconv.ParseUint(sc.Text(), 10, 64); err == nil {
				onaylilar = append(onaylilar, id)
				bas = id + 1
			}
		}
	}
	if len(onaylilar) < 10 {
		t.Fatalf("çok az kayıt onaylandı: %d", len(onaylilar))
	}
	d := ac(t, k)
	defer d.Kapat()
	hepsiOkunur(t, d, onaylilar)
	t.Logf("%d onaylı kayıt, 3 kez kill -9 sonrası hepsi okundu (depoda %d kayıt)", len(onaylilar), d.Sayi())
}

func crc32IEEE(b []byte) uint32 { return crc32.ChecksumIEEE(b) }
