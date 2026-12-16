#!/usr/bin/env bash
set -euo pipefail

proje="${1:?Kullanım: bash scripts/cokme-testi.sh <test-compose-projesi>}"
kayit_sayisi=10000

gecici_dizin="$(mktemp -d)"
trap 'rm -rf -- "$gecici_dizin"' EXIT
kayitlar="$gecici_dizin/kayitlar.tsv"
yanitlar="$gecici_dizin/add-yanitlari.txt"

# Aynı ID ve metin çiftlerini GET kontrolünde de kullanacağız.
awk -v n="$kayit_sayisi" 'BEGIN {
    for (i = 1; i <= n; i++)
        printf "%d\tT2 deneme kaydı %05d\n", 1000000 + i, i
}' > "$kayitlar"

if ! {
    awk -F '\t' '{ printf "ADD %s %s\n", $1, $2 }' "$kayitlar"
    printf 'QUIT\n'
} | docker compose -p "$proje" exec -T koordinator \
    nc -N 127.0.0.1 7000 > "$yanitlar"; then
    printf 'T2: KALDI (koordinatör bağlantısı başarısız)\n' >&2
    exit 1
fi

if ! awk -v n="$kayit_sayisi" '
    $0 == "OK" { ok++; next }
    $0 == "BYE" { next }
    { hata++; if (hata == 1) ilk_hata = $0 }
    END {
        printf "T2 yükleme: %d/%d ADD onaylandı.\n", ok, n
        if (hata) printf "İlk beklenmeyen yanıt: %s\n", ilk_hata
        exit (ok != n || hata > 0)
    }
' "$yanitlar"; then
    printf 'T2: KALDI (yükleme tamamlanamadı)\n' >&2
    exit 1
fi

komut_gonder() {
    docker compose -p "$proje" exec -T koordinator nc -N 127.0.0.1 7000
}

canli_dugum_sayisi() {
    printf 'STATS\nQUIT\n' |
        komut_gonder |
        awk '$1 == "DUGUM" && $4 == "CANLI" { n++ } END { print n+0 }'
}

ask_sonuclari() {
    {
        awk 'BEGIN {
            for (i = 1; i <= 20; i++)
                printf "ASK 10 T2 deneme kaydı %05d\n", i * 500
        }'
        printf 'QUIT\n'
    } | komut_gonder | awk '
        /^RESULTS / {
            if ($2 != 10 || kalan != 0) hatali = 1
            sorgu++
            kalan = 10
            print $1, $2
            next
        }
        /^BYE$/ { next }
        /^[0-9]+ / && kalan > 0 { print; kalan--; next }
        { hatali = 1 }
        END { exit (hatali || sorgu != 20 || kalan != 0) }
    '
}

t2_dogrula() {
    local once canli konteynerler

    once="$(canli_dugum_sayisi)" || return 1
    if (( once < 3 )); then
        printf 'T2 için en az 3 canlı düğüm gerekli.\n' >&2
        return 1
    fi

    ask_sonuclari > "$gecici_dizin/ask-once.txt" || return 1
    konteynerler="$(docker compose -p "$proje" ps -q --status running dugum)" || return 1
    if ! IFS= read -r dugum <<< "$konteynerler" || [[ -z "$dugum" ]]; then
        printf 'Durdurulacak düğüm bulunamadı.\n' >&2
        return 1
    fi

    # Betik kapanınca seçilen test düğümünü yeniden başlat.
    trap 'docker start "$dugum" >/dev/null || true; rm -rf -- "$gecici_dizin"' EXIT
    docker kill -s KILL "$dugum" >/dev/null || return 1

    canli="$once"
    for (( deneme = 0; deneme < 30; deneme++ )); do
        canli="$(canli_dugum_sayisi)" || return 1
        if (( canli == once - 1 )); then
            break
        fi
        sleep 1
    done
    if (( canli != once - 1 )); then
        printf 'Koordinatör bir düğümün kaybını doğrulayamadı.\n' >&2
        return 1
    fi

    awk -F '\t' '{ print "TEXT " $2 }' "$kayitlar" \
        > "$gecici_dizin/get-beklenen.txt" || return 1

    {
        awk -F '\t' '{ print "GET " $1 }' "$kayitlar"
        printf 'QUIT\n'
    } | komut_gonder | sed '/^BYE$/d' \
        > "$gecici_dizin/get-gercek.txt" || return 1

    cmp -s "$gecici_dizin/get-beklenen.txt" "$gecici_dizin/get-gercek.txt" ||
        { printf 'GET yanıtları beklenen metinlerle eşleşmedi.\n' >&2; return 1; }

    ask_sonuclari > "$gecici_dizin/ask-sonra.txt" || return 1
    cmp -s "$gecici_dizin/ask-once.txt" "$gecici_dizin/ask-sonra.txt" ||
        { printf 'ASK sonuçları çökmeden sonra değişti.\n' >&2; return 1; }
}

