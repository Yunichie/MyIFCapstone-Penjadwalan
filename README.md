# MyIFCapstone-Penjadwalan

## Menjalankan secara lokal

Butuh Go 1.25+ dan Docker Compose.

1. Salin `.env.example` ke `.env`, lalu ganti kata sandinya:

   ```sh
   cp .env.example .env
   ```

2. Jalankan PostgreSQL 16 di `localhost:5511` (sekaligus membuat database `sijadwal_test`):

   ```sh
   docker compose up -d db
   ```

3. Muat variabel dari `.env`. Untuk bash/zsh:

   ```sh
   set -a; . ./.env; set +a
   ```

4. Jalankan server di `http://localhost:8111/healthz`:

   ```sh
   go run ./cmd/server
   ```

5. Jalankan tes (tes database memakai `TEST_DATABASE_URL`):

   ```sh
   go test ./...
   ```

## Menjalankan dengan Docker

Isi `.env` (minimal `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `JWT_SECRET` 32+ karakter, dan `KATA_SANDI_AWAL` 8–72 karakter), lalu:

```sh
docker compose up -d --build --wait
curl http://localhost:8111/healthz
```

Saat pertama start, app membuat akun koordinator `KOORDINATOR_IDENTITAS` dengan sandi `KATA_SANDI_AWAL`. Akun yang sudah ada tidak diubah.

## Alur kerja tim

1. Aktifkan hook git sekali per clone:

   ```sh
   git config core.hooksPath .githooks
   ```

   - `pre-commit`: menolak commit kalau file `.go` yang di-stage belum `gofmt`, lalu menjalankan `go vet ./...`.
   - `commit-msg`: menolak pesan commit yang tidak mengikuti [Conventional Commits](https://www.conventionalcommits.org/), misalnya `feat(jadwal): tambah POST /jadwal`.

2. Kerjakan di branch sendiri, lalu push branch itu. CI (`.github/workflows/ci.yml`) berjalan di setiap push ke branch mana pun: cek `go mod tidy`, `gofmt`, `go vet`, dan `go test -race` dengan PostgreSQL 16.

3. Setelah CI di branch itu hijau, fast-forward `main` lalu push:

   ```sh
   git checkout main && git pull
   git merge --ff-only feat/nama-branch
   git push
   ```

   Kalau `--ff-only` gagal karena `main` sudah maju, rebase branch ke `main`, push lagi, tunggu CI hijau, lalu ulangi.
