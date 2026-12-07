import { Navigate } from 'react-router-dom';

import { useAuthStore } from '../store/authStore';

// Satu rute "/" yang menampilkan beranda sesuai peran.
export default function BerandaPeran() {
  // ASUMSI nama field store: peran (sesuaikan dengan authStore).
  const peran = useAuthStore((s) => s.peran);

  switch (peran) {
    case 'koordinator':
      return <div>beranda koordinator</div>;
    case 'dosen':
      return <div>beranda dosen</div>;
    case 'mahasiswa':
      return <div>beranda mahasiswa</div>;
    default:
      // mitra: hanya masuk dan ganti kata sandi, tidak ada fitur lain.
      return <Navigate to="/tidak-berhak" replace />;
  }
}