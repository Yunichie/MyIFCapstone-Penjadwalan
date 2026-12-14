/**
 * Reads the JWT `sub` claim (identity) only as a LABEL for the header
 * (decision 2.4). The signature is not verified; never use this for any
 * decision. Role for menus and guards comes from the login response.
 */
export function getSubjectFromToken(token: string): string | null {
  const payload = token.split('.')[1]
  if (!payload) return null
  try {
    const base64 = payload.replace(/-/g, '+').replace(/_/g, '/')
    const json = atob(base64.padEnd(Math.ceil(base64.length / 4) * 4, '='))
    const claims: unknown = JSON.parse(json)
    const sub = (claims as { sub?: unknown } | null)?.sub
    return typeof sub === 'string' ? sub : null
  } catch {
    return null
  }
}