// Form schemas aligned with backend validation (FE-09). Messages use the
// backend's detail wording (e.g. "wajib diisi"), capitalized like server
// detail shown by applyServerErrors, so client and server errors look the same.
//
// - login: internal/auth/service.go Login (identitas is trimmed; both required)
// - change password: internal/auth/password.go ValidateNewPassword
//   (Go len() counts bytes, so 8–72 is checked in UTF-8 bytes).
// "Not equal to the initial password" can only be checked by the server (422).
import { z } from 'zod'

const REQUIRED = 'Wajib diisi'

function byteLength(value: string): number {
  return new TextEncoder().encode(value).length
}

export const loginSchema = z.object({
  identitas: z.string().trim().min(1, REQUIRED),
  kata_sandi: z.string().min(1, REQUIRED),
})

export type LoginValues = z.infer<typeof loginSchema>

export const changePasswordSchema = z
  .object({
    kata_sandi_lama: z.string().min(1, REQUIRED),
    kata_sandi_baru: z.string().superRefine((value, ctx) => {
      if (value === '') {
        ctx.addIssue({ code: 'custom', message: REQUIRED })
      } else if (byteLength(value) < 8) {
        ctx.addIssue({ code: 'custom', message: 'Minimal 8 karakter' })
      } else if (byteLength(value) > 72) {
        ctx.addIssue({ code: 'custom', message: 'Maksimal 72 byte' })
      }
    }),
  })
  .refine((v) => v.kata_sandi_baru !== v.kata_sandi_lama, {
    path: ['kata_sandi_baru'],
    message: 'Tidak boleh sama dengan kata sandi lama atau kata sandi awal',
  })

export type ChangePasswordValues = z.infer<typeof changePasswordSchema>