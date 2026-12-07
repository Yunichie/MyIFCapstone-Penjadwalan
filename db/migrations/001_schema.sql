CREATE TABLE akun (
  identitas         TEXT PRIMARY KEY,
  peran             TEXT NOT NULL CHECK (peran IN ('mahasiswa','dosen','mitra','koordinator')),
  nama              TEXT NOT NULL CHECK (char_length(nama) BETWEEN 1 AND 200),
  email             TEXT NOT NULL,
  hash_sandi        TEXT NOT NULL,
  wajib_ganti_sandi BOOLEAN NOT NULL DEFAULT TRUE,
  dibuat_pada       TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (peran <> 'mahasiswa' OR identitas ~ '^[0-9]{10}$'),
  CHECK (peran <> 'dosen'     OR identitas ~ '^[A-Za-z0-9]{2,10}$'),
  CHECK (peran <> 'mitra'     OR identitas ~ '^MTR-[0-9]{3}$')
);

CREATE TABLE kelompok (
  kode_kelompok TEXT PRIMARY KEY CHECK (kode_kelompok ~ '^CP-[0-9]{4}-[0-9]-[0-9]{2}$'),
  nama          TEXT NOT NULL,
  pembimbing    TEXT NOT NULL REFERENCES akun (identitas)
);

CREATE TABLE anggota_kelompok (
  kode_kelompok TEXT NOT NULL REFERENCES kelompok ON DELETE CASCADE,
  nrp           TEXT NOT NULL REFERENCES akun (identitas),
  PRIMARY KEY (kode_kelompok, nrp)
);
CREATE INDEX anggota_nrp ON anggota_kelompok (nrp);

CREATE TABLE ruang (
  kode      TEXT PRIMARY KEY CHECK (kode ~ '^[A-Za-z0-9-]{1,20}$'),
  nama      TEXT NOT NULL,
  kapasitas INT CHECK (kapasitas > 0),
  aktif     BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE jenis_sidang (
  kode            TEXT PRIMARY KEY CHECK (kode IN ('proposal','akhir')),
  jendela_mulai   DATE NOT NULL,
  jendela_selesai DATE NOT NULL,
  durasi_menit    INT NOT NULL CHECK (durasi_menit > 0 AND durasi_menit % 30 = 0),
  panel_min       INT NOT NULL DEFAULT 2,
  panel_maks      INT NOT NULL DEFAULT 3,
  CHECK (jendela_selesai >= jendela_mulai),
  CHECK (panel_min >= 1 AND panel_min <= panel_maks)
);

CREATE TABLE ketersediaan_dosen (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kode_dosen TEXT NOT NULL REFERENCES akun (identitas),
  jenis      TEXT NOT NULL REFERENCES jenis_sidang (kode),
  rentang    TSTZRANGE NOT NULL CHECK (NOT isempty(rentang) AND lower_inc(rentang) AND NOT upper_inc(rentang))
);

CREATE TABLE ketersediaan_ruang (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kode_ruang TEXT NOT NULL REFERENCES ruang (kode),
  rentang    TSTZRANGE NOT NULL CHECK (NOT isempty(rentang) AND lower_inc(rentang) AND NOT upper_inc(rentang))
);

CREATE TABLE ketersediaan_kelompok (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kode_kelompok TEXT NOT NULL REFERENCES kelompok ON DELETE CASCADE,
  jenis         TEXT NOT NULL REFERENCES jenis_sidang (kode),
  rentang       TSTZRANGE NOT NULL CHECK (NOT isempty(rentang) AND lower_inc(rentang) AND NOT upper_inc(rentang))
);

CREATE TABLE jadwal (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  kode_kelompok TEXT NOT NULL REFERENCES kelompok,
  jenis         TEXT NOT NULL REFERENCES jenis_sidang (kode),
  kode_ruang    TEXT NOT NULL REFERENCES ruang (kode),
  rentang       TSTZRANGE NOT NULL CHECK (NOT isempty(rentang) AND lower_inc(rentang) AND NOT upper_inc(rentang)),
  status        TEXT NOT NULL DEFAULT 'terjadwal' CHECK (status IN ('terjadwal','dibatalkan')),
  dibuat_pada   TIMESTAMPTZ NOT NULL DEFAULT now(),
  diubah_pada   TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (id, rentang, status)
);

CREATE TABLE panel_jadwal (
  jadwal_id  BIGINT    NOT NULL,
  kode_dosen TEXT      NOT NULL REFERENCES akun (identitas),
  rentang    TSTZRANGE NOT NULL,
  status     TEXT      NOT NULL,
  PRIMARY KEY (jadwal_id, kode_dosen),
  FOREIGN KEY (jadwal_id, rentang, status)
    REFERENCES jadwal (id, rentang, status) ON UPDATE CASCADE ON DELETE CASCADE
);
