import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

// O GitHub Pages serve o site em https://<utilizador>.github.io/lobbysheriff/,
// por isso todos os caminhos partem de /lobbysheriff/. BASE_PATH permite outro
// prefixo (ex.: "/" num domínio próprio).
export default defineConfig({
  base: process.env.BASE_PATH ?? '/lobbysheriff/',
  plugins: [vue()],
  test: {
    environment: 'jsdom',
  },
})
