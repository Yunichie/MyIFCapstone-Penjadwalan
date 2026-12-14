# AI-LOG

Catat setiap penggunaan AI yang menghasilkan kode. Jika tidak memakai AI sama sekali, tulis satu baris: **tidak memakai AI**.

Log yang jujur tidak mengurangi nilai, sebanyak apa pun AI dipakai. Yang mengurangi nilai adalah log yang tidak sesuai dengan kode, atau isi log yang tidak bisa dijelaskan.

Bagian di bawah ini mencatat pekerjaan Backend 1 (Azmii). Asisten AI yang dipakai: Claude Code. Setiap commit diuji sendiri dengan `go vet ./...` dan `go test ./...`, dengan dan tanpa database.

## Format error aplikasi (internal/apperr/apperr.go)
- Prompt: "tipe error dengan format {error:{kode,pesan,detail}} sesuai kamus data, dengan konstruktor per status HTTP"
- Dipakai: Error, New, BadRequest, Unauthorized, Forbidden, PasswordChangeRequired, NotFound, Conflict, Validation, TooManyRequests, With, As di apperr.go
- Diubah: -

## Konfigurasi dan jam kerja (internal/config/config.go, internal/clock/clock.go)
- Prompt: "baca konfigurasi dari .env.example dan aturan jam kerja Senin–Jumat dengan kelipatan 30 menit"
- Dipakai: Load di config.go; ParseWorkHours, parseHHMM, AlignedTo30, Covers di clock.go
- Diubah: -

## Kerangka server, helper tes DB, dan healthz (internal/http, internal/store/store.go, internal/testdb, cmd/server/main.go)
- Prompt: "kerangka net/http dengan helper JSON, middleware log/recover/CORS, registry rute, /healthz, helper transaksi, skema tes per paket, dan main dengan migrasi, graceful shutdown, serta flag -healthcheck"
- Dipakai: decodeJSON, writeJSON, writeError di response.go; logRequests, recoverPanic, cors di middleware.go; New, Handler, Routes, handle, health di server.go; InTx, IsUniqueViolation di store.go; Open di testdb.go; run, checkHealth di main.go
- Diubah: -

## Autentikasi (internal/auth, internal/http/auth.go, internal/store/akun.go)
- Prompt: "hash kata sandi dan aturan sandi baru, token HS256, pembatas gagal login per identitas dan IP, login, ganti sandi, akun koordinator dibuat saat server start, middleware auth per peran"
- Dipakai: HashPassword, CheckPassword, ValidateNewPassword di password.go; Issue, Verify di token.go; NewLimiter, Check, Fail, Reset di limiter.go; Login, ChangePassword, EnsureCoordinator di service.go; login, changePassword, requireAuth, requireAuthForPasswordChange, authenticate di http/auth.go; GetAccount, SetPassword, CreateAccountIfMissing di store/akun.go
- Diubah: nama fungsi store kemudian diganti ke bahasa Inggris oleh tim (commit f9a6c75)

## Impor CSV akun (internal/csvimport/akun.go, internal/http/impor.go)
- Prompt: "impor CSV akun dengan validasi per baris dan laporan baris gagal, upsert yang tidak menimpa sandi dan peran"
- Dipakai: ParseAccounts, accountFromRecord, checkIdentity di csvimport/akun.go; NewReport, readRecords di csvimport/csv.go; UpsertAccount di store/akun.go; importAccounts, csvError di http/impor.go
- Diubah: penanganan header dan record dipisah ke csv.go agar dipakai bersama parser kelompok (commit 32cf12b)

## Impor CSV kelompok dan daftar kelompok (internal/csvimport/kelompok.go, internal/store/kelompok.go, internal/http/kelompok.go)
- Prompt: "impor CSV kelompok dengan kolom anggota opsional, satu transaksi per baris, dan GET /api/v1/kelompok dengan paging"
- Dipakai: ParseGroups, groupFromRecord di csvimport/kelompok.go; SaveGroup, ListGroups di store/kelompok.go; importGroups, writeReport di http/impor.go; readPage, intParam di page.go; listGroups di http/kelompok.go
- Diubah: -

