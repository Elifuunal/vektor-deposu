package koordinator

import "testing"

func TestShardHesaplama(t *testing.T) {
	if kaydinShardi(257) != 1 {
		t.Fatal("257 numarali kayit shard 1 olmali")
	}

	if kaydinShardi(512) != 0 {
		t.Fatal("512 numarali kayit shard 0 olmali")
	}
}

func TestOluDugumAtlama(t *testing.T) {
	uyeler := []Uye{
		{ID: 1, Canli: true},
		{ID: 2, Canli: false},
		{ID: 3, Canli: true},
	}

	adaylar := shardAdaylari(1, uyeler)

	if len(adaylar) != 2 {
		t.Fatal("Iki canli dugum bekleniyordu")
	}

	if adaylar[0].ID != 3 || adaylar[1].ID != 1 {
		t.Fatal("Dugum siralamasi hatali")
	}
}

func TestShardHaritasiKurtarma(t *testing.T) {
	katalog := map[uint64]katalogKaydi{
		1: {
			ID:       1,
			Shard:    1,
			Dugumler: []uint32{2, 3},
		},
		257: {
			ID:       257,
			Shard:    1,
			Dugumler: []uint32{2, 4},
		},
	}

	h := shardHaritasiniKur(katalog)

	if h[1][2] != 2 || h[1][3] != 1 || h[1][4] != 1 {
		t.Fatal("Shard haritasi hatali olusturuldu")
	}
}

func TestMevcutKopyaOnceligi(t *testing.T) {
	k := &Kume{
		uyeler: map[uint32]*uyeKaydi{
			1: {Uye: Uye{ID: 1, Canli: true}},
			2: {Uye: Uye{ID: 2, Canli: true}},
			3: {Uye: Uye{ID: 3, Canli: true}},
		},
	}

	y := &ShardYerlesim{
		kume: k,
		harita: shardHaritasi{
			0: {2: 10, 3: 8},
		},
	}

	adaylar := y.yerlesimAdaylari(0)

	if len(adaylar) != 3 ||
		adaylar[0].ID != 2 ||
		adaylar[1].ID != 3 {
		t.Fatal("Mevcut kopyalara oncelik verilmedi")
	}
}

func TestShardYukDengesi(t *testing.T) {
	k := &Kume{
		uyeler: make(map[uint32]*uyeKaydi),
	}

	for i := uint32(1); i <= 5; i++ {
		k.uyeler[i] = &uyeKaydi{
			Uye: Uye{ID: i, Canli: true},
		}
	}

	y := &ShardYerlesim{
		kume:   k,
		kopya:  2,
		harita: make(shardHaritasi),
	}

	sayilar := make(map[uint32]int)

	for id := uint64(1); id <= 10000; id++ {
		shard := kaydinShardi(id)
		adaylar := y.yerlesimAdaylari(shard)

		if len(adaylar) < 2 || adaylar[0].ID == adaylar[1].ID {
			t.Fatal("Iki farkli dugum secilemedi")
		}

		dugumler := []uint32{
			adaylar[0].ID,
			adaylar[1].ID,
		}

		for _, d := range dugumler {
			sayilar[d]++
		}

		y.harita.kayitEkle(katalogKaydi{
			ID:       id,
			Shard:    shard,
			Dugumler: dugumler,
		})
	}

	for i := uint32(1); i <= 5; i++ {
		t.Logf("Dugum %d: %d kayit", i, sayilar[i])

		if sayilar[i] < 3200 || sayilar[i] > 4800 {
			t.Errorf("Dugum %d yuk dengesi sinirini asti", i)
		}
	}
}
