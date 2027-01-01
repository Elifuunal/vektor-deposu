# Dağıtık Vektör Deposu — Şablon

Sistem Programlama 2026–2027 dönem ödevinin şablon reposudur. Ödevin bütün
ayrıntıları (mimari, görevler, testler, puanlama, takvim) ödev metninde
anlatılmaktadır. Bu dosyada yalnızca şablonun nasıl çalıştırıldığı yer almaktadır.

### 📄 [Ödev metni için tıklayınız](odev/ODEV-METNI.md)

- [Ödevin akışı: bir cümle sisteme nasıl girer, bir soru nasıl cevaplanır?](odev/ODEV-AKISI.md)
- [Uygulama: ödevdeki sistem çağrılarının C ve Go örnekleri](uygulama/README.md)

Şablon ilk günden uçtan uca çalışmaktadır: küme kurulmakta, masallar yüklenmekte,
sorular anlamca aranmakta ve dil modeli cevap üretmektedir. Ancak kayıtlar yalnızca
bellekte ve tek kopya tutulmaktadır; bir düğüm `kill -9` ile öldürüldüğünde kayıtlar
kaybolmaktadır. Bu eksikleri gidermek sizin görevinizdir.

## Repo nasıl kullanılmalıdır?

- Bu repo, grubun **yalnızca bir üyesi** tarafından fork'lanmalıdır (sağ üstteki
  **Fork** düğmesi). Diğer üyeler bu fork'a collaborator olarak eklenmeli
  (Settings → Collaborators) ve bütün grup aynı fork üzerinde çalışmalıdır.