if t2_dogrula; then
    printf 'T2: GECTI (10.000 GET ve 20 ASK)\n'
else
    printf 'T2: KALDI\n' >&2
    exit 1
fi

t3_dogrula() {
    local konteynerler canli yuk_pid deneme i
    local -a dugumler
    local girdi="$gecici_dizin/t3-kayitlar.tsv"
    local yanit="$gecici_dizin/t3-add-yanitlari.txt"
    local onaylar="$gecici_dizin/t3-onaylar.tsv"

    # T2'de durdurulan düğümü geri getir ve üyeliğin düzelmesini bekle.
    docker start "$dugum" >/dev/null || return 1
    konteynerler="$(docker compose -p "$proje" ps -q --status running dugum)" || return 1
    [[ -n "$konteynerler" ]] || return 1
    mapfile -t dugumler <<< "$konteynerler"
    (( ${#dugumler[@]} >= 3 )) || return 1

    for (( deneme = 0; deneme < 30; deneme++ )); do
        canli="$(canli_dugum_sayisi)" || return 1
        (( canli == ${#dugumler[@]} )) && break
        sleep 1
    done
    (( canli == ${#dugumler[@]} )) || return 1

    # EXIT tuzağı gerektiğinde bu yeni hedefi yeniden başlatır.
    dugum="${dugumler[RANDOM % ${#dugumler[@]}]}"
    awk 'BEGIN {
        for (i = 1; i <= 1000; i++)
            printf "%d\tT3 deneme kaydı %05d\n", 2000000 + i, i
    }' > "$girdi" || return 1

    (
        i=0
        while IFS=$'\t' read -r id metin; do
            printf 'ADD %s %s\n' "$id" "$metin"
            i=$((i + 1))
            if (( i % 10 == 0 )); then
                sleep 0.1
            fi
        done < "$girdi"
        printf 'QUIT\n'
    ) | komut_gonder > "$yanit" &
    yuk_pid=$!

    # İlk ADD onayını gör ve yük tamamlanmadan düğümü durdur.
    for (( deneme = 0; deneme < 50; deneme++ )); do
        grep -qx 'OK' "$yanit" 2>/dev/null && break
        sleep 0.1
    done
    if ! grep -qx 'OK' "$yanit" || ! kill -0 "$yuk_pid" 2>/dev/null; then
        wait "$yuk_pid" || true
        printf 'T3: çökme öncesi etkin ADD yükü doğrulanamadı.\n' >&2
        return 1
    fi

    docker kill -s KILL "$dugum" >/dev/null || return 1
    for (( deneme = 0; deneme < 30; deneme++ )); do
        canli="$(canli_dugum_sayisi)" || return 1
        (( canli == ${#dugumler[@]} - 1 )) && break
        sleep 1
    done
    (( canli == ${#dugumler[@]} - 1 )) || return 1
    docker start "$dugum" >/dev/null || return 1
    wait "$yuk_pid" || return 1

    for (( deneme = 0; deneme < 30; deneme++ )); do
        canli="$(canli_dugum_sayisi)" || return 1
        (( canli == ${#dugumler[@]} )) && break
        sleep 1
    done
    (( canli == ${#dugumler[@]} )) || return 1

    # Tek bağlantıda ADD yanıtları istek sırasındadır.
    awk '
        FNR == NR { kayit[++girdi] = $0; next }
        $0 == "BYE" { next }
        { yanit++ }
        $0 == "OK" { print kayit[yanit]; onay++; next }
        $0 == "ERROR YETERSIZ_KOPYA" { next }
        { hata = 1 }
        END { exit (hata || yanit != girdi || onay == 0) }
    ' "$girdi" "$yanit" > "$onaylar" || return 1

    awk -F '\t' '{ print "TEXT " $2 }' "$onaylar" \
        > "$gecici_dizin/t3-get-beklenen.txt" || return 1
    {
        awk -F '\t' '{ print "GET " $1 }' "$onaylar"
        printf 'QUIT\n'
    } | komut_gonder | sed '/^BYE$/d' \
        > "$gecici_dizin/t3-get-gercek.txt" || return 1
    cmp -s "$gecici_dizin/t3-get-beklenen.txt" \
        "$gecici_dizin/t3-get-gercek.txt" || return 1

    printf 'T3: GECTI (%s onaylı kayıt yeniden okundu)\n' "$(wc -l < "$onaylar")"
}

if ! t3_dogrula; then
    printf 'T3: KALDI\n' >&2
    exit 1
fi
