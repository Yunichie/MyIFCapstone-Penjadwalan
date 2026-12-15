import { Outlet } from 'react-router'
import logo from '@/assets/logo.png'

/**
 * Layout for the login and change-password pages: a card with the full logo
 * above the form. The change-password page adds its own back button in the
 * card's top-left corner (the card is `relative` for that).
 */
export function AuthLayout() {
  return (
    <div className="flex min-h-dvh items-start justify-center bg-slate-50 px-4 py-8 text-slate-900 sm:items-center">
      <main className="relative w-full max-w-md rounded-lg border border-slate-200 bg-white p-6 shadow-sm">
        <img src={logo} alt="Capstone Project" className="mx-auto mb-6 h-auto w-56 max-w-full" />
        <Outlet />
      </main>
    </div>
  )
}