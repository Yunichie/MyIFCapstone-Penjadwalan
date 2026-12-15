#!/usr/bin/env bash
# Fills a local backend with fictional data through the API.
# Usage: KOOR_PASS='...' AWAL_PASS='<KATA_SANDI_AWAL>' [RESET=1] [BASE=http://localhost:8111] bash scripts/seed-local.sh
set -euo pipefail

BASE=${BASE:-http://localhost:8111}
API=$BASE/api/v1
KOOR_ID=${KOOR_ID:-KOOR1}
: "${KOOR_PASS:?set KOOR_PASS}"
: "${AWAL_PASS:?set AWAL_PASS to the backend KATA_SANDI_AWAL}"
DOSEN_PASS=dosen-lokal-123
DOSEN=(D01 D02 D03 D04 D05 D06 D07 D08)
PEMBIMBING=(D01 D02 D04 D05 D06 D07 D08) # D03 never supervises
ROOMS=(R-101 R-102 R-103)

login() {
  curl -s -X POST "$API/auth/masuk" -H 'Content-Type: application/json' \
    -d "$(jq -n --arg i "$1" --arg p "$2" '{identitas:$i,kata_sandi:$p}')" | jq -r '.token // empty'
}

req() { # method path [body] [content-type]
  local out
  LAST="$1 $2"
  out=$(curl -s -w '\n%{http_code}' -X "$1" "$API$2" -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: ${4:-application/json}" ${3:+--data-binary "$3"})
  STATUS=${out##*$'\n'}
  BODY=${out%$'\n'*}
}

ok() { [[ $STATUS == 2* ]] || { echo "$LAST → $STATUS $BODY" >&2; exit 1; }; }

report() { jq -r '"  diproses \(.diproses), berhasil \(.berhasil)" + (if (.gagal|length) > 0 then "\n  gagal: \(.gagal)" else "" end)' <<<"$BODY"; }

nrp() { printf '50252610%02d' "$1"; }

blocks() { # jenis end-hour -> {"blok":[...]} for every Mon–Fri in the window
  local start end d out=()
  start=$(jq -r --arg j "$1" '.data[] | select(.kode == $j) | .jendela_mulai' <<<"$WINDOWS")
  end=$(jq -r --arg j "$1" '.data[] | select(.kode == $j) | .jendela_selesai' <<<"$WINDOWS")
  d=$start
  while [[ ! $d > $end ]]; do
    if (( $(date -d "$d" +%u) <= 5 )); then
      out+=("{\"mulai\":\"${d}T07:00:00+07:00\",\"selesai\":\"${d}T$2:00:00+07:00\"}")
    fi
    d=$(date -d "$d +1 day" +%F)
  done
  local IFS=,
  echo "{\"blok\":[${out[*]}]}"
}

echo "Login $KOOR_ID"
TOKEN=$(login "$KOOR_ID" "$KOOR_PASS")
[[ -n $TOKEN ]] || { echo "login $KOOR_ID failed" >&2; exit 1; }

if [[ ${RESET:-0} == 1 ]]; then
  echo "Cancelling scheduled defenses"
  while :; do
    req GET "/jadwal?status=terjadwal&per_halaman=100"; ok
    ids=$(jq -r '.data[].id' <<<"$BODY")
    [[ -z $ids ]] && break
    for id in $ids; do req POST "/jadwal/$id/batal"; ok; done
  done
fi

echo "Importing accounts"
csv="identitas,nama,email,peran"
for d in "${DOSEN[@]}"; do csv+=$'\n'"$d,Dosen $d,${d,,}@contoh.test,dosen"; done
for i in $(seq 1 32); do csv+=$'\n'"$(nrp "$i"),Mahasiswa $i,$(nrp "$i")@contoh.test,mahasiswa"; done
req POST /impor/akun "$csv" text/csv; ok; report

echo "Importing groups"
csv="kode_kelompok,nama,pembimbing,anggota"
for i in $(seq 1 16); do
  p=${PEMBIMBING[$(( (i - 1) % ${#PEMBIMBING[@]} ))]}
  csv+=$'\n'"$(printf 'CP-2026-1-%02d' "$i"),Kelompok $i,$p,$(nrp $((2 * i - 1)));$(nrp $((2 * i)))"
done
req POST /impor/kelompok "$csv" text/csv; ok; report

echo "Adding rooms"
for r in "${ROOMS[@]}"; do
  req POST /ruang "$(jq -n --arg k "$r" '{kode:$k,nama:("Ruang " + $k),kapasitas:10,aktif:true}')"
  [[ $STATUS == 201 || $STATUS == 409 ]] || { echo "$LAST → $STATUS $BODY" >&2; exit 1; }
done

req GET /jenis-sidang; ok
WINDOWS=$BODY

echo "Filling lecturer availability"
for d in "${DOSEN[@]}"; do
  TOKEN=$(login "$d" "$DOSEN_PASS")
  if [[ -z $TOKEN ]]; then
    TOKEN=$(login "$d" "$AWAL_PASS")
    [[ -n $TOKEN ]] || { echo "login $d failed (check AWAL_PASS)" >&2; exit 1; }
    req POST /auth/ganti-sandi "$(jq -n --arg o "$AWAL_PASS" --arg n "$DOSEN_PASS" '{kata_sandi_lama:$o,kata_sandi_baru:$n}')"; ok
    TOKEN=$(login "$d" "$DOSEN_PASS")
  fi
  end=20
  [[ $d == D03 ]] && end=12
  for j in proposal akhir; do req PUT "/ketersediaan/saya/$j" "$(blocks "$j" "$end")"; ok; done
  echo "  $d"
done

echo "Done. Lecturer password: $DOSEN_PASS"