# Frontend MyIF Capstone

## Persiapan

Butuh Node 24 LTS.

```sh
cd frontend
npm ci
cp .env.example .env.local
```

`.env.local` tidak di-commit. Isinya:

| Variabel | Dipakai saat | Keterangan |
|---|---|---|
| `API_TARGET` | `npm run dev` | Tujuan proxy Vite untuk `/api`. Kosong = mock Prism di `http://localhost:4010` |
| `VITE_API_URL` | `npm run build` | Alamat mutlak backend untuk hasil build. Kosongkan saat pengembangan. Nilainya tertanam di bundel dan terlihat publik, jadi jangan isi rahasia |

## Menjalankan dengan backend sungguhan

1. Jalankan backend dari akar repositori (lihat `../README.md`), misalnya `docker compose up -d --build --wait`. Pastikan `CORS_ALLOWED_ORIGINS` di `.env` akar memuat `http://localhost:5173`.
2. Di `.env.local`: `API_TARGET=http://localhost:8111`.
3. Jalankan:

   ```sh
   npm run dev
   ```

   Buka `http://localhost:5173`. Masuk sebagai koordinator dengan `KOORDINATOR_IDENTITAS` dan `KATA_SANDI_AWAL` dari `.env` akar.

## Menjalankan dengan mock (Prism)

1. Di `.env.local`, kosongkan `API_TARGET=`.
2. Di terminal lain, dari folder `frontend`:

   ```sh
   npx @stoplight/prism-cli mock ../openapi.yaml
   ```

3. `npm run dev`, lalu buka `http://localhost:5173`. Prism menjawab dengan contoh dari kontrak, jadi datanya tidak berubah setelah disimpan.

## Deploy ke server tim
 
Server tidak punya Node, jadi build dijalankan di container Node sementara. Sekali saja, setelah `main` berisi folder `frontend/scripts`:
 
```sh
ssh -i ~/.ssh/capstone_tim-6a tim-6a@77.216.195.90
cp ~/app/frontend/scripts/deploy-frontend.sh ~/deploy-frontend.sh
chmod +x ~/deploy-frontend.sh
```
 
Setiap kali deploy frontend:
 
```sh
~/deploy-frontend.sh
```
 
Skrip memakai lock yang sama dengan `deploy.sh`, menarik `main` (`--ff-only`), membangun dengan `VITE_API_URL=http://77.216.195.90:8111`, lalu menyalakan layanan `frontend`. Hasilnya di `http://77.216.195.90:3111`. `CORS_ALLOWED_ORIGINS` di `~/app/.env` harus memuat `http://77.216.195.90:3111`.