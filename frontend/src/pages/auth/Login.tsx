import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { login } from '@/api/auth'
import { isApiError } from '@/api/errors'
import { TextField } from '@/components/TextField'
import { applyServerErrors } from '@/lib/form-errors'
import { useSession } from '@/store/session'
import { loginSchema, type LoginValues } from './schemas'

/**
 * Login page (BASE-01, FE-02), following the "Layar login" wireframe.
 * After a successful login the session is stored and GuestOnly redirects:
 * back to the original page (after an expired session) or home; RequireAuth
 * then sends users with wajib_ganti_sandi to the change-password page.
 */
export function Login() {
  const endReason = useSession((s) => s.endReason)
  const saveSession = useSession((s) => s.login)
  const [formError, setFormError] = useState<string | null>(null)
  // Seconds left before the server accepts another attempt (429 TERLALU_BANYAK_PERMINTAAN).
  const [cooldown, setCooldown] = useState(0)

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { identitas: '', kata_sandi: '' },
  })

  useEffect(() => {
    if (cooldown <= 0) return
    const timer = window.setTimeout(() => setCooldown((s) => s - 1), 1000)
    return () => window.clearTimeout(timer)
  }, [cooldown])

  const onSubmit = async (values: LoginValues) => {
    setFormError(null)
    try {
      saveSession(await login(values))
    } catch (error) {
      if (isApiError(error) && error.status === 429 && error.retryAfter) {
        setCooldown(Math.ceil(error.retryAfter))
      }
      setFormError(applyServerErrors(error, setError, ['identitas', 'kata_sandi']))
    }
  }

  const disabled = isSubmitting || cooldown > 0
  const buttonLabel = isSubmitting ? 'Memproses…' : cooldown > 0 ? `Coba lagi dalam ${cooldown} detik` : 'Masuk'

  return (
    <section aria-labelledby="login-title">
      <h1 id="login-title" className="text-center text-xl font-semibold">
        Masuk
      </h1>

      {endReason === 'expired' && (
        <p role="status" className="mt-4 rounded bg-amber-50 px-3 py-2 text-sm text-amber-900">
          Sesi Anda berakhir. Silakan masuk kembali.
        </p>
      )}

      <form noValidate onSubmit={handleSubmit(onSubmit)} className="mt-6 space-y-4">
        <TextField
          label="Identitas"
          placeholder="NRP / kode dosen"
          autoComplete="username"
          error={errors.identitas?.message}
          {...register('identitas')}
        />
        <TextField
          label="Kata sandi"
          type="password"
          autoComplete="current-password"
          error={errors.kata_sandi?.message}
          {...register('kata_sandi')}
        />

        <button
          type="submit"
          disabled={disabled}
          className="w-full rounded bg-brand-navy px-4 py-2 font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400"
        >
          {buttonLabel}
        </button>

        {formError && (
          <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-center text-sm text-red-800">
            {formError}
          </p>
        )}
      </form>
    </section>
  )
}