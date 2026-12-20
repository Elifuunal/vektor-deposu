//go:build linux

// milyon: T5 testi ve M1 ölçümü için yardımcı program (Görev 2).
//
//	milyon yukle -klasor /tmp/t5 -n 1000000
//	    metin.dat ve vektor.dat'ı ödevdeki biçimde DOĞRUDAN yazar (her kayıtta
//	    fsync yapmak 1.000.000 kayıtta saatler sürerdi; sonda tek fsync yapılır).
//	    Vektörler sahte-embedder ile aynı yöntemle üretilir. Ardından
//	    AcDiskDepo ile açılarak dosyaların kurtarmadan geçtiği doğrulanır.
//
//	milyon ara -klasor /tmp/t5 -mod mmap|read [-soguk] [-tekrar 5] [-k 10]
//	    "ASK 10"un düğümdeki karşılığını (Ara) ölçer:
//	      mmap: DiskDepo.Ara (mmap edilmiş dosya üzerinde)
//	      read: bütün vektor.dat read ile belleğe okunur, aynı tarama yapılır
//	    -soguk: her tekrardan önce dosya posix_fadvise(DONTNEED) ile sayfa
//	    önbelleğinden atılır. Her tekrar için süre ve getrusage ile
//	    minor/major page fault sayıları basılır.
package main

import (
	"bufio"           // NewWriterSize
	"encoding/binary" // LittleEndian
	"flag"
	"fmt"
	"hash/crc32" // ChecksumIEEE
	"hash/fnv"   // New32a
	"io"         // ReadFull
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"syscall" // Getrusage, Fadvise
	"time"
	"unicode"

	"vektordeposu/dugum"
	"vektordeposu/vektor"
)

// vektorle: cmd/sahte-embedder ile aynı algoritma (karakter üçlüleri → 384 boyut).
func vektorle(metin string) []float32 {
	v := make([]float32, vektor.Boyut)
	r := []rune(" " + strings.ToLowerSpecial(unicode.TurkishCase, metin) + " ")
	for i := 0; i+3 <= len(r); i++ {
		h := fnv.New32a()
		h.Write([]byte(string(r[i : i+3])))
		x := h.Sum32()
		isaret := float32(1)
		if x&(1<<31) != 0 {
			isaret = -1
		}
		v[x%vektor.Boyut] += isaret
	}
	var t float64
	for _, x := range v {
		t += float64(x) * float64(x)
	}
	if t == 0 {
		v[0], t = 1, 1
	}
	n := float32(math.Sqrt(t))
	for i := range v {
		v[i] /= n
	}
	return v
}

var kelimeler = strings.Fields("kurt kuzu orman dere köprü değirmen padişah kız oğlan dağ " +
	"ırmak masal yıldız ay güneş kuyu saray çoban keçi tilki ayı kartal elma nar")

// cumle: id'ye göre hep aynı çıkan sözde cümle.
func cumle(id uint64) string {
	var b strings.Builder
	x := id*2654435761 + 12345
	fmt.Fprintf(&b, "kayıt %d:", id)
	for i := 0; i < 8; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		b.WriteString(" ")
		b.WriteString(kelimeler[(x>>33)%uint64(len(kelimeler))])
	}
	return b.String()
}

func yukle(klasor string, n int) {
	if n <= 0 {
    log.Fatal("n en az 1 olmalıdır")
	}
	os.MkdirAll(klasor, 0o755)
	mf, err := os.Create(filepath.Join(klasor, "metin.dat"))
	if err != nil {
		log.Fatal(err)
	}
	vf, err := os.Create(filepath.Join(klasor, "vektor.dat"))
	if err != nil {
		log.Fatal(err)
	}
	mw := bufio.NewWriterSize(mf, 1<<20)
	vw := bufio.NewWriterSize(vf, 1<<20)
	basla := time.Now()
	bas := make([]byte, 16)
	vk := make([]byte, 8+vektor.Bayt)
	for i := 1; i <= n; i++ {
		id := uint64(i)
		m := []byte(cumle(id))
		binary.LittleEndian.PutUint64(bas[0:], id)
		binary.LittleEndian.PutUint32(bas[8:], uint32(len(m)))
		binary.LittleEndian.PutUint32(bas[12:], crc32.ChecksumIEEE(m))
		mw.Write(bas)
		mw.Write(m)
		binary.LittleEndian.PutUint64(vk[0:], id)
		copy(vk[8:], vektor.Kodla(vektorle(string(m))))
		vw.Write(vk)
		if i%100000 == 0 {
			fmt.Printf("  %d kayıt...\n", i)
		}
	}
	for _, x := range []struct {
		w *bufio.Writer
		f *os.File
	}{{mw, mf}, {vw, vf}} {
		if err := x.w.Flush(); err != nil {
			log.Fatal(err)
		}
		if err := x.f.Sync(); err != nil {
			log.Fatal(err)
		}
		x.f.Close()
	}
	fmt.Printf("%d kayıt yazıldı: %.1f sn\n", n, time.Since(basla).Seconds())

	basla = time.Now()
	d, err := dugum.AcDiskDepo(klasor)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AcDiskDepo (kurtarma + mmap): %.1f sn, Sayi=%d\n", time.Since(basla).Seconds(), d.Sayi())
	d.Kapat()
}

