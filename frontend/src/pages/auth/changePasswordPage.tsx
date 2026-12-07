import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { z } from 'zod';

import { gantiSandi } from '../../api/auth';
import { ApiError } from '../../api/client';
import { useAuthStore } from '../../store/authStore';
import './loginPage.css'; // memakai gaya halaman Masuk agar tampilan konsisten

// Skema mencerminkan kontrak: kata sandi baru 8-72 karakter dan tidak sama dengan
// kata sandi lama. Server tetap penentu; detail 422 dipetakan ke field.
const skema = z
  .object({
    kata_sandi_lama: z.string().min(1, 'Kata sandi lama wajib diisi'),
    kata_sandi_baru: z
      .string()
      .min(8, 'Kata sandi baru minimal 8 karakter')
      .max(72, 'Kata sandi baru maksimal 72 karakter'),
  })
  .refine((v) => v.kata_sandi_baru !== v.kata_sandi_lama, {
    path: ['kata_sandi_baru'],
    message: 'Kata sandi baru tidak boleh sama dengan kata sandi lama',
  });
type NilaiForm = z.infer<typeof skema>;

const PESAN = {
  wajib: 'Anda harus mengganti kata sandi sebelum melanjutkan.',
  jaringan: 'Gagal memuat data, periksa koneksi Anda.',
  umum: 'Permintaan tidak dapat diproses. Muat ulang halaman lalu coba lagi.',
} as const;

type Banner = { tipe: 'galat' | 'info'; teks: string; bisaCobaLagi?: boolean };

export default function ChangePasswordPage() {
  const navigate = useNavigate();

  
  const wajibGantiSandi = useAuthStore((s) => s.wajibGantiSandi);

  const [banner, setBanner] = useState<Banner | null>(null);

  const {
    register,
    handleSubmit,
    setError,
    setFocus,
    formState: { errors },
  } = useForm<NilaiForm>({
    resolver: zodResolver(skema),
    defaultValues: { kata_sandi_lama: '', kata_sandi_baru: '' },
  });

  const { mutate, isPending } = useMutation({
    mutationFn: gantiSandi,
    onSuccess: () => {
      // 204: wajib_ganti_sandi sekarang false; setelah ini tidak diminta lagi.
      useAuthStore.setState({ wajibGantiSandi: false });
      navigate('/', { replace: true });
    },
    onError: tanganiGalat,
  });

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

    // 401 di luar halaman login ditangani terpusat oleh klien API (hapus token, ke /auth/masuk).
    if (err.kode === 'VALIDASI_GAGAL') {
      const sisa: string[] = [];
      let pertama: keyof NilaiForm | null = null;
      for (const [kunci, nilai] of Object.entries(err.detail ?? {})) {
        if (kunci === 'kata_sandi_lama' || kunci === 'kata_sandi_baru') {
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

    // PERMINTAAN_RUSAK (400) dan kode tak dikenal.
    setBanner({ tipe: 'galat', teks: PESAN.umum });
  }

  function onSubmit(nilai: NilaiForm) {
    if (isPending) return; // cegah kirim ganda (FE-09)
    setBanner(null);
    mutate({
      kata_sandi_lama: nilai.kata_sandi_lama,
      kata_sandi_baru: nilai.kata_sandi_baru,
    });
  }

  // Pesan wajib tampil selama akun belum mengganti kata sandi awal.
  const info: Banner | null = wajibGantiSandi ? { tipe: 'info', teks: PESAN.wajib } : null;

  return (
    <div className="login-page">
      <header className="login-page__bar">
        <span className="login-page__merek">SiJadwal</span>
        <nav className="login-page__nav" aria-label="Navigasi utama" />
      </header>

      <main className="login-page__isi">
        <div className="login-page__kolom">
          <h1 className="login-page__judul">Ganti kata sandi</h1>

          {info && (
            <div className="login-banner login-banner--info" role="status" style={{ marginBottom: '1.5rem' }}>
              <p className="login-banner__teks">{info.teks}</p>
            </div>
          )}

          <form className="login-form" onSubmit={handleSubmit(onSubmit)} noValidate>
            <div className="login-field">
              <label className="login-field__label" htmlFor="kata_sandi_lama">
                Kata sandi lama
              </label>
              <input
                id="kata_sandi_lama"
                type="password"
                className="login-field__input"
                autoComplete="current-password"
                aria-invalid={errors.kata_sandi_lama ? true : undefined}
                aria-describedby={errors.kata_sandi_lama ? 'kata_sandi_lama-galat' : undefined}
                {...register('kata_sandi_lama')}
              />
              {errors.kata_sandi_lama && (
                <p id="kata_sandi_lama-galat" className="login-field__galat">
                  {errors.kata_sandi_lama.message}
                </p>
              )}
            </div>

            <div className="login-field">
              <label className="login-field__label" htmlFor="kata_sandi_baru">
                Kata sandi baru
              </label>
              <input
                id="kata_sandi_baru"
                type="password"
                className="login-field__input"
                placeholder="8 sampai 72 karakter"
                autoComplete="new-password"
                aria-invalid={errors.kata_sandi_baru ? true : undefined}
                aria-describedby={errors.kata_sandi_baru ? 'kata_sandi_baru-galat' : undefined}
                {...register('kata_sandi_baru')}
              />
              {errors.kata_sandi_baru && (
                <p id="kata_sandi_baru-galat" className="login-field__galat">
                  {errors.kata_sandi_baru.message}
                </p>
              )}
            </div>

            <button
              type="submit"
              className="login-form__kirim"
              disabled={isPending}
              aria-busy={isPending}
            >
              {isPending ? 'Memproses…' : 'Ganti kata sandi'}
            </button>
          </form>

          {banner && (
            <div className={`login-banner login-banner--${banner.tipe}`} role="alert">
              <p className="login-banner__teks">{banner.teks}</p>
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