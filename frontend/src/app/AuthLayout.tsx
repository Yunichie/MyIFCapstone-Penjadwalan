import { Outlet } from 'react-router'

/** Simple layout for the login and change-password pages. */
export function AuthLayout() {
  return (
    <div className="flex min-h-dvh items-center justify-center bg-slate-50 px-4 py-8 text-slate-900">
      <main className="w-full max-w-sm rounded-lg border border-slate-200 bg-white p-6 shadow-sm">
        <p className="mb-4 text-center text-lg font-semibold">MyIF Capstone</p>
        <Outlet />
      </main>
    </div>
  )
}