import { Suspense, lazy } from 'react'
import App from './App'

// /docs abre a documentação da API. O lazy faz o Vite separar o Swagger UI
// (mais de 1 MB) num arquivo próprio, baixado só por quem abrir essa página.
const Docs = lazy(() => import('./Docs'))

// Raiz escolhe o que mostrar pelo endereço: a documentação ou o painel.
function Raiz() {
  if (window.location.pathname === '/docs') {
    return (
      <Suspense fallback={<p className="p-6 text-zinc-500">Carregando documentação...</p>}>
        <Docs />
      </Suspense>
    )
  }
  return <App />
}

export default Raiz
