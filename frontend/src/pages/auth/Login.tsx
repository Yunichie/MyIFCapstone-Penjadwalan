// TEMPORARY: replaced by the login form (RHF + Zod) in the next step.
// Exists only so the /auth/masuk route and guard redirects can be tested.
import { useSession } from '@/store/session'

export function Login() {
  const endReason = useSession((s) => s.endReason)
  return (
    <section aria-labelledby="login-title">
      <h1 id="login-title" className="text-xl font-semibold">
        Masuk
      </h1>
      {endReason === 'expired' && (
        <p role="status" className="mt-2 rounded bg-amber-50 px-3 py-2 text-sm text-amber-900">
          Sesi Anda berakhir. Silakan masuk kembali.
        </p>
      )}
    </section>
  )
}