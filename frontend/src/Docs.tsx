import { useEffect, useRef } from 'react'
import SwaggerUIBundle from 'swagger-ui-dist/swagger-ui-bundle.js'
import 'swagger-ui-dist/swagger-ui.css'
import Marca from './Marca'

// Docs mostra a documentação interativa da API (Swagger UI), lida do
// /openapi.yaml que a própria API serve. Fica num arquivo à parte, carregado
// só quando alguém abre /docs, para não pesar o painel.
function Docs() {
  const alvo = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!alvo.current) return
    SwaggerUIBundle({
      url: '/openapi.yaml',
      domNode: alvo.current,
      deepLinking: true,
    })
  }, [])

  return (
    <div className="min-h-screen bg-white text-zinc-900">
      <header className="bg-zinc-950 text-zinc-100">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3">
          <Marca />
          <a href="/" className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm hover:bg-zinc-800">
            Voltar ao painel
          </a>
        </div>
      </header>
      <div ref={alvo} className="mx-auto max-w-6xl" />
    </div>
  )
}

export default Docs
