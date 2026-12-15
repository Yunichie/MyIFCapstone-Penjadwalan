import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useNavigate } from 'react-router'
import { zodResolver } from '@hookform/resolvers/zod'
import { changePassword } from '@/api/auth'
import { TextField } from '@/components/TextField'
import { ArrowLeftIcon } from '@/components/icons'
import { applyServerErrors } from '@/lib/form-errors'
import { useSession } from '@/store/session'
import { changePasswordSchema, type ChangePasswordValues } from './schemas'

/**
 * Change-password page (TIM-01), following the "Layar ganti kata sandi" wireframe.
 * Mandatory while wajib_ganti_sandi is true (RequireAuth keeps redirecting here);
 * also reachable voluntarily from the header. No confirmation field (exactly the
 * contract). After 204 the flag is cleared and the user goes home with the same
 * token (the backend does not revoke it).
 *
 * Back arrow (top-left) cancels: voluntary change → back to the home page.
 * Mandatory change → the home page is not reachable yet (RequireAuth sends the
 * user straight back here), so the arrow logs out and returns to the login page.
 */
export function ChangePassword() {
  const mustChange = useSession((s) => s.session?.wajib_ganti_sandi ?? false)
  const clearMustChangePassword = useSession((s) => s.clearMustChangePassword)
  const logout = useSession((s) => s.logout)
  const navigate = useNavigate()
  const [formError, setFormError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<ChangePasswordValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: { kata_sandi_lama: '', kata_sandi_baru: '' },
  })

  const onSubmit = async (values: ChangePasswordValues) => {
    setFormError(null)
    try {
      await changePassword(values)
      clearMustChangePassword()
      await navigate('/', { replace: true })
    } catch (error) {
      setFormError(applyServerErrors(error, setError, ['kata_sandi_lama', 'kata_sandi_baru']))
    }
  }

  const cancel = () => {
    if (mustChange) logout()
    else void navigate('/', { replace: true })
  }

  return (
    <section aria-labelledby="change-password-title">
      <button
        type="button"
        onClick={cancel}
        aria-label={mustChange ? 'Kembali ke halaman masuk' : 'Kembali ke beranda'}
        className="absolute top-4 left-4 flex h-10 w-10 items-center justify-center rounded-full text-slate-700 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
      >
        <ArrowLeftIcon />
      </button>

      <h1 id="change-password-title" className="text-center text-xl font-semibold">
        Ganti kata sandi
      </h1>

      {mustChange && (
        <p role="status" className="mt-4 rounded bg-amber-50 px-3 py-2 text-center text-sm text-amber-900">
          Anda harus mengganti kata sandi sebelum melanjutkan.
        </p>
      )}

      <form noValidate onSubmit={handleSubmit(onSubmit)} className="mt-6 space-y-4">
        <TextField
          label="Kata sandi lama"
          type="password"
          autoComplete="current-password"
          error={errors.kata_sandi_lama?.message}
          {...register('kata_sandi_lama')}
        />
        <TextField
          label="Kata sandi baru"
          type="password"
          autoComplete="new-password"
          hint="Minimal 8 karakter, tidak boleh sama dengan kata sandi lama atau kata sandi awal"
          error={errors.kata_sandi_baru?.message}
          {...register('kata_sandi_baru')}
        />

        <button
          type="submit"
          disabled={isSubmitting}
          className="w-full rounded bg-brand-navy px-4 py-2 font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400"
        >
          {isSubmitting ? 'Memproses…' : 'Simpan'}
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