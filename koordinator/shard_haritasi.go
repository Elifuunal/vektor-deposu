package koordinator

const shardSayisi = 256

func kaydinShardi(id uint64) uint32 {
	return uint32(id % shardSayisi)
}

// shardAdaylari, ID sırasındaki canlı üyeleri shard'a göre döndürür.
func shardAdaylari(shard uint32, uyeler []Uye) []Uye {
	if len(uyeler) == 0 {
		return nil
	}
	baslangic := int(shard % uint32(len(uyeler)))
	adaylar := make([]Uye, 0, len(uyeler))
	adaylar = append(adaylar, uyeler[baslangic:]...)
	return append(adaylar, uyeler[:baslangic]...)
}
