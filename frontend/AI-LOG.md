## AI-LOG.md

## Klien API, tipe, store sesi, dan router 
- Prompt: klien fetch bertipe dari openapi.yaml, sesi di Zustand, router dengan guard per peran, halaman 404 dan tidak berhak
- Dipakai: `client.ts` dan `errors.ts`; `schema.d.ts` dari skrip `gen:api` (openapi-typescript lewat npx); fungsi API per tag kontrak; store sesi dengan persist ke sessionStorage; guards.tsx; dan routes.tsx;
- Diubah: token saya putuskan di-persist ke sessionStorage supaya refresh tidak membuat keluar; openapi-typescript tidak dipasang sebagai devDependency karena `npm ci` gagal ERESOLVE

## CI frontend
- Prompt (ringkasan): CI untuk frontend tanpa menjalankan tes Go dan deploy backend
- Dipakai: frontend.yml (Node 24; `npm ci`, lint, build, test bila `frontend/**` berubah); `paths-ignore: frontend/**` di ci.yml; `frontend` di .dockerignore
- Diubah: -

## Alur inti: belum terjadwal, jadwalkan, slot kosong, 409
- Prompt (ringkasan): alur Belum terjadwal → Jadwalkan dengan slot kosong → penanganan semua kode 409
- Dipakai: TanStack Query dengan kunci berprefiks `['jadwal']`, `['kelompok']`, `['ruang']` dan invalidasi setelah 201/409; form Jadwalkan; pesan 409 dengan saran per kode; tombol "Cek jadwal" untuk jaringan putus/5xx; `workingDays`; skrip seed data fiktif lokal; `schedule-flow.test.tsx`
- Diubah: tombol "Cari slot kosong" dihapus (slot dimuat otomatis), tanggal menjadi dropdown hari kerja, dan jam serta ruang hanya dipilih dari hasil slot kosong

## Kalender dan ekspor
- Prompt (ringkasan): kalender jadwal koordinator dengan dialog pindah dan batal serta tombol ekspor CSV
- Dipakai: kalender mingguan Senin–Jumat 07:00–20:00 per 30 menit; dialog pindah (PATCH hanya field yang berubah) dan batal dengan konfirmasi; ekspor sebagai blob ber-token dengan nama cadangan `jadwal-{jenis}.csv`; Modal dengan fokus terkunci; `calendar.test.tsx`
- Diubah: toggle per hari/per ruang dari wireframe diganti satu tampilan mingguan dengan filter ruang

## Ruang, jenis sidang, impor, daftar kelompok 
- Prompt (ringkasan): layar ruang (dengan ketersediaan ruang), jenis sidang, impor CSV, dan daftar kelompok (dengan waktu hadir)
- Dipakai: tabel ruang + RoomDialog; dua kartu form jenis sidang; grid ketersediaan dengan navigasi minggu; `converters.ts` untuk mengubah berkas data dosen ke format backend; halaman kelompok dan waktu hadir kelompok; `availability.test.ts`, `rooms.test.tsx`, `import.test.tsx`
- Diubah: halaman impor saya ubah setelah mendapat berkas seed dosen: jenis data menjadi Dosen, Mahasiswa, Kelompok, Ruang; 409 KETERSEDIAAN_DIPAKAI di ketersediaan ruang diubah agar menampilkan daftar jadwal terdampak dan sel merah

## Ketersediaan dosen, waktu hadir kelompok sendiri, jadwal saya, dan pengingat
- Prompt (ringkasan): layar dosen dan mahasiswa sesuai wireframe
- Dipakai: AvailabilityEditor bersama untuk `/ketersediaan/saya` dan `/kelompok/saya/ketersediaan`; hari di luar jendela tidak bisa diklik; MyScheduleList; halaman jadwal saya dengan banner pengingat; `my-availability.test.tsx`
- Diubah: -

## Perbaikan hasil review, tes FT3, dan deploy 
- Prompt (ringkasan): tinjau kode frontend, lengkapi tes FT3, lalu deploy sesuai panduan dosen
- Dipakai: tes 11 kode 409, klik ganda = 1 POST, jaringan putus/5xx; layanan `frontend` (nginx, profil `frontend`, port 3111); skrip deploy dengan lock yang sama dengan deploy.sh dan build di container `node:24-slim`; README untuk mock, backend asli, dan deploy
- Diubah: opsi `--user` dihapus dari `~/deploy-frontend.sh` di server karena tidak cocok dengan Docker di sana

## Tes E2E rebutan slot (frontend/playwright.config.ts, frontend/e2e/slot-race.spec.ts)
- Prompt (ringkasan): tes Playwright dua sesi browser yang berebut slot yang sama untuk FT3
- Dipakai: konfigurasi Playwright (chromium, 1 worker, dev server dengan `API_TARGET`); tes yang memilih dua kelompok dan satu slot kosong, mengisi form di dua konteks, menekan Jadwalkan bersamaan, memeriksa [201, 409] dan pemulihan sesi yang kalah, lalu membatalkan jadwal pemenang
- Diubah: -

## Verifikasi
- `npm run build`, `npm run lint`, dan `npm test` (80 tes) lulus pada 15 Des 2026.
- `npm run test:e2e` terhadap backend Go dan PostgreSQL 16 dengan data fiktif: 5/5 lulus, log server mencatat satu 201 dan satu 409 per putaran.
- Frontend tersaji di http://77.216.195.90:3111 dan login dari alamat itu berhasil pada 15 Des 2026.