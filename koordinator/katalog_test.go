package koordinator

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestYeniShardYerlesimKatalogKurtarma(t *testing.T) {
	dizin := t.TempDir()
	yol := filepath.Join(dizin, "katalog.log")
	saglam := `{"id":7,"shard":2,"dugumler":[1,3]}` + "\n"
	yarim := `{"id":8,"shard":`

	if err := os.WriteFile(yol, []byte(saglam+yarim), 0640); err != nil {
		t.Fatal(err)
	}

	yerlesim, err := YeniShardYerlesim(nil, 2, dizin)
	if err != nil {
		t.Fatal(err)
	}

	beklenen := map[uint64]katalogKaydi{
		7: {ID: 7, Shard: 2, Dugumler: []uint32{1, 3}},
	}
	if !reflect.DeepEqual(yerlesim.katalog, beklenen) {
		t.Fatalf("katalog = %+v, beklenen = %+v", yerlesim.katalog, beklenen)
	}

	icerik, err := os.ReadFile(yol)
	if err != nil {
		t.Fatal(err)
	}
	if string(icerik) != saglam {
		t.Fatalf("kurtarma sonrası dosya = %q, beklenen = %q", icerik, saglam)
	}
}

func TestKatalogKaydiEkleVeYenidenAc(t *testing.T) {
	dizin := t.TempDir()
	yol := filepath.Join(dizin, "katalog.log")
	ilkSatir := `{"id":7,"shard":2,"dugumler":[1,3]}` + "\n"
	if err := os.WriteFile(yol, []byte(ilkSatir), 0640); err != nil {
		t.Fatal(err)
	}

	dosya, err := os.OpenFile(yol, os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		t.Fatal(err)
	}
	yeniKayit := katalogKaydi{ID: 8, Shard: 4, Dugumler: []uint32{2, 3}}
	yazmaHatasi := katalogKaydiEkle(dosya, yeniKayit)
	kapatmaHatasi := dosya.Close()
	if yazmaHatasi != nil {
		t.Fatal(yazmaHatasi)
	}
	if kapatmaHatasi != nil {
		t.Fatal(kapatmaHatasi)
	}

	yerlesim, err := YeniShardYerlesim(nil, 2, dizin)
	if err != nil {
		t.Fatal(err)
	}
	beklenen := map[uint64]katalogKaydi{
		7: {ID: 7, Shard: 2, Dugumler: []uint32{1, 3}},
		8: yeniKayit,
	}
	if !reflect.DeepEqual(yerlesim.katalog, beklenen) {
		t.Fatalf("katalog = %+v, beklenen = %+v", yerlesim.katalog, beklenen)
	}
}
