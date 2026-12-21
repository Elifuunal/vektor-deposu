package koordinator

import "sort"

const shardSayisi = 256

// Her kayıt sabit bir shard numarasına eşlenir.
func kaydinShardi(id uint64) uint32 {
	return uint32(id % shardSayisi)
}

// Üyeler ID sırasıyla gelir.
// Başlangıç noktası bütün kayıtlı üyeler üzerinden hesaplanır.
// Geçici olarak ölü üyeler aday listesinden çıkarılır.
func shardAdaylari(shard uint32, uyeler []Uye) []Uye {
	if len(uyeler) == 0 {
		return nil
	}

	baslangic := int(shard % uint32(len(uyeler)))
	adaylar := make([]Uye, 0, len(uyeler))

	for i := 0; i < len(uyeler); i++ {
		uye := uyeler[(baslangic+i)%len(uyeler)]

		if uye.Canli {
			adaylar = append(adaylar, uye)
		}
	}

	return adaylar
}

// shardHaritasi, her shard'ın hangi düğümlerde kaç kayıt
// kopyası bulunduğunu tutar.
type shardHaritasi map[uint32]map[uint32]uint64

// Katalogdaki kayıtların gerçek konumlarından haritayı oluşturur.
func shardHaritasiniKur(katalog map[uint64]katalogKaydi) shardHaritasi {
	harita := make(shardHaritasi)

	for _, kayit := range katalog {
		harita.kayitEkle(kayit)
	}

	return harita
}

// Yeni kaydın bulunduğu düğümlerin sayaçlarını artırır.
// Eşzamanlı kullanımda çağıran yazma kilidini tutmalıdır.
func (h shardHaritasi) kayitEkle(kayit katalogKaydi) {
	if h[kayit.Shard] == nil {
		h[kayit.Shard] = make(map[uint32]uint64)
	}

	for _, dugumID := range kayit.Dugumler {
		h[kayit.Shard][dugumID]++
	}
}

// yerlesimAdaylari, mevcut shard kopyalarının bulunduğu
// canlı düğümlere kayıt sayısına göre öncelik verir.
func (y *ShardYerlesim) yerlesimAdaylari(shard uint32) []Uye {
	adaylar := shardAdaylari(shard, y.kume.Uyeler())

	y.mu.RLock()
	sayilar := make(map[uint32]uint64)

	for id, sayi := range y.harita[shard] {
		sayilar[id] = sayi
	}

	y.mu.RUnlock()

	// Eşitlik durumunda başlangıçtaki shard sırası korunur.
	sort.SliceStable(adaylar, func(i, j int) bool {
		return sayilar[adaylar[i].ID] > sayilar[adaylar[j].ID]
	})

	return adaylar
}
