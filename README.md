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
| **Görev A:** sistem çağrılarıyla diske yazma | `dugum/disk.go` | **★ sizin** |
| **Görev B:** shard koordinasyonu, katalog | `koordinator/yerlesim.go` | **★ sizin** |
| Çökme testi scripti | `scripts/cokme-testi.sh` | **★ sizin** |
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

Ölçüm bilgisayarı: Intel Xeon 2,30 GHz, 4 çekirdek, 15 GB RAM, Linux 6.18 (bulut sanal makinesi; grup üyelerinin kişisel makinesi değil). 1.000.000 kayıt: `vektor.dat` 1.544.000.000 bayt (1544 × 1.000.000).

- `milyon yukle`: 5,6 sn; ardından `AcDiskDepo` (kurtarma + `mmap`): 1,0 sn.
- Uçtan uca, tek düğümlü gerçek kümeyle (`yerel-kume.sh 1 disk`, `yuk sor -n 50 -k 10`): `ASK 10` ortalama **541 ms**, p99 **588 ms**. Bu süreye ağ, gRPC ve düğümdeki `Ara` dâhildir; yalnız `Ara` süresi M1'deki 0,43 sn'dir.
- Yazma sürerken arama: aynı anda 2.000 ADD gönderilirken 30 `ASK` çalıştı. `ASK`'ların hepsi cevap verdi, 2.000 ADD'in hepsi `OK` döndü, kayıt sayısı 1.000.000 → 1.002.000.

T5 geçme koşulu: 1.000.000 kayıtlı tek düğümde `ASK 10` **2 saniyenin altında**. Ölçülen en yüksek değer 588 ms olduğundan **T5 geçti**.

## M1 ölçümü

1.000.000 vektörlü tek düğümde `ASK 10` karşılığı (`DiskDepo.Ara`) süresi; `read` bütün dosyayı okuyup aynı taramayı yapar. Fault sayıları `getrusage` ile alınmıştır.

Ölçüm bilgisayarı: Intel Xeon 2,30 GHz, 4 çekirdek, 15 GB RAM, Linux 6.18 (bulut sanal makinesi).

| Yöntem | Önbellek | Tekrar | Ortalama | Minor fault | Major fault |
|---|---|---|---|---|---|
| `mmap` (`DiskDepo.Ara`) | sıcak | 5 | **0,433 sn** | ~0 | 0 |
| `read` (dosyanın tamamı + `TaraBayt`) | sıcak | 3 | **1,087 sn** | ~377.600 (ilk tekrarlarda) | 0 |
| `mmap` (`DiskDepo.Ara`) | soğuk | 3 | 0,793 sn | ~11.800 | 0–1 |

`read` 1,087 sn ile `mmap`'in 0,433 sn'sinin yaklaşık 2,5 katı; iki yöntem de 2 sn'nin altında kaldı.

**Yorum.** Farkın tamamı kopyadan gelir. `read` her aramada 1,5 GB'ı çekirdekten kendi belleğine kopyalar ve bu kadar yeni bellek ayırır: 377.000 sayfa × 4 KB ≈ 1,5 GB, her yeni sayfa bir minor fault demektir. `mmap`'te bu kopya yoktur; sayfalar doğrudan sayfa önbelleğinden okunur. Açılışta `ilkEsleme` id'leri okurken sayfalar zaten eşlendiği için sıcak aramada fault neredeyse sıfırdır.

Soğuk deneme neden sıcak olandan yalnızca ~0,36 sn yavaş kaldı? İki neden sayılabilir: (1) fault sayısı 377.000 değil ~11.800'e indi, çünkü çekirdek tek fault'ta komşu sayfaları (fault-around) birden eşler; (2) major fault çıkmadı, çünkü bu sanal makinede dosya sayfaları host tarafından önbellekte tutuluyor. Gerçek bir fiziksel diske sahip Linux makinede tekrarlandığında major fault sayısının ve sürenin artması beklenir; bu, ölçümün sınırıdır.

- `read` her aramada 1,5 GB'ı çekirdekten kendi belleğine **kopyalar**; bu kadar yeni bellek ayırır ve her yeni sayfa bir minor fault'tur. Süreyi uzatan şey bu kopyadır.
- `mmap`'te kopya yoktur; sayfalar doğrudan sayfa önbelleğinden okunur. Açılışta id'ler okunurken sayfalar zaten eşlendiği için aramada fault neredeyse sıfırdır.
- Soğuk önbellek ölçümünde önce `madvise(MADV_DONTNEED)` ile sayfa tablosu girişleri, sonra `posix_fadvise(DONTNEED)` ile dosya sayfa önbellekten atılır. Eşlenmiş sayfalar yalnızca `posix_fadvise` ile atılamaz; bu yüzden `DiskDepo.OnbellektenAt()` yalnızca ölçüm için vardır.

## Savunmada sorulabilecekler

- **Major page fault'ta çekirdek ne yapar?** Sayfa bellekte yoktur: çekirdek diskten okuma (I/O) başlatır, sayfa gelince sayfa tablosunu günceller ve süreci kaldığı yerden devam ettirir. Minor fault'ta sayfa sayfa önbelleğindedir; yalnızca sayfa tablosu güncellenir.
- **Neden dosyadan büyük eşliyoruz?** Her kayıtta yeniden eşlememek için. Fazla kısım yalnızca sanal adres alanıdır, gerçek bellek harcamaz.
- **Dosya sonunun ötesini okursak?** SIGBUS. `adet` sayacı bunu engeller.
- **`Ara` sürerken eşleme büyütülürse?** Büyütme `eslemeMu.Lock` ister; süren bütün `Ara`'ların bitmesini bekler. Hiçbir `Ara` kaldırılmış bölgeyi okumaz.
- **Aynı id iki kez gelirse?** `Kaydet` idempotenttir: diske yazmaz, `nil` döner.