- Biten ödev, fork'un `main` dalına **push** edilmeli ya da dallardan pull request
  açılarak fork'un içinde **merge** edilmelidir. Şablon repoya
  (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına konan `v1.0` etiketiyle, en geç **3 Ocak 2027 Pazar 23.59**
  yapılmaktadır (ayrıntılar: [ödev metni, 11.1](odev/ODEV-METNI.md#111-teslim)).
- 3 ve 4 kişilik gruplar için önerilen iş bölümü ve haftalık plan
  [ödev metninin 10. bölümünde](odev/ODEV-METNI.md#10-çalışma-takvimi-ve-iş-bölümü) verilmektedir.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
# ... çalışma ...
git push origin main
git tag v1.0 && git push origin v1.0      # teslim
```

## İçindekiler

| Bileşen | Dosya | Durum |
|---|---|---|
| Küme üyeliği: katılım, kalp atışı, CANLI/OLU | `koordinator/kume.go`, `dugum/uyelik.go` | hazır |
| gRPC arayüzü ve üretilmiş kodu | `proto/kume.proto`, `kumepb/` | hazır |
| Düğümler arası mesaj (Selam) | `dugum/sunucu.go`, `dugum/uyelik.go` | hazır |
| İstemci protokolü (ADD, GET, ASK, ANSWER, STATS, QUIT) | `koordinator/protokol.go`, `koordinator/sunucu.go` | hazır |
| Embedding modeli (çocuk process, pipe) | `koordinator/embedder.go`, `cmd/sahte-embedder` | hazır |
| Dil modeli ile cevap üretme | `koordinator/uretici.go` | hazır |
| Tek komutla çalıştırma | `docker-compose.yml`, `Dockerfile`, `.env` | hazır |
| Ölçüm ve test araçları (`yuk`, `onbellek`, `strace-dugum.sh`) | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | hazır |
| **Görev A:** sistem çağrılarıyla diske yazma | `dugum/disk.go` (yazma, kurtarma), `dugum/disk_ara.go` (arama) | **yapıldı** ([9. bölüm](#9-görev-a-diskdepo)) |
| **Görev B:** shard koordinasyonu, katalog | `koordinator/yerlesim.go` | **yapıldı** (10. ve 11. bölüm) |
| Çökme testi scripti | `scripts/cokme-testi.sh` | **yapıldı** (10. bölüm) |
| Geçici yerine-koyucular | `dugum/bellek.go`, `koordinator/basit_yerlesim.go` | hazır, sonra kullanılmayacak |

## 1. Gereksinimler

- Docker Desktop (Windows, macOS) ya da Docker Engine (Linux)
- `go-baslangic` reposundaki ortam. İmajlar ilk çalıştırmada kendiliğinden
  indirilmektedir (toplam ~2,5 GB, bir kez).
- Docker Desktop'ta en az 4 GB bellek ayrılmış olmalıdır (Settings → Resources).

## 2. Tek komutla çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

1 koordinatör (gerçek embedding modeliyle), 5 depolama düğümü ve dil modeli
başlamaktadır. Düğümler kendiliğinden kümeye katılmakta ve birbirlerine selam
göndermektedir. Durdurmak için Ctrl+C'ye basınız.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

## 3. Masalınızı yükleme ve soru sorma

Grubunuza verilen `grup-NN.txt` dosyasını `veri/` klasörüne kopyalayınız. Sonra:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt
docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Masalınız gelene kadar `veri/ornek-masal.txt` dosyası kullanılabilir; örnek
sorular ve beklenen cevaplar `veri/ornek-sorular.txt` dosyasındadır.
Bütün soruları tek seferde sormak ve beklenen cevabın bulunup bulunmadığını görmek için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt          # yalnızca ASK
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt  # ANSWER da (yavaş)
```

Hazır `BellekDepo` ile 25 sorunun 21'inde doğru cümle ilk 5 sonuç içinde gelmektedir. Kendi
kodunuzla da aynı sonuç alınmalıdır. Kendi masalınız için aynı biçimde (`soru<TAB>beklenen`)
bir soru dosyası yazabilirsiniz.

Komutları elle yazmak için koordinatöre bağlanınız:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding modelinin metinleri nasıl sayılara çevirdiğini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyle oynama

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü `kill -9` ile öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü yeniden başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| 3. düğümün sistem çağrılarını izlemek | `docker compose exec --index 3 dugum sh -c 'strace -f -p $(pidof dugum)'` |
| 3. düğümün veri klasörüne bakmak | `docker compose exec --index 3 dugum ls -l /veri/dugum-3` |
| Kümeyi durdurmak (veriler kalır) | `docker compose down` |
| Kümeyi verileriyle birlikte silmek | `docker compose down -v` |

### 4.1 Ölçüm araçları

Ölçümler (ödev metni, bölüm 8) için şu araçlar hazır verilmektedir. Yük ölçümlerinde
`.env` dosyasında `EMBEDDER=sahte-embedder` kullanınız; gerçek model cümle başına 30–100 ms
harcadığı için sizin kodunuzun süresini gölgelemektedir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD gönderip saniyedeki ADD sayısını ve gecikmeyi ölçmek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK gönderip gecikme dağılımını ölçmek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Bir düğümün sistem çağrılarını bir komut süresince saymak | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Bir dosyanın yüzde kaçının sayfa önbelleğinde olduğunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir dosyayı önbellekten atmak (soğuk önbellek; root gerekmez) | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir komutun süresini, CPU zamanını ve page fault sayılarını görmek | `/usr/bin/time -v <komut>` | M1, M5 |

- `yuk ekle` her seferinde aynı cümleleri üretmektedir (`-tohum`); id'ler `-ilk` ile verilmektedir. Aynı id ikinci kez gönderilirse `ERROR VAR` alınmaktadır.
- `yuk` bilgisayarınızdan da çalıştırılabilmektedir: `go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100`.
- `onbellek bosalt`, `posix_fadvise(POSIX_FADV_DONTNEED)` ile yalnızca verilen dosyanın sayfalarını atmaktadır; `echo 3 > /proc/sys/vm/drop_caches` gibi bütün sistemi etkilememekte ve Docker Desktop'ta da çalışmaktadır. Ardından `onbellek durum` ile %0'a indiği doğrulanmalıdır.
- `strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılmaktadır. R=2 ve 5 düğümde her kayıt yalnızca 2 düğüme gittiği için seçilen düğüm isteklerin bir kısmını görmektedir.

## 5. Ayarlar

`.env` (docker compose kendiliğinden okumaktadır):

| Değişken | Değerler |
|---|---|
| `DUGUM_SAYISI` | düğüm sayısı (varsayılan 5) |
| `DEPO` | `bellek` (hazır) · `disk` (Görev A) |
| `EMBEDDER` | `model-embedder` (gerçek model) · `sahte-embedder` (testler, hızlı ve deterministik) |

`kume.conf` (koordinatör):

| Değişken | Değerler |
|---|---|
| `KOPYA` | her kaydın kaç düğümde saklanacağı, R (varsayılan 2) |
| `YERLESIM` | `basit` (hazır) · `shard` (Görev B) |

Ayar değiştirildikten sonra `docker compose up --build -d` komutunu tekrar çalıştırınız.

## 6. Geliştirme döngüsü

Kodu değiştirdikten sonra yalnızca şu komut yeterlidir; değişen imajlar yeniden
derlenmekte ve değişen konteynerler yeniden başlatılmaktadır:

```bash
docker compose up --build -d
```

Docker Compose olmadan, process'ler hâlinde (strace ve `kill -9` denemeleri için
en kolay yol) `go-baslangic` ortamının içinde:

```bash
bash scripts/yerel-kume.sh 3 disk        # 1 koordinatör + 3 düğüm, sahte-embedder ile
kill -9 $(cat veri/log/dugum-2.pid)
strace -f -e trace=write,fsync -p $(cat veri/log/dugum-1.pid)
bash scripts/yerel-kume.sh durdur
```

## 7. Grupta çok makineli çalıştırma

Gruplar 3–4 kişiden oluşmaktadır; sistem en az iki makinede çalıştırılmaktadır.
Makineler iki türe ayrılmaktadır:

| Makine | Sayı | Çalışan | Script |
|---|---|---|---|
| Dil modeli makinesi | 1 | llama.cpp sunucusu (port 8081) | `scripts/dil-modeli.sh` |
| Küme makineleri | en az 1 | koordinatör (yalnızca birinde, port 7000/7001) ve düğümler (port 7101–7109) | `scripts/kume-makinesi.sh` |

**Her grup dil modelini kendi bilgisayarlarından birinde çalıştırmaktadır;** bölüm
tarafından ortak bir dil modeli sunucusu verilmemektedir. Ekran kartı
gerekmemektedir: Qwen3.5-4B (`orta`) yalnızca işlemciyle de çalışmaktadır (dizüstü
bir işlemcide bir cevap yaklaşık 10–30 saniye). **Dil modeli makinesi olarak belleği
en fazla olan (en az 8 GB) bilgisayarı seçiniz.** Grupta NVIDIA ekran kartlı bir
bilgisayar varsa o seçilip 9B modeli (`buyuk --gpu`) kullanılabilmektedir. Grup
sayısına göre dağılım şöyledir:

| Grup | Dil modeli makinesi | Küme makineleri |
|---|---|---|
| 3 kişi | A | B: koordinatör ve düğümler; C: düğümler |
| 4 kişi | A | B: koordinatör ve düğümler; C ve D: düğümler |

Dil modeli makinesi de isterse düğüm çalıştırabilmektedir (düğümler az bellek
kullanmaktadır). Bütün makineler aynı ağda olmalı ve güvenlik duvarı ilgili
portlara izin vermelidir.

### 7.1 Dil modeli makinesi

```bash
bash scripts/dil-modeli.sh kucuk         # Qwen3.5-0.8B, indirme yok, ~1,5 GB RAM
bash scripts/dil-modeli.sh orta          # Qwen3.5-4B, ~3 GB bir kez indirilir, ~4 GB RAM (önerilen)
bash scripts/dil-modeli.sh buyuk --gpu   # Qwen3.5-9B, ~5,7 GB, NVIDIA ekran kartıyla
```

Script modeli indirmekte (SHA-256 ile doğrulamaktadır), sunucuyu başlatmakta,
bir deneme sorusu göndermekte ve koordinatör makinesinde çalıştırılacak komutu
basmaktadır. Sunucu arka planda çalışmaya devam etmektedir:

```bash
bash scripts/dil-modeli.sh dene          # bir soru gönderip süresini ölçer
docker logs -f vektor-dil-modeli         # günlükler
bash scripts/dil-modeli.sh durdur
```

### 7.2 Küme makineleri

Koordinatör makinesinde (dil modeli 10.0.0.7'de çalışıyorsa):

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Her düğüm **ayrı bir terminalde** başlatılmaktadır; koordinatör makinesi de
düğüm çalıştırabilmektedir. Koordinatörün IP'si 10.0.0.5 ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1     # 1. terminal
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2     # 2. terminal
```

Düğümün adı makinenin IP'sinin son sayısından ve düğüm numarasından
oluşmaktadır: 10.0.0.12 makinesindeki 2. düğüm `dugum-122` adını almakta ve
7102 portunu dinlemektedir. Aynı komut tekrar çalıştırıldığında düğüm aynı
kimlikle ve aynı veri klasörüyle kümeye geri dönmektedir.

| Amaç | Komut |
|---|---|
| Düğümü `kill -9` ile öldürmek | `docker kill -s KILL dugum-122` |
| Düğümü düzgünce durdurmak | düğümün terminalinde Ctrl+C |
| Düğümün sistem çağrılarını izlemek | `docker exec dugum-122 sh -c 'strace -f -p $(pidof dugum)'` |
| Bu makinedeki kümeyi durdurmak | `bash scripts/kume-makinesi.sh durdur` |

Depo türü `.env` dosyasındaki `DEPO` değişkeninden alınmaktadır. IP
kendiliğinden bulunamazsa (Windows/WSL'de) `ipconfig` ile bakılan adres
verilmelidir:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme yaparken (dil modeli makinesine erişim yokken) koordinatör
`yok` ile başlatılabilmektedir; o durumda ANSWER dışındaki bütün komutlar
çalışmaktadır:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` değiştirilirse `kumepb/` yeniden üretilmelidir. `protoc`,
`protoc-gen-go` ve `protoc-gen-go-grpc` kurulu bir ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

Değişikliğin gerekçesi README'nize yazılmalıdır.

## 9. Görev A: DiskDepo

Görev A iki dosyaya bölünmüştür:

| Dosya | Üye | İçerik |
|---|---|---|
| `dugum/disk.go` | 1 | Dosya biçimleri, `Kaydet` (yazma sırası, `fsync`, idempotentlik), açılışta kurtarma (CRC, `ftruncate`), `Getir`, `Sayi`, `Kapat` |
| `dugum/disk_ara.go` | 2 | `mmap` ile eşleme, eşlemenin büyütülmesi, `Ara`, arama kilitleri |


İki dosya arasındaki sözleşme: `AcDiskDepo` kurtarmadan sonra `ilkEsleme()`'yi,
`Kaydet` iki `fsync`'ten sonra `vektorEklendi(id, metinOfset)`'i, `Kapat` da
`eslemeyiKaldir()`'ı çağırmaktadır.

### 9.1 Dosya biçimleri

```
metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin]   (16 bayt başlık + metin)
vektor.dat  [id: uint64][384 × float32]                          (sabit 1544 bayt)
```

Bütün sayılar little-endian'dır. `uzunluk`, metnin karakter değil **bayt** sayısıdır
(Türkçe harfler UTF-8'de 2 bayttır). Dosyalar `O_RDWR|O_CREATE|O_APPEND` ile
açılmaktadır; `O_APPEND` sayesinde her `write` dosyanın sonuna gitmekte, eski
kayıtların üzerine hiçbir zaman yazılmamaktadır. Açılışta klasör de `fsync`
edilmektedir; böylece yeni oluşturulan dosyaların adları da kalıcı olmaktadır.

### 9.2 Kaydet: yazma sırası

1. Vektör 1536 bayt değilse hata dönülmektedir.
2. `yazMu` kilitlenmektedir: aynı anda yalnızca bir `Kaydet` diske yazar.
3. Aynı id daha önce kaydedildiyse hiçbir şey yazılmadan `nil` dönülmektedir (idempotent).
4. `metin.dat` kaydı tek bir `write` ile eklenmekte, ardından `fsync` çağrılmaktadır.
5. `vektor.dat` kaydı tek bir `write` ile eklenmekte, ardından `fsync` çağrılmaktadır.
6. Kayıt `vektorEklendi` ile `Getir` ve `Ara` için görünür yapılmakta, ancak bundan
   sonra `nil` dönülmektedir.

Bir `write` ya da `fsync` hata verirse yarım kalan kısım `ftruncate` ile eski boya
kesilmektedir. Vektör yazılamazsa az önce yazılan metin de geri alınmaktadır; böylece
iki dosya her zaman kayıt kayıt eşleşmektedir.

`strace -f -e trace=write,fsync` ile bir `Kaydet` (örnekte fd 5 = metin.dat, fd 8 = vektor.dat):

```
write(5, "*#\0\0\0\0\0\0\24\0\0\0\366g \231strace denemesi "..., 36) = 36
fsync(5)                          = 0
write(8, "*#\0\0\0\0\0\0\0\0\0\0\0\0\0\0\0\0\0\0\360[q>..."..., 1544) = 1544
fsync(8)                          = 0
```

### 9.3 Açılış ve çökme sonrası kurtarma

`Kaydet` çağrıları `yazMu` ile tek tek yapıldığı için iki dosyadaki kayıtlar aynı
sıradadır: metin.dat'taki i. kayıt ile vektor.dat'taki i. kayıt aynı id'ye aittir.
Kurtarma bu kurala dayanmaktadır:

1. `metin.dat` baştan okunmakta; her kaydın başlığı ve CRC32'si doğrulanmaktadır. İlk
   yarım (başlığı ya da metni eksik) veya CRC'si tutmayan kayıtta durulmaktadır.
2. `vektor.dat` boyutu 1544'e bölünerek tam kayıt sayısı bulunmaktadır; artan baytlar
   yarım kayıttır.
3. İki dosya kayıt kayıt eşleştirilmektedir (i. metin id'si = i. vektör id'si). Eşleşen
   baştaki kısım geçerlidir; iki dosya da bu noktadan itibaren `ftruncate` ile kesilmekte
   ve `fsync` edilmektedir.
4. Geçerli kayıtlarla `id → ofset` haritası kurulmakta, ardından `ilkEsleme()`
   (Üye 2) `vektor.dat`'ı `mmap` ile eşlemektedir.

**İki dosyanın kayıt sayısı farklıysa:** En sık durum, metin yazılmış ama vektör
yazılamadan süreç öldürülmüş olmasıdır. Bu kayıt için `Kaydet` hiç `nil` döndürmemiştir,
yani koordinatöre OK gitmemiştir. Bu yüzden fazla metin kaydı silinmektedir; kimseye söz
verilmemiş bir kaydı silmek "OK bir sözdür" kuralını bozmamaktadır. Koordinatör tekrar
denerse kayıt baştan yazılmaktadır. Ters durumda (metin kaydı bozuk, vektörü sağlam)
vektör de silinmektedir, çünkü metni olmayan bir kayıt ne GET ne ASK ile döndürülebilir.

Onaylanmış bir kayıt kurtarmada asla silinmemektedir: onaydan önce iki dosya da `fsync`
edildiği için bu kaydın iki parçası da diskte tam ve CRC'si doğrudur.

### 9.4 Testler

```
go test -race -v ./dugum/
```

Üye 1'in testleri kayıtları `Getir` ile doğrulamaktadır; `Ara` ve `mmap` testleri Üye 2'ye aittir.

| Test | Dosya | Ne gösterir |
|---|---|---|
| TestTemel | disk_yazma_test.go | Kaydet, Getir, Sayi; olmayan id bulunmaz; yanlış boyutlu vektör reddedilir |
| TestIdempotent | disk_yazma_test.go | Aynı id ikinci kez gelince dosyalar büyümez |
| TestYenidenAcilis | disk_yazma_test.go | Kapat + aç sonrası kayıtlar okunur, yazmaya devam edilir |
| TestYarimKayitlarKesilir | disk_yazma_test.go | Sondaki yarım metin ve yarım vektör kesilir |
| TestBozukCRC | disk_yazma_test.go | CRC'si tutmayan kayıt ve vektörü kesilir |
| TestVektoruOlmayanMetin | disk_yazma_test.go | Vektörü yazılamamış metin kaydı atılır, sonra tekrar yazılabilir |
| TestKill9 | disk_yazma_test.go | Alt süreç yazarken 3 kez `kill -9`; OK almış bütün id'ler okunur |

**T3 (düğüm tarafı):** `bash scripts/yerel-kume.sh 3 disk` ile kurulan kümeye 3001 ADD
gönderilirken dugum-2 `kill -9` ile öldürüldü ve yeniden başlatıldı. OK alan 2139 kaydın
hepsi GET ile okundu.

### 9.5 M2: saniyedeki Kaydet sayısı (fsync ile ve fsync olmadan)

Komut: `bash scripts/m2-olcum.sh` (makine bilgisini basar, her durumda 2000 `Kaydet`'i
3 kez ölçer ve ortalamasını alır; ölçüm `dugum/disk_m2_test.go` içindeki `BenchmarkKaydet` ile
yapılır).

"fsync olmadan" ölçümü yalnızca test sırasında yapılmaktadır: test, `disk.go`'daki
`fsyncCagir` değişkenini geçici olarak boş bir fonksiyonla değiştirir. Bu değişken küçük
harfle başladığı için paket dışından değiştirilemez; düğüm programı her zaman gerçek
`fsync` kullanır.

Makine: Intel Core Ultra 7 155H, 30 GB bellek, NVMe SSD (Micron MTFDKBA1T0QFM, 1 TB),
ext4 (LVM üzerinde), Ubuntu 26.04 LTS (çekirdek 7.0.0-42), Docker'sız Linux, Go 1.26.8.

| Durum | 1. tekrar | 2. tekrar | 3. tekrar | **Ortalama** | Bir Kaydet (ortalama) |
|---|---|---|---|---|---|
| fsync ile | 286,1 | 268,9 | 250,6 | **269 kayıt/sn** | 3,735 ms |
| fsync olmadan | 260.291 | 360.398 | 349.846 | **323.512 kayıt/sn** | 0,003 ms |

`fsync`, Kaydet hızını yaklaşık **1200 kat** düşürmektedir.

**Yorum:**

- **fsync olmadan** bir Kaydet yaklaşık 3 mikrosaniye sürmektedir. Bu sürede iki `write`
  çağrısı yapılır ve yaklaşık 1,6 KB veri yalnızca çekirdeğin page cache'ine (RAM)
  kopyalanır. Diske hiçbir şey gitmez. Üç tekrar arasındaki fark (260 bin ile 360 bin)
  bu kadar kısa işlemlerde işlemci frekansı ve önbellek etkilerinden kaynaklanmaktadır.
- **fsync ile** bir Kaydet yaklaşık 3,7 ms sürmektedir. Her Kaydet'te **iki** `fsync`
  vardır (önce metin.dat, sonra vektor.dat), yani bir `fsync` yaklaşık 1,9 ms'dir. `fsync`
  dönmeden önce çekirdek veriyi SSD'ye yazar. Dosya sona ekleme ile büyüdüğü için
  dosyanın boyu da (inode) değişir, bu yüzden ext4 günlüğü (journal) de diske yazılır.
  Son olarak SSD'ye önbelleğini boşaltma (flush) komutu gönderilir. Dizüstü
  bilgisayar SSD'lerinde genellikle elektrik kesintisine karşı koruma bulunmadığı için SSD,
  veriyi gerçekten kalıcı belleğe yazana kadar bekler. Süreyi büyük ölçüde bu bekleme
  belirlemektedir.
- **fsync'siz sürüm neden kabul edilemez:** `Kaydet` `nil` döndürdüğünde koordinatör
  istemciye OK demektedir. fsync olmadan veri yalnızca RAM'dedir. Elektrik kesilirse ya da
  makine çökerse page cache'teki veri kaybolur ve OK verilmiş kayıtlar yok olur. "OK bir
  sözdür" kuralı bu yüzden her kayıtta `fsync` gerektirmektedir. (Yalnızca sürecin
  `kill -9` ile ölmesi veriyi kaybettirmez, çünkü page cache çekirdeğe aittir. Ödevdeki
  söz ise makinenin çökmesini de kapsamaktadır.)
- Hız, doğruluktan ödün vermeden artırılmak istenirse birden çok Kaydet tek `fsync`
  ile onaylanabilir (grup commit, bonus). Bu ödevde her Kaydet ayrı ayrı `fsync`
  edilmektedir.

## 10. Görev B — Kalıcı katalog ve çökme testleri

### 10.1 Katalog tasarımı

Koordinatörün kayıt bilgilerini kalıcı olarak saklamak amacıyla
`katalog.log` dosyası kullanılmaktadır. Dosya yalnızca sona
ekleme (append-only) yöntemiyle güncellenmektedir.

Her kayıt JSON biçiminde tek satır olarak saklanmaktadır.

| Alan | Açıklama |
|---|---|
| ID | Kaydın benzersiz numarası |
| Shard | Kaydın ait olduğu shard |
| Dugumler | Kaydın kopyalarının bulunduğu düğümler |

### 10.2 Yazma sırası ve kalıcılık

1. Aynı ID'nin daha önce kaydedilip kaydedilmediği kontrol edilir.
2. Eşzamanlı aynı ID istekleri kilit mekanizmasıyla korunur.
3. Seçilen düğümlere paralel Kaydet istekleri gönderilir.
4. R farklı düğümden başarılı cevap beklenir.
5. Kayıt bilgileri katalog.log dosyasına eklenir.
6. fsync ile katalog kaydının kalıcılığı sağlanır.
7. Bellekteki katalog güncellenir ve istemciye OK döndürülür.

Bu sıra, başarılı cevap verilen kayıtların koordinatör
yeniden başlatıldığında bulunabilmesi için uygulanmaktadır.

### 10.3 Koordinatör kurtarma mekanizması

Koordinatör başlatıldığında katalog.log dosyası okunarak
bellekteki katalog yeniden oluşturulmaktadır.

Dosyanın sonunda yarım kalmış bir kayıt bulunması durumunda
geçerli kayıtların sonuna kadar korunması ve yarım bölümün
kesilmesi sağlanmaktadır.

Katalogda bulunmayan kayıtlar GET ve ASK sonuçlarından
ayıklanmaktadır.

### 10.4 Test ortamı

| Parametre | Değer |
|---|---|
| İşletim sistemi | Ubuntu / WSL2 |
| Çalıştırma ortamı | Docker Compose |
| Düğüm sayısı | 5 |
| Kopya sayısı | 2 |
| Depolama | disk |
| Yerleşim | shard |
| Embedder | sahte-embedder |

### 10.5 T1 — Yük dağılımı testi

10.000 ADD isteği 8 eşzamanlı bağlantıyla gönderilmiştir.

| Ölçüt | Sonuç |
|---|---:|
| Toplam istek | 10.000 |
| Başarılı istek | 10.000 |
| Başarı oranı | %100 |
| Toplam süre | 22,91 sn |
| Yazma hızı | 436,6 ADD/sn |
| Ortalama gecikme | 18,32 ms |
| P50 | 17,85 ms |
| P95 | 25,32 ms |
| P99 | 30,00 ms |

| Düğüm | Kayıt sayısı | Ortalamadan sapma |
|---|---:|---:|
| 1 | 4023 | +%0,575 |
| 2 | 4023 | +%0,575 |
| 3 | 3985 | -%0,375 |
| 4 | 3985 | -%0,375 |
| 5 | 3984 | -%0,400 |

R=2 olduğundan toplam 20.000 fiziksel kayıt oluşmuştur.
Düğüm başına ortalama 4.000 kayıttır.

Sapma yüzdesi = (Düğüm kayıt sayısı - Ortalama) / Ortalama × 100

Maksimum mutlak sapma %0,575 olarak hesaplanmıştır.
İstenen ±%20 sınırı sağlanmıştır.

Sonuç: GECTI

### 10.6 T2 — Düğüm çökmesi

Test betiği 10.000 ek kayıt yüklemiş ve 20 sabit ASK
sorgusunun sonuçlarını kaydetmiştir.

Bir depolama düğümü SIGKILL ile durdurulmuştur.

- 10.000 GET isteğinin tamamı doğru metni döndürmüştür.
- 20 sabit ASK 10 sorgusunun sonuçları değişmemiştir.

Test çıktısı:

    T2 yükleme: 10000/10000 ADD onaylandı.
    T2: GECTI (10.000 GET ve 20 ASK)

### 10.7 T3 — Yazma sırasında düğüm çökmesi

ADD işlemleri devam ederken rastgele bir depolama düğümü
SIGKILL ile durdurulmuş ve yeniden başlatılmıştır.

OK cevabı alınan 1.000 kaydın tamamı GET ile doğrulanmıştır.

Test çıktısı:

    T3: GECTI (1000 onaylı kayıt yeniden okundu)

### 10.8 T4 — Koordinatör çökmesi ve kurtarma

Mevcut 21.000 kayda ek olarak 5.000 yeni kayıt yüklenmiştir.
Koordinatör SIGKILL ile durdurulmuş ve yeniden başlatılmıştır.

| Kontrol | Sonuç |
|---|---:|
| Çökme öncesi katalog | 26.000 |
| Çökme sonrası katalog | 26.000 |
| Doğru okunan test kayıtları | 5.000/5.000 |
| Yeni ADD işlemi | Başarılı |
| Yeni kaydın GET işlemi | Başarılı |

Test çıktısı:

    T4 GET: GECTI (5000/5000 dogru kayit)
    OK
    TEXT Kurtarma sonrasi yeni kayit

### 10.9 M3 — Sistem çağrıları ölçümü

Ölçüm tek düğüm, R=1 ve disk depolama kullanılarak
gerçekleştirilmiştir. Böylece bütün yazma istekleri
ölçülen düğüme yönlendirilmiştir.

Kullanılan komut:

    bash scripts/strace-dugum.sh 1 sh -c \
    'yuk ekle -n 1000 -es 1 -ilk 6000000 -tohum 1 &&
    yuk sor -n 100 -k 10 -es 1'

1.000 ADD ve 100 ASK isteği hedeflenmiştir.
STATS çıktısında 1.000 kayıt doğrulanmıştır.

| Sistem çağrısı | Çağrı sayısı | Süre oranı |
|---|---:|---:|
| futex | 13630 | %69,35 |
| nanosleep | 22266 | %10,39 |
| epoll_pwait | 7841 | %9,90 |
| fsync | 2000 | %5,03 |
| write | 5256 | %3,34 |
| read | 6551 | %1,41 |
| pread64 | 2008 | %0,20 |
| mmap | 20 | %0,02 |
| munmap | 2 | %0,00 |

- Toplam sistem çağrısı: 60.029
- Hata dönüşü: 3.655
- strace tarafından raporlanan toplam süre: 22,862072 sn

#### Ölçümün yorumlanması

- fsync: Her kayıt için metin.dat ve vektor.dat dosyalarının
  ayrı ayrı kalıcı hâle getirilmesi nedeniyle 1.000 kayıt
  için 2.000 fsync çağrısı gözlenmiştir.
- futex: İş parçacıkları arasındaki senkronizasyon ve
  bekleme mekanizmalarında kullanılmaktadır.
- nanosleep: Çalışma zamanındaki kısa beklemelerle ilişkilidir.
- epoll_pwait: Ağ ve giriş/çıkış olaylarının beklenmesinde
  kullanılmaktadır.
- write: Dosya ve ağ üzerinden veri yazma işlemlerini içerir.
- read: Dosya ve ağ üzerinden veri okuma işlemlerini içerir.
- pread64: Dosya konumunu değiştirmeden belirli ofsetlerden
  veri okunmasını sağlamaktadır.
- mmap: Dosya eşleme ve çalışma zamanının bellek yönetimi
  işlemlerinde kullanılabilmektedir.

Hata dönüşlerinin 3.230 tanesi read, 421 tanesi futex
çağrılarından kaynaklanmaktadır. Engellemesiz giriş/çıkış
ve senkronizasyon işlemlerinde hata dönüşleri oluşabilir.
Kesin hata nedenleri için ayrıntılı strace kaydı gereklidir.

Süre yüzdeleri strace tarafından izlenen sistem çağrılarına
aittir ve uygulamanın toplam çalışma süresiyle aynı anlamı
taşımamaktadır.

## 11. Görev B — Shard yerleşimi ve dağıtık sorgulama

### 11.1 Shard haritası ve yerleşim stratejisi

Sistemde 256 mantıksal shard kullanılmaktadır.
Her kaydın shard numarası aşağıdaki formülle hesaplanmaktadır.

    shard = id % 256

Örnek olarak 1, 257 ve 513 numaralı kayıtlar aynı
shard içerisinde bulunmaktadır.

256 shard seçilmesinin amacı kayıtları küçük gruplara
ayırarak düğümler arasında dengeli dağıtım sağlamaktır.

Düğümler kimlik numaralarına göre sıralanmaktadır.
Başlangıç konumu aşağıdaki formülle belirlenmektedir.

    baslangic = shard % dugum_sayisi

Aday düğümler başlangıç konumundan itibaren dairesel
olarak sıralanmaktadır. Ölü düğümler atlanmaktadır.

### 11.2 Kalıcı shard haritası

Shard haritası aşağıdaki veri yapısıyla tutulmaktadır.

    map[uint32]map[uint32]uint64

Dış anahtar shard numarasını, iç anahtar düğüm
kimliğini, değer ise ilgili düğümde bulunan shard
kayıtlarının sayısını göstermektedir.

Koordinatör yeniden başlatıldığında katalog.log
dosyasındaki kayıtlar okunarak harita oluşturulmaktadır.

Başarılı her ADD işleminden sonra harita güncellenmektedir.

Mevcut shard kayıtlarının daha fazla bulunduğu canlı
düğümlere öncelik verilmektedir. Eşitlik durumunda
başlangıçtaki dairesel sıralama korunmaktadır.

Yeni düğümler boş shard atamalarında ve yedek düğüm
seçiminde kullanılabilmektedir. Mevcut kayıtlar otomatik
olarak yeni düğümlere taşınmamaktadır.

### 11.3 Paralel kayıt işlemi (ADD)

- Katalog ve devam eden ADD işlemleri kontrol edilir.
- Aynı ID için eşzamanlı kayıt işlemleri engellenir.
- Shard haritasından uygun canlı düğümler seçilir.
- R farklı düğüme goroutine kullanılarak paralel
  Kaydet istekleri gönderilir.
- Her Kaydet çağrısına 3 saniye zaman aşımı uygulanır.
- Başarısız düğümlerin yerine sıradaki adaylar denenir.
- R başarılı onay alınamazsa ErrYetersizKopya döndürülür.
- Başarılı kayıtlar kalıcı kataloğa eklenir.

### 11.4 Kopya değiştirme (GET)

İstenen ID öncelikle katalogda aranır.

Kayıt bulunamazsa ErrBulunamadi döndürülür.
Kopyaların bulunduğu canlı düğümler öncelikli olarak
denenir. Her Getir çağrısına 1 saniye zaman aşımı uygulanır.

Bir düğüm cevap vermezse sonraki kopyaya geçilir.
Hiçbir kopyadan cevap alınamazsa ErrErisilemez döndürülür.

### 11.5 Scatter-Gather sorgulama (ASK)

Soru vektörü bütün canlı düğümlere paralel olarak
gönderilmektedir. Her düğüm için 2 saniyelik zaman
aşımı uygulanmaktadır.

Gelen sonuçlar aşağıdaki işlemlerden geçirilmektedir.

1. Katalogda bulunmayan kayıtlar ayıklanır.
2. Gerektiğinde düğümden daha geniş sonuç listesi istenir.
3. Aynı ID'ye sahip sonuçlar tekilleştirilir.
4. En yüksek benzerlik skoru korunur.
5. Sonuçlar azalan skor sırasına göre sıralanır.
6. Eşit skorlarda küçük ID önceliklidir.
7. En yüksek skorlu k sonuç istemciye gönderilir.

### 11.6 Güncellenmiş algoritmanın T1 sonuçları

| Ölçüt | Sonuç |
|---|---:|
| Düğüm sayısı | 5 |
| Kopya sayısı | 2 |
| Başarılı ADD | 10.000 |
| Toplam süre | 22,12 sn |
| Yazma hızı | 452 ADD/sn |
| Ortalama gecikme | 17,69 ms |
| P50 | 17,32 ms |
| P95 | 24,15 ms |
| P99 | 27,65 ms |

| Düğüm | Kayıt sayısı | Sapma |
|---|---:|---:|
| 1 | 4023 | +%0,575 |
| 2 | 4023 | +%0,575 |
| 3 | 3985 | -%0,375 |
| 4 | 3985 | -%0,375 |
| 5 | 3984 | -%0,400 |

Ortalama = 10.000 × 2 / 5 = 4.000

Kabul edilen alt sınır = 3.200

Kabul edilen üst sınır = 4.800

Maksimum mutlak sapma %0,575 olarak hesaplanmıştır.
Ödevde belirtilen ±%20 yük dengesi koşulu sağlanmıştır.

### 11.7 Birim testleri

| Test | Sonuç |
|---|---|
| TestShardHesaplama | GEÇTİ |
| TestOluDugumAtlama | GEÇTİ |
| TestShardHaritasiKurtarma | GEÇTİ |
| TestMevcutKopyaOnceligi | GEÇTİ |
| TestShardYukDengesi | GEÇTİ |

Testler Go race detector etkinleştirilerek çalıştırılmıştır.

    go test -count=1 -race -v ./koordinator

### 11.8 Güncellenmiş algoritmanın çökme testleri

    T2 yükleme: 10000/10000 ADD onaylandı.
    T2: GECTI (10.000 GET ve 20 ASK)
    T3: GECTI (1000 onaylı kayıt yeniden okundu)

Koordinatör SIGKILL ile durdurulup yeniden başlatıldığında
katalogdaki 21.000 kayıt korunmuştur. İki örnek eski kayıt
başarıyla okunmuş ve yeni bir kayıt eklenebilmiştir.

## Görev 2: `mmap` ile arama (Üye 2)

### Dosyalar

| Dosya | Ne yapar |
|---|---|
| `dugum/disk_ara.go` | Görev 2'nin kodu: `mmap` ile eşleme, eşlemenin büyütülmesi, `Ara`, kilitler |
| `dugum/disk.go` | Görev 1'in kodu (`Kaydet`, kurtarma, `Getir`, `DiskDepo` alanları); `Kaydet` sonunda `vektorEklendi`'yi çağırır |
| `dugum/disk_test.go` | 5 test: BellekDepo ile aynı sonuç, idempotent `Kaydet`, eşlemenin büyümesi ve eşzamanlılık, yetim vektör, yarım vektör kaydı |
| `cmd/milyon/main.go` | T5 için 1.000.000 kayıt yükleme ve M1 ölçümü |

Çalıştırma:

```bash
go test -race ./dugum
go run ./cmd/milyon yukle -klasor /tmp/t5 -n 1000000
go run ./cmd/milyon ara -klasor /tmp/t5 -mod mmap -tekrar 5
go run ./cmd/milyon ara -klasor /tmp/t5 -mod read -tekrar 5
go run ./cmd/milyon ara -klasor /tmp/t5 -mod mmap -soguk -tekrar 5
```

### 1. Dosyayı belleğe eşlemek (`mmap`)

`vektor.dat`, `syscall.Mmap(fd, 0, kapasite, PROT_READ, MAP_SHARED)` ile eşlenir. Dosya Go'da sıradan bir `[]byte` gibi görünür: `esleme[i*1544 : (i+1)*1544]` i'nci kayıttır. `read` çağrısı ve kopya yoktur; sayfalar ilk dokunulduğunda **page fault** ile çekirdek tarafından getirilir.

### 2. Eşlemenin büyütülmesi

- Eşleme dosyadan **büyük** bir pencereyle açılır: önce 64 MB, dosya bunu aşınca **ikiye katlanır** (64 → 128 → … → 2 GB).
- Linux'ta `MAP_SHARED` eşleme sayfa önbelleğinin kendisidir. Dosya sonuna `write` ile eklenen kayıt, eşleme yeniden kurulmadan **aynı pencerede hemen görünür**.
- Dosya pencereyi aşınca (`vektorSon > len(esleme)`) `buyut()` çalışır: **önce yeni ve daha büyük `mmap`, başarılıysa eski eşlemenin `munmap`'i**. `mmap` başarısız olursa eski eşleme kullanımda kalır.
- Katlama sayesinde 1.000.000 kayıtta (yaklaşık 1,5 GB) yalnızca ~5 yeniden eşleme yapılır. Her kayıtta eşleseydik 1.000.000 kez `mmap`/`munmap` olurdu.

**Tuzak:** Dosya sonunun ötesindeki bir sayfaya dokunmak **SIGBUS** üretir ve süreci çökertir. Bu yüzden `Ara` yalnızca ilk `adet` kayda bakar; `adet` ancak kayıt diske yazılıp `fsync` yapıldıktan **sonra** artırılır. Okunan her bayt dosyanın içindedir.

Alternatif olarak Linux'a özgü `mremap` tek çağrıda büyütebilirdi; taşınabilir olduğu için önce `mmap` sonra `munmap` seçildi.

### 3. Arama (brute-force iç çarpım)

`TaraBayt`, her kaydın 384 sayısını sorguyla çarpıp toplar (`vektor.IcCarpim` ile aynı hesap). Vektörler birim uzunlukta olduğu için bu kosinüs benzerliğidir.

1.000.000 sonucu dizip sıralamak (`EnIyiK`) yerine **en iyi k tanesi küçük, sıralı bir dizide** tutulur. Her kayıt önce en kötü sonuçla karşılaştırılır; neredeyse hepsi burada elenir. Sıralama kuralı `EnIyiK` ile aynıdır (büyük skor önce, eşitse küçük id önce); bu yüzden `TestAraBellekDepoIleAyni` sonuçların BellekDepo ile birebir aynı olduğunu doğrular.

Sonuçlarda yalnızca k kaydın metni `metin.dat`'tan `pread` ile okunur.

### 4. Yazma sürerken arama (kilitler)

Üç kilit ve bir atomik sayaç vardır:

| Ne | Kim alır | Neden |
|---|---|---|
| `yazMu` (Mutex) | Yalnızca `Kaydet` | Kaydet'ler dosya sonuna sırayla yazsın. **`Ara` bu kilide hiç dokunmaz**; yavaş `fsync` aramayı bekletmez. |
| `eslemeMu` (RWMutex) | `Ara`: tarama boyunca `RLock`. Büyütme: `Lock` | `Ara` okurken bölge altından `munmap` edilemesin. Birden çok `Ara` aynı anda çalışabilir. |
| `haritaMu` (RWMutex) | Çok kısa süreli | `id → ofset` haritası ve `vektorVar` |
| `adet` (atomik) | `Kaydet` yazar, `Ara` okur | `Ara` başta bir kez okur: o anda **bitmiş** kayıtları görür, yarım kaydı asla görmez. |

`Kaydet`'in sırası: `metin.dat` + `fsync` → `vektor.dat` + `fsync` → (gerekirse büyüt) → haritayı güncelle → `adet`'i artır. "Önce harita, sonra adet" sayesinde `Ara` yeni kaydı gördüğü anda metnini de bulur.

İlk sürümde tek bir `RWMutex` kullanılmıştı; 0,5 sn süren bir `Ara` sırasında `Kaydet` bekliyordu. Kilitler ayrıldıktan sonra `Kaydet`, sürmekte olan bir `Ara`yı beklemez. Bu, tasarımın gerekçesidir: normal bir `Kaydet` yalnızca `yazMu` alır, `eslemeMu` yalnızca eşleme büyütülürken (1.000.000 kayıtta toplam ~5 kez) kısa süreli alınır.

### 5. Açılış ve yetim vektörler

Kurtarmadan sonra `ilkEsleme()` dosyayı eşler ve her kaydın ilk 8 baytını (id) okuyarak "vektörü olan id'ler" kümesini kurar. `metin.dat`'ta karşılığı olmayan (yetim) vektör `vektorVar`'a **eklenmez**: aramada atlanır ve aynı id yeniden `Kaydet` ile gelirse kayıt baştan yazılabilir. Dosyada aynı id'nin iki vektörü olursa `TaraBayt` id'yi sonuçlarda bir kez gösterir.

## T5 sonucu

Ölçüm bilgisayarı: Intel Core Ultra 7 155H, 30 GB bellek, NVMe SSD (Micron MTFDKBA1T0QFM, 1 TB), Ubuntu 26.04 LTS (çekirdek 7.0.0-48), Docker'sız Linux. 1.000.000 kayıt: `vektor.dat` 1.544.000.000 bayt (1544 × 1.000.000).

    go run ./cmd/milyon yukle -klasor ~/t5 -n 1000000
    bash scripts/t5-olcum.sh

`milyon yukle` 8,6 sn, ardından `AcDiskDepo` (kurtarma + `mmap`) 1,0 sn sürdü. Kayıtlar düğüme doğrudan yazıldığı için `t5-olcum.sh` koordinatörün `katalog.log` dosyasını da üretir. Küme tek düğümlüdür, `KOPYA=1`.

| `yuk sor -n 50 -k 10` | Ortalama | p50 | p99 | En çok |
|---|---|---|---|---|
| 1. tekrar | 242,5 ms | 240,3 ms | 298,3 ms | 298,3 ms |
| 2. tekrar | 259,9 ms | 249,4 ms | 357,2 ms | 357,2 ms |
| 3. tekrar | 252,0 ms | 248,9 ms | 344,6 ms | 344,6 ms |
| **Ortalama** | **251,5 ms** | | | |

Geçme koşulu `ASK 10`'un sıcak önbellekte **2 saniyenin altında** kalmasıdır. 150 sorgunun en yavaşı 357 ms sürdü: **T5 GEÇTİ**. Uçtan uca süre, M1'deki yalnız `Ara` süresine (0,250 sn) çok yakındır; sürenin neredeyse tamamı düğümdeki taramadır, ağ ve gRPC payı küçüktür.

**Yazma sürerken arama:** 2.000 ADD (8 bağlantı) gönderilirken 30 `ASK 10` çalıştırıldı. ADD'lerin hepsi `OK` aldı, `ASK`'ların hepsi cevap verdi (ortalama 236,5 ms, en çok 281,8 ms) ve kayıt sayısı 1.000.000'dan 1.002.000'a çıktı. Arama süresi artmadı, çünkü `Ara` yavaş `fsync`'i bekleyen `yazMu` kilidini almaz.

## M1 ölçümü

1.000.000 vektörlü tek düğümde `ASK 10` karşılığı (`DiskDepo.Ara`) süresi. `read` yöntemi her aramada bütün `vektor.dat`'ı belleğe okuyup aynı taramayı yapar. Fault sayıları `getrusage` ile alınmıştır. Ölçüm bilgisayarı ve veriler T5 ile aynıdır.

    go run ./cmd/milyon ara -klasor ~/t5 -mod mmap -tekrar 5
    go run ./cmd/milyon ara -klasor ~/t5 -mod read -tekrar 5
    go run ./cmd/milyon ara -klasor ~/t5 -mod mmap -soguk -tekrar 3
    go run ./cmd/milyon ara -klasor ~/t5 -mod read -soguk -tekrar 3

| Yöntem | Önbellek | Tekrar | Süreler (sn) | Ortalama | Minor fault | Major fault |
|---|---|---|---|---|---|---|
| `mmap` | sıcak | 5 | 0,292 · 0,254 · 0,233 · 0,224 · 0,249 | **0,250 sn** | 0–1 | 0 |
| `read` | sıcak | 5 | 0,661 · 0,940 · 0,505 · 0,519 · 0,574 | **0,640 sn** | ilk iki tekrarda ~377.600, sonra 17–46 | 0 |
| `mmap` | soğuk | 3 | 1,067 · 1,044 · 1,040 | **1,050 sn** | ~11.785 | 0–1 |
| `read` | soğuk | 3 | 1,282 · 1,186 · 1,340 | **1,269 sn** | ilk iki tekrarda ~377.600, sonra 34 | 0 |

**Yorum:**

- **Sıcak önbellekte `mmap` yaklaşık 2,6 kat hızlıdır.** `read` her aramada 1,5 GB'ı sayfa önbelleğinden sürecin kendi belleğine kopyalar. `mmap`'te bu kopya yoktur, sayfa önbelleğindeki sayfalar doğrudan okunur.
- **`read`'deki ~377.600 minor fault**, kopyanın yazıldığı yeni bellekten gelir: 1.544.000.000 / 4096 ≈ 377.000 sayfa, her birine ilk dokunuşta bir fault. Sonraki tekrarlarda Go aynı belleği yeniden kullandığı için fault neredeyse kalmaz. Süre yine de `mmap`'ten uzundur, çünkü kopya her seferinde yapılır.
- **Sıcak `mmap`'te fault neredeyse sıfırdır**, çünkü açılışta `ilkEsleme` id'leri okurken sayfaları zaten eşlemiştir.
- **Soğuk önbellekte** veri önce SSD'den okunur. `mmap` yaklaşık 0,8 sn yavaşlar (1,5 GB / 0,8 sn ≈ 1,9 GB/sn). İki yöntem de aynı diski beklediği için aradaki fark azalır.
- **Soğukta major fault'un 0–1 çıkması** verinin diskten gelmediği anlamına gelmez. Tarama sıralı olduğu için çekirdek sonraki sayfaları önceden okur (readahead); süreç sayfaya geldiğinde sayfa çoğunlukla önbelleğe girmiştir ya da girmek üzeredir ve fault minor sayılır. Bir fault'ta komşu sayfalar da eşlendiği için (fault-around) sayı 377.000 değil ~11.785'tir, yani fault başına ortalama 32 sayfa.
- Soğuk ölçümde önce `madvise(MADV_DONTNEED)` ile sayfa tablosu girişleri, sonra `posix_fadvise(DONTNEED)` ile dosya sayfa önbelleğinden atılır. Eşlenmiş sayfalar yalnızca `posix_fadvise` ile atılamaz; `DiskDepo.OnbellektenAt()` yalnızca bu ölçüm için vardır.

## İş bölümü

| Üye | Görev | Yazdığı kısım | Test ve ölçüm |
|---|---|---|---|
| Elif | Görev A: yazma ve kurtarma | `dugum/disk.go`: dosya biçimleri, yazma sırası, `fsync`, idempotent kayıt, çökme sonrası kurtarma | `disk_yazma_test.go`, T3'ün düğüm tarafı, M2; M1 ve T5 (Hilal ile) |
| Hilal | Görev A: arama | `dugum/disk_ara.go`: `mmap` ile arama, eşlemenin büyütülmesi, eşzamanlılık; `cmd/milyon` | `disk_test.go`; M1 ve T5 (Elif ile) |
| Mustafa Salih | Görev B: shard yerleşimi | `koordinator/yerlesim.go`, `shard_haritasi.go`, `shard_kopya.go`: shard haritası, `R` kopya, GET, ASK; eşzamanlı ADD kontrolü (Tarık ile) | `shard_haritasi_test.go`, T1 |
| Tarık | Görev B: katalog ve çökme testleri | `koordinator/katalog.go`: kalıcı katalog, koordinatör kurtarma; eşzamanlı ADD kontrolü (Mustafa Salih ile); `scripts/cokme-testi.sh`; çok makineli kurulum | `katalog_test.go`, T2, T3, T4, M3 |
