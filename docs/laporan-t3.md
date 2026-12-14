# Laporan T3: Konkurensi dan Integritas Data

Modul 6 (SiJadwal), Tim 6-A. Penanggung jawab: Backend 2.

## 1. Masalah

Koordinator bisa saja menjadwalkan, memindahkan, atau membatalkan sidang secara bersamaan (beberapa tab, beberapa koordinator, atau klik ganda). Tanpa perlindungan, dua permintaan yang datang hampir bersamaan dapat lolos pemeriksaan yang sama lalu sama-sama tersimpan, sehingga terjadi:

- **ruang ganda**: dua sidang di ruang yang sama pada waktu yang beririsan;
- **penguji ganda**: satu dosen menguji dua sidang yang beririsan;
- **kelompok ganda**: satu kelompok mendapat dua jadwal untuk jenis sidang yang sama.

Pola "cek dulu, lalu simpan" (*check-then-insert*) tidak cukup, karena di antara cek dan simpan ada celah waktu yang bisa dimasuki transaksi lain (lihat bagian 4).

## 2. Desain

### 2.1 Constraint basis data sebagai sumber kebenaran

Ketiga larangan di atas dijaga langsung oleh PostgreSQL (`db/migrations/002_constraint.sql`):

```sql
ALTER TABLE jadwal ADD CONSTRAINT jadwal_bentrok_ruang
  EXCLUDE USING gist (kode_ruang WITH =, rentang WITH &&) WHERE (status = 'terjadwal');
ALTER TABLE panel_jadwal ADD CONSTRAINT panel_bentrok_penguji
  EXCLUDE USING gist (kode_dosen WITH =, rentang WITH &&) WHERE (status = 'terjadwal');
CREATE UNIQUE INDEX jadwal_satu_per_jenis ON jadwal (kode_kelompok, jenis) WHERE status = 'terjadwal';
```

- `rentang` bertipe `tstzrange` setengah terbuka `[mulai, selesai)`, sehingga sidang yang bersebelahan (09:00–09:30 dan 09:30–10:00) tidak dianggap bentrok.
- Kondisi `WHERE status = 'terjadwal'` membuat jadwal yang dibatalkan langsung membebaskan ruang, penguji, dan kelompoknya.
- `panel_jadwal` menyalin `rentang` dan `status` dari `jadwal` melalui foreign key komposit `(jadwal_id, rentang, status)` dengan `ON UPDATE CASCADE`. Akibatnya, memindahkan atau membatalkan jadwal otomatis ikut memperbarui baris panel, dan constraint penguji tetap akurat.

Constraint diperiksa oleh basis data di dalam transaksi yang sama dengan `INSERT`/`UPDATE`. Ini tidak bisa diakali oleh urutan eksekusi aplikasi: dari dua transaksi yang berebut, yang kedua menunggu yang pertama selesai, lalu ditolak.

### 2.2 Satu transaksi per operasi

`Schedule`, `Move`, dan `Cancel` (`internal/penjadwalan/layanan.go`) masing-masing berjalan dalam satu transaksi (`store.InTx`). Bila ada langkah yang gagal, seluruh perubahan dibatalkan (*rollback*).

Urutan di dalam transaksi:

1. **Move/Cancel saja:** kunci baris jadwal dengan `SELECT … FOR UPDATE`. Jadwal yang sudah dibatalkan ditolak dengan `JADWAL_DIBATALKAN`.
2. Kunci baris ruang dengan `FOR NO KEY UPDATE`.
3. Kunci baris akun dosen dengan `FOR NO KEY UPDATE`, **diurutkan** menurut kode dosen. Pada `Move`, yang dikunci adalah gabungan panel lama dan panel baru (lihat bagian 5).
4. Periksa aturan (jendela tanggal, jam kerja, jumlah penguji, pembimbing wajib ikut, kapasitas ruang).
5. Periksa ketersediaan ruang, kelompok, dan setiap dosen dengan `range_agg(rentang) @> tstzrange(mulai, selesai)`, dengan blok ketersediaan dikunci `FOR SHARE` supaya tidak diubah di tengah transaksi.
6. Tulis: `INSERT`/`UPDATE jadwal`, lalu `INSERT panel_jadwal`. Pada tahap inilah constraint bekerja.

Penguncian ruang dan dosen dengan urutan yang tetap membuat permintaan yang berebut sumber daya yang sama mengantre secara teratur dan mencegah *deadlock*. Pemeriksaan pada langkah 4–5 menghasilkan pesan yang jelas, tetapi **bukan** penjaga terakhir: penjaga terakhirnya tetap constraint pada langkah 6.

### 2.3 Terjemahan galat

