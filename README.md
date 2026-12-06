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