## Ruang (internal/store/ruang.go, internal/http/ruang.go)
- Prompt: "rute koordinator untuk daftar, tambah, dan ubah sebagian ruang, dengan validasi nama dan kapasitas"
- Dipakai: ListRooms, GetRoom, CreateRoom, UpdateRoom di store/ruang.go; listRooms, createRoom, patchRoom, checkRoomName, checkCapacity di http/ruang.go; tipe field opsional (UnmarshalJSON) di response.go
- Diubah: -

## Jenis sidang (internal/store/jenis.go, internal/http/jenis.go)
- Prompt: "GET dan PUT jenis sidang, kunci baris saat update, tolak perubahan jika masih ada jadwal aktif"
- Dipakai: ListJenisSidang, LockJenisSidang, HasActiveSchedules, UpdateJenisSidang di store/jenis.go; listJenisSidang, putJenisSidang, validate di http/jenis.go
- Diubah: -

## Ketersediaan dosen (internal/availability/blok.go, internal/store/ketersediaan.go, internal/http/ketersediaan.go)
- Prompt: "validasi blok ketersediaan (menit :00/:30, jam kerja, jendela tanggal jenis sidang), urutkan dan gabungkan blok, ganti ketersediaan dosen secara atomik, tolak 409 jika ada jadwal terjadwal yang tidak lagi tercakup"
- Dipakai: Normalize, MarshalJSON di blok.go; GetLecturerAvailability, ReplaceLecturerAvailability di store/ketersediaan.go; getMyAvailability, putMyAvailability, getLecturerAvailability, writeLecturerAvailability, isJenisSidang di http/ketersediaan.go
- Diubah: semua komentar di kode dihapus atas permintaan saya

## Ketersediaan ruang (internal/store/ketersediaan.go, internal/http/ketersediaan.go, openapi.yaml)
- Prompt: "GET dan PUT ketersediaan ruang untuk koordinator dengan aturan yang sama seperti dosen, tanpa jendela tanggal, dan dokumentasikan di openapi"
- Dipakai: GetRoomAvailability, ReplaceRoomAvailability, queryBlocks, firstID di store/ketersediaan.go; getRoomAvailability, putRoomAvailability, roomNotFound di http/ketersediaan.go; path /api/v1/ruang/{kode}/ketersediaan dan skema KetersediaanRuang di openapi.yaml
- Diubah: -

## Ekspor jadwal CSV (internal/store/jadwal_baca.go, internal/csvexport/jadwal.go, internal/http/ekspor.go)
- Prompt: "GET /api/v1/jadwal/ekspor per jenis sebagai CSV, waktu dalam WIB, dan cegah formula injection di spreadsheet"
- Dipakai: ExportSchedules di jadwal_baca.go; WriteSchedules, SafeCell di csvexport/jadwal.go; exportSchedules di http/ekspor.go
- Diubah: -

## Docker dan deploy (Dockerfile, .dockerignore, docker-compose.yml, .env.example, README.md)
- Prompt: "Dockerfile multi-stage dengan image distroless nonroot, service app di compose dengan healthcheck, pakai config deploy dari zip kelompok"
- Dipakai: Dockerfile, .dockerignore, service db dan app di docker-compose.yml, .env.example, bagian "Menjalankan dengan Docker" di README.md
- Diubah: nama variabel compose diganti ke DB_USER/DB_PASSWORD/DB_NAME agar sama dengan env server; nilai rahasia di .env.example dikosongkan; panduan deploy ke server dihapus dari README karena repo publik

## Continuous deployment (.github/workflows/ci.yml, ~/deploy.sh di server)
- Prompt: "bisa dipasangin cd ga di servernya?" lalu memilih opsi GitHub Actions yang SSH ke server
- Dipakai: job deploy di ci.yml yang jalan setelah job test lulus di main; script deploy.sh di server (git fetch, merge --ff-only, docker compose up --build --wait); key SSH khusus deploy yang di server dibatasi hanya bisa menjalankan deploy.sh
- Diubah: -

