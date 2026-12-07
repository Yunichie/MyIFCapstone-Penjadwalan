import { useEffect } from 'react';
import { Navigate, Outlet, useLocation } from 'react-router-dom';

import type { components } from '../api/schema';
import { useAuthStore } from '../store/authStore';

type Peran = components['schemas']['Peran'];

// Lapisan 1: wajib sudah masuk; akun baru wajib ganti kata sandi dulu (TIM-01).
export function RequireAuth() {
  const location = useLocation();
  const token = useAuthStore((s) => s.token);
  const wajibGantiSandi = useAuthStore((s) => s.wajibGantiSandi);

  useEffect(() => {
    // Simpan halaman tujuan agar setelah masuk kembali ke sana (field kembaliKe dibaca LoginPage).
    // Hanya rute internal selain halaman auth (sama dengan aturan akhiriSesi di store).
    if (!token && !location.pathname.startsWith('/auth/')) {
      useAuthStore.setState({ kembaliKe: location.pathname });
    }
  }, [token, location.pathname]);

  if (!token) return <Navigate to="/auth/masuk" replace />;

  if (wajibGantiSandi && location.pathname !== '/auth/ganti-sandi') {
    return <Navigate to="/auth/ganti-sandi" replace />;
  }

  return <Outlet />;
}

// Lapisan 2: batasi per peran. Menyembunyikan menu bukan keamanan; server tetap penegak (403).
export function RequireRole({ peran }: { peran: Peran[] }) {
  const peranSaya = useAuthStore((s) => s.peran);

  if (!peranSaya || !peran.includes(peranSaya)) {
    return <Navigate to="/tidak-berhak" replace />;
  }
  return <Outlet />;
}