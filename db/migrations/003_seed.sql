INSERT INTO jenis_sidang (kode, jendela_mulai, jendela_selesai, durasi_menit, panel_min, panel_maks) VALUES
  ('proposal', '2026-12-14', '2026-12-18', 30, 2, 3),
  ('akhir',    '2027-01-11', '2027-01-15', 60, 2, 3)
ON CONFLICT (kode) DO NOTHING;

INSERT INTO ruang (kode, nama, kapasitas) VALUES
  ('IF-101', 'Ruang IF-101', 12),
  ('IF-102', 'Ruang IF-102', 12)
ON CONFLICT (kode) DO NOTHING;