## Verifikasi
- Setiap commit diuji sendiri dengan `go vet ./...` dan `go test ./...`, dengan database tes PostgreSQL dan tanpa database. CI GitHub menjalankan gofmt, go vet, dan `go test -race`.
- Docker lokal: image 13,6 MB berjalan sebagai nonroot, app dan db healthy, /healthz membalas `{"status":"ok","db":"ok"}`, rute tanpa token membalas 401.
- Server: /healthz publik membalas 200, rute tanpa token membalas 401, preflight CORS dari origin frontend membalas 204, port database hanya terbuka di 127.0.0.1. Key deploy diuji: perintah lain yang diminta diabaikan dan hanya deploy.sh yang jalan.

---

Bagian di bawah ini mencatat pekerjaan Backend 2 (Alfarel). Asisten AI yang dipakai: Claude Code. Setiap rencana ditinjau dulu sebelum ditulis, dan setiap commit diuji dengan `go test ./...` terhadap PostgreSQL tes.

## Pembagian tugas (docs/task-breakdown.md)
- Prompt: "write a detailed breakdown of the tasks assigned to each member"
- Dipakai: docs/task-breakdown.md sebagai daftar tugas per anggota
- Diubah: -

## Kerangka proyek (go.mod, docker-compose.yml, cmd/server)
- Prompt: "set up the project and the environment" (memakai net/http, bukan gin)
- Dipakai: modul Go, compose PostgreSQL, server /healthz awal
- Diubah: semua komentar dihapus atas permintaan saya

## Skema, constraint, dan seed (db/migrations, db/migrate.go, db/constraint_test.go)
- Prompt: "plan the implementation for BASE-04", lalu langkah berikutnya untuk exclusion constraint
- Dipakai: 001_schema, 002_constraint (jadwal_bentrok_ruang, panel_bentrok_penguji, jadwal_satu_per_jenis), 003_seed; Migrate di migrate.go; tes constraint dan prototipe 50 INSERT serentak
- Diubah: -

## CI dan hook git (.github/workflows/ci.yml, .githooks)
- Prompt: "we should have a ci pipeline to prevent other members to merge broken code, as well as pre-commit hooks"
- Dipakai: job test di ci.yml (go mod tidy, gofmt, go vet, go test -race dengan PostgreSQL 16); pre-commit (gofmt, go vet) dan commit-msg (Conventional Commits)
- Diubah: job kedua yang diusulkan dihapus; CI dijalankan di semua branch karena tim push langsung ke main

## Menjadwalkan kelompok (internal/penjadwalan/layanan.go, internal/store/jadwal.go, internal/http/jadwal.go)
- Prompt: "go ahead with your recommendation" (POST /api/v1/jadwal dalam satu transaksi)
- Dipakai: Schedule, check, checkRules, savePanel, mapConflict di layanan.go; DefenseTypeByCode, GroupByCode, LockRoom, LockLecturers, LecturerAvailable, RoomAvailable, GroupAvailable, InsertSchedule, InsertPanel di store/jadwal.go; createSchedule di http/jadwal.go; kode RUANG_TIDAK_TERSEDIA dan KELOMPOK_TIDAK_TERSEDIA di openapi.yaml
- Diubah: -

## Pindah, batal, dan slot kosong (internal/penjadwalan, internal/http/jadwal.go)
- Prompt: "plan the implementation of the next suggested iteration", lalu "do plan 1 and plan 2 first"
- Dipakai: Move, Cancel, lockSchedule di layanan.go; FreeSlots, isFree di slot.go; LockSchedule, CancelSchedule, DeletePanel, UpdateSchedule, IsScheduled, HasClash di store/jadwal.go; moveSchedule, cancelSchedule, freeSlots di http/jadwal.go
- Diubah: Move diperbaiki agar mengunci penguji lama dan baru sekaligus setelah tinjauan menemukan deadlock (commit 196a4d0)

## Tes konkurensi T3 (internal/penjadwalan/konkurensi_test.go, docs/laporan-t3.md)
- Prompt: "plan for the implementation of my T3"
- Dipakai: TestConcurrentRoomClash, TestConcurrentExaminerClash, TestConcurrentGroupAlreadyScheduled, TestConcurrentMove, TestConcurrentMoveSwap, TestNaiveVsConstraint, overlapQuery; TestInjectedFailureAfterPanelDelete di layanan_test.go; draf laporan-t3.md
- Diubah: kumpulan koneksi tes dibatasi 20 agar tidak melewati max_connections PostgreSQL