Pelanggaran constraint diterjemahkan berdasarkan nama constraint (`store.Constraint`) menjadi galat `409` sesuai Kamus Data Bersama:

| Constraint | SQLSTATE | Kode galat |
|---|---|---|
| `jadwal_bentrok_ruang` | 23P01 | `BENTROK_RUANG` |
| `panel_bentrok_penguji` | 23P01 | `BENTROK_PENGUJI` (dengan `detail.kode_dosen`) |
| `jadwal_satu_per_jenis` | 23505 | `KELOMPOK_SUDAH_TERJADWAL` |

## 3. Bukti

Semua uji ada di `internal/penjadwalan/konkurensi_test.go`, kecuali yang disebut lain. Uji memanggil `Layanan` sungguhan terhadap PostgreSQL 16 dengan kumpulan **20 koneksi** (`setupConcurrent`), jadi hingga 20 transaksi dimulai bersamaan sementara sisanya mengantre koneksi. Batas 20 (juga dipakai uji di `db/`) dipilih supaya seluruh paket uji yang berjalan paralel tetap di bawah `max_connections = 100` milik PostgreSQL.

Perlu dicatat: pada uji tingkat layanan ini, kunci baris ruang dan dosen (bagian 2.2) membuat bagian kritis berjalan **bergiliran**. Permintaan kedua menunggu kunci, lalu ditolak constraint karena jadwal pertama sudah di-*commit*. Uji ini membuktikan bahwa sistem utuh (kunci, pemeriksaan, constraint, terjemahan galat) menghasilkan tepat 1 keberhasilan di bawah beban paralel. Bukti bahwa constraint sendiri menahan *race* murni (tanpa kunci aplikasi) ada pada `TestConcurrentRoomClashInsert` di `db/` dan `TestNaiveVsConstraint` (bagian 4). Semua goroutine menunggu satu sinyal mulai yang sama (`race`). Setiap ronde diakhiri dengan menjalankan kueri deteksi irisan (`overlapQuery` di `konkurensi_test.go`, isinya sama dengan `docs/bukti-tanpa-irisan.sql`), yang wajib menghasilkan **0 baris**.

Hasil `go test -race -count=1` pada mesin pengembang (Go 1.27, PostgreSQL 16 di Docker):

| Persyaratan | Uji | Ronde | Hasil | Waktu |
|---|---|---|---|---|
| 50 permintaan, ruang dan waktu sama → 1 berhasil, 49 `BENTROK_RUANG` | `TestConcurrentRoomClash` | 20 | lulus, 0 irisan tiap ronde | 2,83 s |
| 50 ruang berbeda, dosen sama → 1 berhasil, 49 `BENTROK_PENGUJI` | `TestConcurrentExaminerClash` | 20 | lulus, 0 irisan tiap ronde | 4,06 s |
| 20 permintaan, kelompok dan jenis sama → 1 berhasil, 19 `KELOMPOK_SUDAH_TERJADWAL` | `TestConcurrentGroupAlreadyScheduled` | 20 | lulus, 0 irisan tiap ronde | 2,46 s |
| Dua pemindahan ke slot yang sama → tepat 1 berhasil | `TestConcurrentMove` | 20 | lulus | 0,73 s |
| Dua pemindahan yang saling bertukar penguji → tidak ada *deadlock* | `TestConcurrentMoveSwap` | 20 | lulus | 0,83 s |
| Kueri deteksi irisan menghasilkan 0 baris | `expectNoOverlap`, dipanggil di setiap ronde semua uji di atas | – | lulus | – |
| Pemindahan yang gagal tidak mengubah data sedikit pun | `TestFailedMoveLeavesDataUnchanged` (`layanan_test.go`) | – | lulus | 0,10 s |
| Kegagalan yang disuntikkan setelah panel lama dihapus tidak mengubah data | `TestInjectedFailureAfterPanelDelete` (`layanan_test.go`) | – | lulus | 0,12 s |
| Versi naif lolos lebih dari 1; dengan constraint hanya 1 | `TestNaiveVsConstraint` | – | lulus (bagian 4) | 0,51 s |
| Prototipe minggu 1: 50 `INSERT` langsung ke tabel | `TestConcurrentRoomClashInsert` (`db/constraint_test.go`) | 20 | lulus | 1,56 s |

Catatan per uji:

