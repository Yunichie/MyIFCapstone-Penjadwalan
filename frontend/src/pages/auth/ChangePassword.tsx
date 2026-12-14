// TEMPORARY: replaced by the change-password form (RHF + Zod) in the next step.
// Exists only so the wajib_ganti_sandi redirect from the guard can be tested.
export function ChangePassword() {
  return (
    <section aria-labelledby="change-password-title">
      <h1 id="change-password-title" className="text-xl font-semibold">
        Ganti kata sandi
      </h1>
    </section>
  )
}