## Nama fungsi ke bahasa Inggris (seluruh internal/)
- Prompt: "use english for the function names", lalu "also translate azmi and azka's code"
- Dipakai: penggantian nama fungsi di semua paket (commit f9a6c75)
- Diubah: -

## Ketersediaan kelompok (internal/store/ketersediaan.go, internal/http/ketersediaan.go, openapi.yaml)
- Prompt: "Plan the implementation for M6-13. Do not over engineer."
- Dipakai: GetGroupAvailability, ReplaceGroupAvailability di store/ketersediaan.go; myGroup, getMyGroupAvailability, putMyGroupAvailability, getGroupAvailability, writeGroupAvailability di http/ketersediaan.go; path kelompok/saya/ketersediaan dan kelompok/{kode}/ketersediaan di openapi.yaml
- Diubah: baris kelompok dikunci saat penjadwalan agar waktu hadir tidak berubah di tengah pengecekan (commit 826231c)

## Uji dengan data dosen (data/, openapi.yaml)
- Prompt: "tests the existing backend using these data at @data/", lalu "check if @openapi.yaml needs updating"
- Dipakai: respons 422 untuk filter aktif yang tidak valid di GET /ruang dicatat di openapi.yaml
- Diubah: -

## Verifikasi
- `go test -race -count=1 ./...` lulus di semua paket pada 14 Des 2026. TestNaiveVsConstraint mencatat 1/50 berhasil dengan constraint dan 20/50 berhasil (190 pasang irisan) tanpa constraint.

---

Bagian di bawah ini mencatat pekerjaan Backend 3 dan Frontend (Azka). Asisten AI yang dipakai: Claude Code. Setiap endpoint diuji dengan `go test`, dan GET /jadwal/saya juga diuji manual lewat Postman.

## Jadwal saya (internal/http/jadwal_baca.go, internal/http/jadwal_baca_test.go, internal/http/server.go)
- Prompt: "Bantu buat kode endpoint untuk GET /jadwal/saya"
- Dipakai: mySchedules, scheduleFromRow, mySchedulesBody di http/jadwal_baca.go; TestMySchedulesHTTP, insertMySchedule, decodeMySchedules, scheduleIDs di http/jadwal_baca_test.go; rute GET /api/v1/jadwal/saya (mahasiswa, dosen) di server.go. Query memakai StudentSchedules dan LecturerSchedules yang sudah ada di store/jadwal_baca.go
- Diubah: jenis yang tidak valid diubah dari 200 data kosong menjadi 422 VALIDASI_GAGAL

## Uji manual lewat Postman
- Prompt: "buatkan test untuk postman"
- Dipakai: koleksi Postman yang menyiapkan data lewat API (masuk dan ganti sandi tiap akun, impor akun dan kelompok, ketersediaan ruang, dosen, dan kelompok, POST /jadwal), lalu menguji GET /jadwal/saya untuk dosen, mahasiswa, filter jenis, parameter identitas yang diabaikan, 422, 403, dan 401
- Diubah: -

## Pengingat H-1 (internal/clock/clock.go, internal/store/pengingat.go, internal/http/pengingat.go, internal/http/server.go)
- Prompt: "Buat kode untuk endpoint /pengingat"
- Dipakai: NextWorkday di clock.go; LecturerReminders, StudentReminders, reminders di store/pengingat.go; reminders di http/pengingat.go; rute GET /api/v1/pengingat (mahasiswa, dosen) di server.go
- Diubah: -

## Tes pengingat (internal/clock/clock_test.go, internal/store/pengingat_test.go, internal/http/pengingat_test.go)
- Prompt: "buatkan test untuk handler dan store"
- Dipakai: TestNextWorkday di clock_test.go; TestReminders di store/pengingat_test.go; TestRemindersHTTP, TestRemindersWeekend di http/pengingat_test.go
- Diubah: TestRemindersWeekend gagal saat saya jalankan karena fixture memakai akun D02 dan 5025000001 yang belum dibuat (foreign key); ditambah dua panggilan createAccount setelah saya kirim output error ke AI

