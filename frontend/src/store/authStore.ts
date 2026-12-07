import { create } from 'zustand';
import { createJSONStorage, persist } from 'zustand/middleware';
import type { components } from '../api/schema';

type Peran = components['schemas']['Peran'];
type Token = components['schemas']['Token'];

interface AuthState {
  token: string | null;
  peran: Peran | null;
  kedaluwarsa: string | null;
  wajibGantiSandi: boolean;
  sesiBerakhir: boolean;
  kembaliKe: string | null;

  masuk: (t: Token) => void;
  akhiriSesi: (kembaliKe?: string) => void;
  hapusPesanSesi: () => void;
  hapusKembaliKe: () => void;
}

// sessionStorage Zustand
export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      peran: null,
      kedaluwarsa: null,
      wajibGantiSandi: false,
      sesiBerakhir: false,
      kembaliKe: null,

      masuk: (t) =>
        set({
          token: t.token,
          peran: t.peran,
          kedaluwarsa: t.kedaluwarsa,
          wajibGantiSandi: t.wajib_ganti_sandi,
          sesiBerakhir: false,
        }),

      akhiriSesi: (kembaliKe) =>
        set({
          token: null,
          peran: null,
          kedaluwarsa: null,
          wajibGantiSandi: false,
          sesiBerakhir: true,
          kembaliKe:
            kembaliKe && kembaliKe.startsWith('/') && !kembaliKe.startsWith('/auth/')
              ? kembaliKe
              : null,
        }),

      hapusPesanSesi: () => set({ sesiBerakhir: false }),
      hapusKembaliKe: () => set({ kembaliKe: null }),
    }),
    {
      name: 'sijadwal-auth',
      storage: createJSONStorage(() => sessionStorage),
      partialize: (s) => ({
        token: s.token,
        peran: s.peran,
        kedaluwarsa: s.kedaluwarsa,
        wajibGantiSandi: s.wajibGantiSandi,
      }),
      // Token yang sudah kedaluwarsa dibuang saat dimuat ulang.
      onRehydrateStorage: () => (state) => {
        if (state?.kedaluwarsa && new Date(state.kedaluwarsa) <= new Date()) {
          state.akhiriSesi();
        }
      },
    },
  ),
);