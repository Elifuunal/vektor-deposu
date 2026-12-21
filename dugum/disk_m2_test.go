package dugum

// M2 ölçümü: saniyedeki Kaydet sayısı, her kayıtta fsync ile ve fsync olmadan.
//
// Çalıştırma (repo klasöründe):  bash scripts/m2-olcum.sh
// ya da elle:
//
//	M2_KLASOR=$PWD/veri/m2 go test -run '^$' -bench '^BenchmarkKaydet$' -benchtime 2000x -count 3 ./dugum/
//
// M2_KLASOR verilmezse geçici klasör kullanılır. Bazı sistemlerde /tmp RAM'de
// (tmpfs) durduğu için orada fsync diske gitmez; bu yüzden script, ölçümü repo
// içindeki veri/ klasöründe (gerçek diskte) yapmaktadır.

import (
	"fmt"
	"os"
	"testing"

	"vektordeposu/vektor"
)

func BenchmarkKaydet(b *testing.B) {
	b.Run("fsync", func(b *testing.B) { kaydetOlc(b) })
	b.Run("fsyncsiz", func(b *testing.B) {
		// YALNIZCA ÖLÇÜM İÇİN: fsync yerine hiçbir şey yapmayan fonksiyon.
		// Bu durumda Kaydet veriyi sadece page cache'e bırakır; elektrik
		// kesilirse OK verilmiş kayıtlar kaybolabilir. Teslim edilen kodda
		// fsync zorunludur.
		eski := fsyncCagir
		fsyncCagir = func(int) error { return nil }
		defer func() { fsyncCagir = eski }()
		kaydetOlc(b)
	})
}

func kaydetOlc(b *testing.B) {
	ust := os.Getenv("M2_KLASOR")
	if ust == "" {
		ust = b.TempDir()
	}
	if err := os.MkdirAll(ust, 0o755); err != nil {
		b.Fatal(err)
	}
	klasor, err := os.MkdirTemp(ust, "m2-")
	if err != nil {
		b.Fatal(err)
	}
	defer os.RemoveAll(klasor)

	d, err := AcDiskDepo(klasor)
	if err != nil {
		b.Fatal(err)
	}
	defer d.Kapat()

	// Vektörü ve metinleri ölçümden önce hazırla; ölçülen yalnızca Kaydet olsun.
	v := vektor.Kodla(testVektor(1))
	metinler := make([]string, b.N)
	for i := range metinler {
		metinler[i] = fmt.Sprintf("M2 ölçüm kaydı %d: bir varmış bir yokmuş", i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := d.Kaydet(uint64(i+1), metinler[i], v); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "kayit/sn")
}