## Kelompok belum terjadwal (internal/store/kelompok_belum_terjadwal.go, internal/http/kelompok_belum_terjadwal.go, internal/http/server.go)
- Prompt: "Buat kode untuk endpoint /kelompok/belum-terjadwal"
- Dipakai: ListUnscheduledGroups di store/kelompok_belum_terjadwal.go; unscheduledGroups di http/kelompok_belum_terjadwal.go; rute GET /api/v1/kelompok/belum-terjadwal di server.go
- Diubah: kode awalnya ditambahkan ke kelompok.go (store dan http), lalu saya pindahkan ke file kelompok_belum_terjadwal.go sendiri agar terpisah dari kode impor dan daftar kelompok.

## Tes kelompok belum terjadwal (internal/store/kelompok_belum_terjadwal_test.go, internal/http/kelompok_belum_terjadwal_test.go)
- Prompt: "buatkan test untuk handler dan store endpoint"
- Dipakai: seedBelumTerjadwal, unscheduledKodes, TestListUnscheduledGroupsPerJenis, TestListUnscheduledGroupsRowContent, TestListUnscheduledGroupsPaging, TestListUnscheduledGroupsAfterCancel, TestListUnscheduledGroupsEmpty di store; seedUnscheduled, insertJadwal, getUnscheduled, kodes, TestUnscheduledGroupsFilterPerJenis, TestUnscheduledGroupsBody, TestUnscheduledGroupsPaging, TestUnscheduledGroupsAfterCancel, TestUnscheduledGroupsEmpty, TestUnscheduledGroupsValidation, TestUnscheduledGroupsAuth, TestUnscheduledGroupsRouteNotShadowed di http
- Diubah: -

## Kalender jadwal koordinator (internal/store/jadwal_baca.go, internal/http/jadwal_baca.go, internal/http/server.go, internal/penjadwalan/layanan.go)
- Prompt: "Buatkan kode lengkap untuk endpoint GET /jadwal (calendar)"
- Dipakai: FilterJadwal, saringJadwal, ListSchedules di store/jadwal_baca.go; listSchedules di http/jadwal_baca.go; rute GET /api/v1/jadwal (koordinator) di server.go; FromRows di layanan.go
- Diubah: listSchedules digabung ke file jadwal_baca.go yang sudah berisi handler jadwal/saya buatan saya; scheduleFromRow (salinan fromRow) dihapus dan mySchedules ikut memakai FromRows, supaya pengubahan baris ke Jadwal hanya ada di satu tempat.

## Tes kalender (internal/store/jadwal_kalender_test.go, internal/http/jadwal_baca_test.go)
- Prompt: "buatkan test untuk endpoint kalender"
- Dipakai: TestListSchedules (11 kasus: setiap saringan, batas hari WIB vs UTC, urutan, paginasi) di store/jadwal_kalender_test.go; TestListSchedulesHTTP, TestListSchedulesHTTPValidation, TestListSchedulesHTTPRoles di http/jadwal_baca_test.go
- Diubah: -

## Verifikasi
- Seluruh request di koleksi Postman lulus pada database baru (docker compose down -v lalu up) pada 12 Des 2026.
- `go test -race -count=1 -v -run 'NextWorkday|Reminders'` lulus di paket clock, store, dan http, lalu `gofmt -l . && go vet ./... && go test -race -count=1 ./...` lulus di semua paket pada 13 Des 2026.
- `go test -v -run ListSchedules ./internal/store/ ./internal/http/` lulus: 11 subtes store dan 3 tes HTTP (200, 422, 403, 401).
- `gofmt -l .` bersih, `go vet ./...` bersih, `go test -race -count=1 ./...` lulus di semua paket pada 13 Des 2026.
- `go test -race -count=1 -v -run UnscheduledGroups ./internal/store ./internal/http` lulus (13 tes: 5 store, 8 http) dan `go test -race -count=1 ./...` lulus di semua paket pada 14 Des 2026.
