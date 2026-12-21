package koordinator

import (
	"context"
	"time"

	"vektordeposu/kumepb"
)

// kopyalariYaz, yalnızca Kaydet çağrısı başarılı olan düğümlerin ID'lerini döndürür.
func (y *ShardYerlesim) kopyalariYaz(ctx context.Context, shard uint32, id uint64, metin string, v []byte) ([]uint32, error) {
	adaylar := shardAdaylari(shard, y.kume.CanliUyeler())
	if len(adaylar) < y.kopya {
		return nil, ErrYetersizKopya
	}

	onaylar := make([]uint32, 0, y.kopya)
	for len(onaylar) < y.kopya && len(adaylar) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		turBoyutu := min(y.kopya-len(onaylar), len(adaylar))
		tur := adaylar[:turBoyutu]
		adaylar = adaylar[turBoyutu:]

		type sonuc struct {
			dugumID uint32
			err     error
		}
		sonuclar := make(chan sonuc, turBoyutu)
		for _, aday := range tur {
			go func(dugumID uint32) {
				err := y.dugumeKaydet(ctx, dugumID, id, metin, v)
				sonuclar <- sonuc{dugumID: dugumID, err: err}
			}(aday.ID)
		}
		for range tur {
			sonuc := <-sonuclar
			if sonuc.err == nil {
				onaylar = append(onaylar, sonuc.dugumID)
			}
		}
	}

	if len(onaylar) < y.kopya {
		return nil, ErrYetersizKopya
	}
	return onaylar, nil
}

func (y *ShardYerlesim) dugumeKaydet(ctx context.Context, dugumID uint32, id uint64, metin string, v []byte) error {
	istemci, err := y.kume.Istemci(dugumID)
	if err != nil {
		return err
	}

	ctx, iptal := context.WithTimeout(ctx, 3*time.Second)
	defer iptal()
	_, err = istemci.Kaydet(ctx, &kumepb.KaydetIstek{Id: id, Metin: metin, Vektor: v})
	return err
}
