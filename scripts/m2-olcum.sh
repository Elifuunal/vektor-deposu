#!/usr/bin/env bash
# M2: DiskDepo'da saniyedeki Kaydet sayısı, her kayıtta fsync ile ve fsync olmadan.
#
# Kullanım (repo klasöründe):   bash scripts/m2-olcum.sh          (her ölçümde 2000 kayıt)
#                               N=5000 bash scripts/m2-olcum.sh
#
# Makine bilgisini basar, ölçümü 3 kez tekrarlar ve ortalamayı hesaplar.
# Ölçüm repo içindeki veri/m2-olcum klasöründe (gerçek diskte) yapılır, sonra silinir.
set -euo pipefail
cd "$(dirname "$0")/.."

klasor=$PWD/veri/m2-olcum
mkdir -p "$klasor"
trap 'rm -rf "$klasor"' EXIT

echo "== Makine =="
echo "İşlemci:        $(lscpu | sed -n 's/^Model name: *//p' | head -1)"
echo "Bellek:         $(free -h | awk '/^Mem:/ {print $2}')"
echo "Dosya sistemi:  $(df -T "$klasor" | awk 'NR==2 {print $2 " (" $1 ")"}')"
echo "Disk:"
lsblk -d -o NAME,MODEL,ROTA,SIZE | grep -v '^loop' | sed 's/^/                /'
echo "İşletim sistemi: $(. /etc/os-release && echo "$PRETTY_NAME"), çekirdek $(uname -r)"
echo "Go:             $(go version)"
echo

echo "== Ölçüm: ${N:-2000} Kaydet × 3 tekrar =="
cikti=$(M2_KLASOR="$klasor" go test -run '^$' -bench '^BenchmarkKaydet$' \
    -benchtime "${N:-2000}x" -count 3 ./dugum/)
echo "$cikti" | grep -E '^Benchmark'
echo

echo "== Ortalama (3 tekrar) =="
echo "$cikti" | awk '
    /^BenchmarkKaydet\// {
        split($1, a, "/"); ad = a[2]; sub(/-[0-9]+$/, "", ad)
        for (i = 2; i < NF; i++) {
            if ($(i+1) == "ns/op")    { ns[ad] += $i }
            if ($(i+1) == "kayit/sn") { hiz[ad] += $i; n[ad]++ }
        }
    }
    END {
        for (ad in hiz)
            printf "%-9s %9.0f kayıt/sn   (bir Kaydet: %.3f ms)\n", ad, hiz[ad]/n[ad], ns[ad]/n[ad]/1e6
        if (("fsync" in hiz) && ("fsyncsiz" in hiz))
            printf "fsync, Kaydet hızını %.0f kat düşürüyor.\n", (hiz["fsyncsiz"]/n["fsyncsiz"]) / (hiz["fsync"]/n["fsync"])
    }'
