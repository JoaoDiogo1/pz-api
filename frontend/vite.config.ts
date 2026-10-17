import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Rotas da API Go. No `npm run dev`, o Vite repassa essas chamadas para a API
// em :8080; assim o navegador fala com uma origem só e o cookie de sessão funciona.
const rotasDaAPI = ['/login', '/logout', '/me', '/status', '/jogadores', '/estatisticas', '/maquina', '/mundo', '/ranking', '/temporadas', '/servidor', '/jobs', '/admin', '/openapi.yaml']

export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    // O build vai direto para a pasta que o Go embute no binário.
    outDir: '../internal/web/dist',
    emptyOutDir: true,
    // O Swagger UI (só em /docs, num arquivo à parte) passa de 1 MB; o aviso padrão é 500 kB.
    chunkSizeWarningLimit: 2000,
  },
  server: {
    proxy: Object.fromEntries(rotasDaAPI.map((rota) => [rota, 'http://localhost:8080'])),
  },
})
