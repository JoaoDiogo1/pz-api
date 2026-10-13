import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Rotas da API Go. No `npm run dev`, o Vite repassa essas chamadas para a API
// em :8080; assim o navegador fala com uma origem só e o cookie de sessão funciona.
const rotasDaAPI = ['/login', '/logout', '/me', '/status', '/jogadores', '/estatisticas', '/servidor', '/jobs']

export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    // O build vai direto para a pasta que o Go embute no binário.
    outDir: '../internal/web/dist',
    emptyOutDir: true,
  },
  server: {
    proxy: Object.fromEntries(rotasDaAPI.map((rota) => [rota, 'http://localhost:8080'])),
  },
})
