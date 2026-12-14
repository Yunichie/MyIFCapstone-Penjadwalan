/// <reference types="vite/client" />

interface ImportMetaEnv {
  /**
   * Absolute backend URL for production builds (e.g. http://77.216.195.90:8111).
   * Leave empty in development so the client uses the relative /api/v1 path
   * and requests go through the Vite proxy.
   */
  readonly VITE_API_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}