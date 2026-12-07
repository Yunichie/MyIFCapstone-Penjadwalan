import { useEffect, useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { z } from 'zod';

import { masuk } from '../../api/auth';
import { ApiError } from '../../api/client';
import { useAuthStore } from '../../store/authStore';
import './loginPage.css';

// Validasi sisi klien hanya "wajib diisi". Format identitas/kata sandi sengaja tidak
// dicek: backend membuat pesan galat login umum agar tidak membocorkan isi akun.
const skema = z.object({
  identitas: z.string().trim().min(1, 'Identitas wajib diisi'),
  kata_sandi: z.string().min(1, 'Kata sandi wajib diisi'),
});
type NilaiForm = z.infer<typeof skema>;

// Logika UI bercabang pada error.kode (stabil); teks tampilan ditetapkan di sini.
const PESAN = {
  salah: 'Identitas atau kata sandi salah.',
  terlaluBanyak: 'Terlalu banyak percobaan, coba lagi nanti.',
  jaringan: 'Gagal memuat data, periksa koneksi Anda.',
  umum: 'Permintaan tidak dapat diproses. Muat ulang halaman lalu coba lagi.',
  sesiBerakhir: 'Sesi Anda telah berakhir. Silakan masuk kembali.',
} as const;

// Dipakai bila header Retry-After tidak terbaca (mis. CORS belum mengeksposnya pada build).
const JEDA_BAWAAN_DETIK = 60;

type Banner = { tipe: 'galat' | 'info'; teks: string; bisaCobaLagi?: boolean };

export default function LoginPage() {
  const navigate = useNavigate();

  const [banner, setBanner] = useState<Banner | null>(() =>
    useAuthStore.getState().sesiBerakhir
      ? { tipe: 'info', teks: PESAN.sesiBerakhir }
      : null,
  );
  const [sisaDetik, setSisaDetik] = useState(0);

  const {
    register,
    handleSubmit,
    setError,
    setFocus,
    formState: { errors },
  } = useForm<NilaiForm>({
    resolver: zodResolver(skema),
    defaultValues: { identitas: '', kata_sandi: '' },
  });

  // Pesan "sesi berakhir" hanya tampil sekali.
  useEffect(() => {
    useAuthStore.getState().hapusPesanSesi();
  }, []);

  const { mutate, isPending, reset } = useMutation({
    mutationFn: masuk,
    onSuccess: (token) => {
      const { masuk: simpanSesi, kembaliKe, hapusKembaliKe } = useAuthStore.getState();
      simpanSesi(token);

      if (token.wajib_ganti_sandi) {
        // Akun baru: wajib ganti kata sandi sebelum fitur lain (TIM-01).
        navigate('/auth/ganti-sandi', { replace: true });
      } else {
        hapusKembaliKe();
        navigate(kembaliKe ?? '/', { replace: true });
      }
    },
    onError: tanganiGalat,
  });

  // Hitung mundur setelah 429; tombol aktif lagi saat habis.
  useEffect(() => {
    if (sisaDetik <= 0) return;
    const id = window.setTimeout(() => {
      setSisaDetik(sisaDetik - 1);
      if (sisaDetik - 1 <= 0) {
        setBanner(null);
        reset();
      }
    }, 1000);
    return () => window.clearTimeout(id);
  }, [sisaDetik, reset]);

  function tanganiGalat(err: unknown) {
    if (!(err instanceof ApiError)) {
      setBanner({ tipe: 'galat', teks: PESAN.umum });
      return;
    }

    // Jaringan putus atau 5xx: hasil tidak diketahui; isian tetap, tawarkan coba lagi.
    if (err.status === 0 || err.status >= 500) {
      setBanner({ tipe: 'galat', teks: PESAN.jaringan, bisaCobaLagi: true });
      return;
    }

    switch (err.kode) {
      case 'TIDAK_TERAUTENTIKASI':
        // Di form login: tanpa redirect.
        setBanner({ tipe: 'galat', teks: PESAN.salah });
        return;

      case 'TERLALU_BANYAK_PERMINTAAN':
        setSisaDetik(err.retryAfter ?? JEDA_BAWAAN_DETIK);
        setBanner({ tipe: 'galat', teks: PESAN.terlaluBanyak });
        return;

      case 'VALIDASI_GAGAL': {
        // Petakan detail per field ke formulir; sisanya ke banner.
        const sisa: string[] = [];
        let pertama: keyof NilaiForm | null = null;
        for (const [kunci, nilai] of Object.entries(err.detail ?? {})) {
          if (kunci === 'identitas' || kunci === 'kata_sandi') {
            setError(kunci, { type: 'server', message: String(nilai) });
            pertama ??= kunci;
          } else {
            sisa.push(String(nilai));
          }
        }
        if (pertama) setFocus(pertama);
        if (sisa.length > 0 || !pertama) {
          setBanner({ tipe: 'galat', teks: sisa.join(' ') || PESAN.umum });
        }
        return;
      }

      default:
        // PERMINTAAN_RUSAK (400) dan kode tak dikenal.
        setBanner({ tipe: 'galat', teks: PESAN.umum });
    }
  }

  function onSubmit(nilai: NilaiForm) {
    if (isPending || sisaDetik > 0) return; // cegah kirim ganda (FE-09)
    setBanner(null);
    mutate({ identitas: nilai.identitas, kata_sandi: nilai.kata_sandi });
  }

  const tombolNonaktif = isPending || sisaDetik > 0;

  return (
    <div className="login-page">
      <header className="login-page__bar">
        <span className="login-page__merek">SiJadwal</span>
        <nav className="login-page__nav" aria-label="Navigasi utama">
          {/* Menu navbar diisi nanti */}
        </nav>
      </header>

      <main className="login-page__isi">
        <div className="login-page__kolom">
          <h1 className="login-page__judul">Masuk</h1>

          <form className="login-form" onSubmit={handleSubmit(onSubmit)} noValidate>
            <div className="login-field">
              <label className="login-field__label" htmlFor="identitas">
                Identitas
              </label>
              <input
                id="identitas"
                type="text"
                className="login-field__input"
                placeholder="NRP, kode dosen, atau kode koordinator"
                autoComplete="username"
                autoCapitalize="off"
                spellCheck={false}
                aria-invalid={errors.identitas ? true : undefined}
                aria-describedby={errors.identitas ? 'identitas-galat' : undefined}
                {...register('identitas')}
              />
              {errors.identitas && (
                <p id="identitas-galat" className="login-field__galat">
                  {errors.identitas.message}
                </p>
              )}
            </div>

            <div className="login-field">
              <label className="login-field__label" htmlFor="kata_sandi">
                Kata sandi
              </label>
              <input
                id="kata_sandi"
                type="password"
                className="login-field__input"
                placeholder="Masukkan kata sandi"
                autoComplete="current-password"
                aria-invalid={errors.kata_sandi ? true : undefined}
                aria-describedby={errors.kata_sandi ? 'kata_sandi-galat' : undefined}
                {...register('kata_sandi')}
              />
              {errors.kata_sandi && (
                <p id="kata_sandi-galat" className="login-field__galat">
                  {errors.kata_sandi.message}
                </p>
              )}
            </div>

            <button
              type="submit"
              className="login-form__kirim"
              disabled={tombolNonaktif}
              aria-busy={isPending}
            >
              {isPending ? 'Memproses…' : 'Masuk'}
            </button>
          </form>

          {banner && (
            <div
              className={`login-banner login-banner--${banner.tipe}`}
              role={banner.tipe === 'galat' ? 'alert' : 'status'}
            >
              <p className="login-banner__teks">
                {banner.teks}
                {sisaDetik > 0 &&  `Coba lagi dalam ${sisaDetik} detik.`}
              </p>
              {banner.bisaCobaLagi && (
                <button
                  type="button"
                  className="login-banner__aksi"
                  disabled={isPending}
                  onClick={() => void handleSubmit(onSubmit)()}
                >
                  Coba lagi
                </button>
              )}
            </div>
          )}
        </div>
      </main>
    </div>
  );
}