func onbellektenAt(yol string) {
	f, err := os.Open(yol)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	const POSIX_FADV_DONTNEED = 4
	syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, POSIX_FADV_DONTNEED, 0, 0)
}

func ara(klasor, mod string, soguk bool, tekrar, k int, soru string) {
	if tekrar <= 0 {
    	log.Fatal("tekrar en az 1 olmalıdır")
	}

	if k <= 0 {
		log.Fatal("k en az 1 olmalıdır")
	}

	if mod != "mmap" && mod != "read" {
		log.Fatal("mod mmap veya read olmalıdır")
	}
	sorgu := vektorle(soru)
	vyol := filepath.Join(klasor, "vektor.dat")

	var d *dugum.DiskDepo
	if mod == "mmap" {
		var err error
		if d, err = dugum.AcDiskDepo(klasor); err != nil {
			log.Fatal(err)
		}
		defer d.Kapat()
	}
	var topSure float64
	for t := 1; t <= tekrar; t++ {
		if soguk {
			onbellektenAt(vyol)
			if d != nil {
				if err := d.OnbellektenAt(); err != nil {
					log.Fatal(err)
				}
			}
		}
		var once, sonra syscall.Rusage
		syscall.Getrusage(syscall.RUSAGE_SELF, &once) // → getrusage
		basla := time.Now()

		var sonuc []vektor.Sonuc
		switch mod {
		case "mmap":
			var err error
			if sonuc, err = d.Ara(sorgu, k); err != nil {
				log.Fatal(err)
			}
		case "read":
			f, err := os.Open(vyol)
			if err != nil {
				log.Fatal(err)
			}
			st, _ := f.Stat()
			tampon := make([]byte, st.Size())
			if _, err := io.ReadFull(f, tampon); err != nil { // → read × n (kopya)
				log.Fatal(err)
			}
			f.Close()
			sonuc = dugum.TaraBayt(tampon, sorgu, k, nil)
		default:
			log.Fatal("mod: mmap | read")
		}

		sure := time.Since(basla).Seconds()
		syscall.Getrusage(syscall.RUSAGE_SELF, &sonra)
		topSure += sure
		fmt.Printf("%s soguk=%v tekrar %d: %.3f sn  minor fault %d  major fault %d\n",
			mod, soguk, t, sure, sonra.Minflt-once.Minflt, sonra.Majflt-once.Majflt)
		if t == tekrar {
			for _, s := range sonuc {
				fmt.Printf("    %8d  %.4f  %s\n", s.ID, s.Skor, s.Metin)
			}
		}
	}
	fmt.Printf("ORTALAMA (%s, soguk=%v, %d tekrar): %.3f sn\n", mod, soguk, tekrar, topSure/float64(tekrar))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "kullanım: milyon yukle|ara [bayraklar]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	klasor := fs.String("klasor", "/tmp/t5", "veri klasörü")
	n := fs.Int("n", 1000000, "yukle: kayıt sayısı")
	mod := fs.String("mod", "mmap", "ara: mmap | read")
	soguk := fs.Bool("soguk", false, "ara: her tekrardan önce dosyayı önbellekten at")
	tekrar := fs.Int("tekrar", 5, "ara: tekrar sayısı")
	k := fs.Int("k", 10, "ara: k")
	soru := fs.String("soru", "kurt ile kuzu derenin kenarında", "ara: sorgu cümlesi")
	fs.Parse(os.Args[2:])
	switch os.Args[1] {
	case "yukle":
		yukle(*klasor, *n)
	case "ara":
		ara(*klasor, *mod, *soguk, *tekrar, *k, *soru)
	default:
		fmt.Fprintln(os.Stderr, "kullanım: milyon yukle|ara [bayraklar]")
		os.Exit(2)
	}
}
