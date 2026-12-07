import { createHashRouter } from 'react-router-dom';

import LoginPage from '../pages/auth/loginPage';
import ChangePasswordPage from '../pages/auth/changePasswordPage';
import { RequireAuth, RequireRole } from './guards';
import BerandaPeran from '../pages/home';

// Placeholder sementara untuk layar yang belum dibuat (nama sesuai tabel bagian B proposal).
function Placeholder({ nama }: { nama: string }) {
  return <div>placeholder {nama}</div>;
}

// createHashRouter: nginx pada paket Docker belum punya fallback ke index.html (bagian E proposal).
export const router = createHashRouter([
  { path: '/auth/masuk', element: <LoginPage /> },
  {
    element: <RequireAuth />,
    children: [
      { path: '/auth/ganti-sandi', element: <ChangePasswordPage /> }, // TIM-01
      { path: '/', element: <BerandaPeran /> },
      { path: '/tidak-berhak', element: <Placeholder nama="tidak berhak" /> }, // FE-04

      // Koordinator
      {
        element: <RequireRole peran={['koordinator']} />,
        children: [
          { path: '/impor/akun', element: <Placeholder nama="impor akun" /> },
          { path: '/impor/kelompok', element: <Placeholder nama="impor kelompok" /> }, // M6-02
          { path: '/kelompok', element: <Placeholder nama="daftar kelompok" /> }, // M6-02
          { path: '/kelompok/belum-terjadwal', element: <Placeholder nama="belum terjadwal" /> }, // M6-10
          { path: '/ruang', element: <Placeholder nama="kelola ruang" /> }, // M6-01
          { path: '/jenis-sidang', element: <Placeholder nama="kelola jenis sidang" /> }, // M6-01
          { path: '/jadwal', element: <Placeholder nama="kalender jadwal" /> }, // M6-08, M6-09
          { path: '/jadwal/baru', element: <Placeholder nama="jadwalkan kelompok" /> }, // M6-04, M6-05
          { path: '/jadwal/slot-kosong', element: <Placeholder nama="cari slot kosong" /> }, // M6-07
          { path: '/jadwal/:id', element: <Placeholder nama="pindah/batal jadwal" /> }, // M6-06
        ],
      },

      // Dosen
      {
        element: <RequireRole peran={['dosen']} />,
        children: [
          { path: '/ketersediaan/saya', element: <Placeholder nama="ketersediaan saya" /> }, // M6-03
        ],
      },

      // Mahasiswa dan dosen (hanya data sendiri)
      {
        element: <RequireRole peran={['mahasiswa', 'dosen']} />,
        children: [
          { path: '/jadwal/saya', element: <Placeholder nama="jadwal saya" /> }, // M6-08, M6-11
        ],
      },
    ],
  },
  { path: '*', element: <Placeholder nama="404" /> }, // FE-03
]);