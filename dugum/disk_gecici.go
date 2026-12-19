package dugum

// GEÇİCİ DOSYA: Üye 2'nin dugum/disk_ara.go dosyası repoya girene kadar paketin
// derlenebilmesi için vardır. disk.go'nun çağırdığı üç fonksiyonun en sade
// hâlini ve henüz yazılmamış Ara'yı içerir. Üye 2'nin dosyası geldiğinde bu
// dosya silinmelidir:   git rm dugum/disk_gecici.go

import "vektordeposu/vektor" // Sonuc

// ilkEsleme: Üye 2'nin sürümü vektor.dat'ı mmap ile eşler. Burada eşleme yoktur.
func (d *DiskDepo) ilkEsleme() error {
	d.adet.Store(d.vektorSon / vektorKayit)
	return nil
}

// vektorEklendi: yeni kaydı Getir ve Sayi için görünür yapar.
func (d *DiskDepo) vektorEklendi(id uint64, metinOfset int64) error {
	d.haritaMu.Lock()
	d.ofset[id] = metinOfset
	d.vektorVar[id] = true
	d.haritaMu.Unlock()
	d.adet.Store(d.vektorSon / vektorKayit)
	return nil
}

// eslemeyiKaldir: Üye 2'nin sürümü munmap yapar. Burada eşleme olmadığı için boştur.
func (d *DiskDepo) eslemeyiKaldir() error { return nil }

// Ara: Üye 2 tarafından disk_ara.go'da yazılacaktır.
func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	return nil, ErrYapilmadi
}
