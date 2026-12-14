-- Bukti T3: daftar pasangan jadwal aktif yang beririsan (ruang, penguji) atau ganda (kelompok per jenis).
-- Hasil yang benar adalah 0 baris.
SELECT 'ruang' AS jenis_irisan, a.kode_ruang AS kunci, a.id AS id_a, b.id AS id_b
FROM jadwal a
JOIN jadwal b ON a.kode_ruang = b.kode_ruang AND a.id < b.id AND a.rentang && b.rentang
WHERE a.status = 'terjadwal' AND b.status = 'terjadwal'
UNION ALL
SELECT 'penguji', a.kode_dosen, a.jadwal_id, b.jadwal_id
FROM panel_jadwal a
JOIN panel_jadwal b ON a.kode_dosen = b.kode_dosen AND a.jadwal_id < b.jadwal_id AND a.rentang && b.rentang
WHERE a.status = 'terjadwal' AND b.status = 'terjadwal'
UNION ALL
SELECT 'kelompok', a.kode_kelompok || '/' || a.jenis, a.id, b.id
FROM jadwal a
JOIN jadwal b ON a.kode_kelompok = b.kode_kelompok AND a.jenis = b.jenis AND a.id < b.id
WHERE a.status = 'terjadwal' AND b.status = 'terjadwal';
