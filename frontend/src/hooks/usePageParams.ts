import { useSearchParams } from 'react-router'

function readPositiveInt(value: string | null, fallback: number, max = Infinity): number {
  const n = Number(value)
  return Number.isInteger(n) && n >= 1 ? Math.min(n, max) : fallback
}

/** `halaman` and `per_halaman` from the query string (FE-08); per_halaman is capped at 100 like the backend. */
export function usePageParams(defaultPerPage = 20) {
  const [searchParams, setSearchParams] = useSearchParams()
  const halaman = readPositiveInt(searchParams.get('halaman'), 1)
  const perHalaman = readPositiveInt(searchParams.get('per_halaman'), defaultPerPage, 100)

  const setPage = (next: number) => {
    const params = new URLSearchParams(searchParams)
    params.set('halaman', String(next))
    setSearchParams(params)
  }

  return { halaman, perHalaman, setPage }
}