#!/usr/bin/env bash
# T5: 1.000.000 kayıtlı tek düğümde ASK 10 süresi (Docker'sız, sahte-embedder).
# Önce: go run ./cmd/milyon yukle -klasor ~/t5 -n 1000000
# Kayıtlar düğüme doğrudan yazıldığı için katalog.log da burada üretilir.
set -euo pipefail
cd "$(dirname "$0")/.."
kat=~/t5-koordinator
mkdir -p "$kat" ~/t5-bin
go build -o ~/t5-bin/ ./cmd/...
export PATH=~/t5-bin:$PATH
seq 1 1000000 | awk '{printf "{\"id\":%d,\"shard\":%d,\"dugumler\":[1]}\n",$1,$1%256}' > "$kat/katalog.log"
trap 'kill $(jobs -p) 2>/dev/null || true' EXIT
VERI=$kat KOPYA=1 YERLESIM=shard EMBEDDER=sahte-embedder \
    koordinator -istemci 127.0.0.1:17000 -kume 127.0.0.1:17001 > "$kat.txt" 2>&1 &
sleep 5
dugum -ad dugum-1 -koordinator 127.0.0.1:17001 -dinle 127.0.0.1:17101 -veri ~/t5 -depo disk > ~/t5-dugum.txt 2>&1 &
stats() { printf 'STATS\nQUIT\n' | nc -N 127.0.0.1 17000; }
until stats | grep 'CANLI 100' > /dev/null; do sleep 2; done
stats
for i in 1 2 3; do yuk -adres 127.0.0.1:17000 sor -n 50 -k 10; done
echo "== yazma sürerken arama =="
yuk -adres 127.0.0.1:17000 ekle -n 2000 -es 8 -ilk 2000001 &
yukPid=$!
yuk -adres 127.0.0.1:17000 sor -n 30 -k 10
wait "$yukPid"
stats