- **Kelompok ganda.** Ke-20 permintaan memakai jam mulai berbeda (07:00 sampai 16:30) di ruang yang sama, sehingga tidak ada bentrok ruang maupun penguji. Satu-satunya yang bisa menolak adalah `jadwal_satu_per_jenis`.
- **Pemindahan gagal.** Uji ini memotret isi tabel `jadwal` dan `panel_jadwal` (sebagai JSON) sebelum dan sesudah pemindahan yang gagal. Kegagalan sengaja terjadi **setelah** panel lama dihapus dan baris jadwal diperbarui, yaitu saat penguji dimasukkan kembali dan bentrok dengan jadwal lain. Kedua potret identik byte per byte karena seluruh transaksi di-*rollback*. `TestInjectedFailureAfterPanelDelete` menyuntikkan kegagalan dengan *trigger* yang hanya ada di skema uji, pada penguji baru **kedua**, yaitu setelah panel lama dihapus, baris jadwal diperbarui, dan satu penguji baru berhasil disisipkan. Potretnya juga identik, dan uji ini langsung gagal bila `Move` di-*commit* sebelum panel disisipkan.
- **Pengujian mutasi.** Untuk memastikan uji tidak lulus secara kebetulan:
  - nama constraint pada pemetaan galat sengaja diganti, dan `TestConcurrentExaminerClash` serta `TestConcurrentGroupAlreadyScheduled` langsung gagal dengan galat mentah `23P01`/`23505`;
  - `jadwal_bentrok_ruang` sengaja dihapus lalu dua jadwal beririsan disisipkan, dan `expectNoOverlap` langsung gagal dengan menunjuk pasangan yang beririsan.

## 4. Naif vs constraint

`TestNaiveVsConstraint` menjalankan 50 transaksi (20 koneksi paralel) dengan pola naif: hitung jadwal yang beririsan di `IF-101` pukul 09:00, tunggu 50 ms (memperlebar celah yang di sistem nyata juga ada), lalu `INSERT` bila hitungannya 0.

| Kondisi | Berhasil | Pasangan beririsan (kueri bukti) |
|---|---|---|
| Dengan `jadwal_bentrok_ruang` | **1/50** | 0 |
| Tanpa `jadwal_bentrok_ruang` | **20/50** | **190** (semua pasangan dari 20 jadwal) |

Tanpa constraint, ke-20 transaksi gelombang pertama sama-sama melihat "0 jadwal" saat mengecek, sehingga semuanya menyimpan. Transaksi berikutnya baru mendapat koneksi setelah gelombang pertama selesai, sehingga melihat jadwal yang sudah ada dan mundur. Dengan constraint, pola aplikasi yang sama tetap aman: transaksi gelombang pertama yang lolos pengecekan bersamaan ditolak oleh constraint saat `INSERT`, dan transaksi berikutnya sudah melihat jadwal yang tersimpan lalu mundur. Hasilnya tetap tepat 1 jadwal dan 0 irisan. Hasil ini stabil pada 10 dari 10 percobaan.

## 5. Temuan dan perbaikan

Tinjauan kode menemukan *deadlock* pada `Move`. Mula-mula hanya dosen di **panel baru** yang dikunci. Bila dua pemindahan berjalan bersamaan dan masing-masing memindahkan jadwalnya ke waktu jadwal lain dengan memakai penguji dari panel lama jadwal lain itu, terjadi saling tunggu:

- P1 memindahkan J1 (09:00, D01 dan D02) ke 10:00 dengan D01 dan D05.
- P2 memindahkan J2 (10:00, D04 dan D05) ke 09:00 dengan D04 dan D02.
- Kunci dosen keduanya tidak beririsan ({D01, D05} dan {D02, D04}), jadi keduanya berjalan.
- Masing-masing menghapus panel lamanya, lalu saat memasukkan panel baru menunggu baris panel lama milik yang lain (yang belum di-*commit*).
- PostgreSQL mendeteksi siklus dan menggagalkan salah satunya dengan `40P01 deadlock detected`. Pengguna menerima `500`.

**Perbaikan:** `Move` mengunci gabungan dosen panel lama dan panel baru dalam satu kueri `FOR NO KEY UPDATE` yang terurut. Kedua pemindahan pada skenario di atas kini mengantre pada kunci yang sama, dan yang kedua mendapat `409 BENTROK_PENGUJI` yang benar.

`TestConcurrentMoveSwap` mereproduksi `40P01` pada kode lama dan lulus 20 dari 20 ronde setelah perbaikan.

## 6. Cara menjalankan

```bash
docker compose up -d db
export $(grep -E '^TEST_DATABASE_URL=' .env | xargs)
go test -race -count=1 -v -run 'Concurrent|Naive|FailedMove|Injected' ./internal/penjadwalan/ ./db/
```

Kueri bukti dapat dijalankan langsung terhadap basis data aplikasi:

```bash
docker compose exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < docs/bukti-tanpa-irisan.sql
```

Hasil yang benar: `(0 rows)`.
