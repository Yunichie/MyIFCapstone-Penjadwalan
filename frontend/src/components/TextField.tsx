import { useId, useState, type ComponentPropsWithRef } from 'react'
import { EyeIcon, EyeOffIcon } from './icons'

interface TextFieldProps extends Omit<ComponentPropsWithRef<'input'>, 'id' | 'className'> {
  label: string
  /** Validation message (client-side Zod or server 422 detail). */
  error?: string
  /** Helper text shown under the input. */
  hint?: string
}

/**
 * Labelled input (FE-10): the label is tied to the input, and the hint and
 * error are announced through aria-describedby. Works with react-hook-form's
 * register() because the ref is passed through (React 19 ref as a prop).
 * A password input gets a show/hide button.
 */
export function TextField({ label, error, hint, type, ...inputProps }: TextFieldProps) {
  const id = useId()
  const hintId = `${id}-hint`
  const errorId = `${id}-error`
  const describedBy = [hint ? hintId : null, error ? errorId : null].filter(Boolean).join(' ') || undefined
  const isPassword = type === 'password'
  const [revealed, setRevealed] = useState(false)

  return (
    <div className="space-y-1">
      <label htmlFor={id} className="block text-sm font-medium text-slate-800">
        {label}
      </label>
      <div className="relative">
        <input
          {...inputProps}
          id={id}
          type={isPassword && revealed ? 'text' : type}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy}
          className={[
            'block w-full rounded border bg-white px-3 py-2 text-slate-900 placeholder:text-slate-500',
            'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue',
            error ? 'border-red-600' : 'border-slate-400',
            isPassword ? 'pr-11' : '',
          ].join(' ')}
        />
        {isPassword && (
          <button
            type="button"
            onClick={() => setRevealed((v) => !v)}
            aria-label={revealed ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
            aria-pressed={revealed}
            className="absolute inset-y-0 right-0 flex w-10 items-center justify-center rounded-r text-slate-600 hover:text-slate-900 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand-blue"
          >
            {revealed ? <EyeOffIcon /> : <EyeIcon />}
          </button>
        )}
      </div>
      {hint && (
        <p id={hintId} className="text-xs text-slate-600">
          {hint}
        </p>
      )}
      {error && (
        <p id={errorId} className="text-sm text-red-700">
          {error}
        </p>
      )}
    </div>
  )
}