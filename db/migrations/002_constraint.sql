CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE ketersediaan_dosen ADD CONSTRAINT ketersediaan_dosen_tumpang
  EXCLUDE USING gist (kode_dosen WITH =, jenis WITH =, rentang WITH &&);
ALTER TABLE ketersediaan_ruang ADD CONSTRAINT ketersediaan_ruang_tumpang
  EXCLUDE USING gist (kode_ruang WITH =, rentang WITH &&);
ALTER TABLE ketersediaan_kelompok ADD CONSTRAINT ketersediaan_kelompok_tumpang
  EXCLUDE USING gist (kode_kelompok WITH =, jenis WITH =, rentang WITH &&);

ALTER TABLE jadwal ADD CONSTRAINT jadwal_bentrok_ruang
  EXCLUDE USING gist (kode_ruang WITH =, rentang WITH &&) WHERE (status = 'terjadwal');
ALTER TABLE panel_jadwal ADD CONSTRAINT panel_bentrok_penguji
  EXCLUDE USING gist (kode_dosen WITH =, rentang WITH &&) WHERE (status = 'terjadwal');
CREATE UNIQUE INDEX jadwal_satu_per_jenis ON jadwal (kode_kelompok, jenis) WHERE status = 'terjadwal';
