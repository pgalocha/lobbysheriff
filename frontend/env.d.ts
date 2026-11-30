/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Pasta dos JSON dentro do site: "data" (reais, gerados pelo export) ou "mock". */
  readonly VITE_DATA_DIR?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
