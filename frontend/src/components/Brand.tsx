import { Link } from 'react-router'
import logoIcon from '@/assets/logo-2.png'

/** Logo icon + app name for the top-left corner. A link home when `linkHome` is set. */
export function Brand({ linkHome = false }: { linkHome?: boolean }) {
  const content = (
    <>
      <img src={logoIcon} alt="" className="h-8 w-auto" />
      <span className="text-lg font-semibold text-slate-900">MyIF Capstone</span>
    </>
  )

  if (!linkHome) return <span className="flex items-center gap-2">{content}</span>

  return (
    <Link
      to="/"
      className="flex shrink-0 items-center gap-2 rounded focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
    >
      {content}
    </Link>
  )
}