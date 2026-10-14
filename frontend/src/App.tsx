import { useEffect, useState } from 'react'
import Login from './Login'
import Marca from './Marca'
import PainelServidor from './PainelServidor'
import Jogadores from './Jogadores'
import Estatisticas from './Estatisticas'
import { quemSouEu, sair } from './api'
import type { Usuario } from './api'

// undefined = ainda verificando a sessão; null = ninguém logado.
type EstadoSessao = Usuario | null | undefined

function App() {
  const [usuario, setUsuario] = useState<EstadoSessao>(undefined)
  const [erro, setErro] = useState('')

  async function carregarSessao() {
    setErro('')
    try {
      setUsuario(await quemSouEu())
    } catch {
      setUsuario(null)
      setErro('Não foi possível falar com a API.')
    }
  }

  useEffect(() => {
    carregarSessao()
  }, [])

  async function aoSair() {
    try {
      await sair()
    } finally {
      setUsuario(null)
    }
  }

  return (
    <main className="min-h-screen bg-zinc-950 text-zinc-100">
      {erro && (
        <p className="mx-auto max-w-sm px-4 pt-6 text-center text-sm text-red-300">{erro}</p>
      )}

      {usuario === undefined && (
        <p className="flex min-h-screen items-center justify-center text-zinc-400">Verificando sessão...</p>
      )}

      {usuario === null && <Login aoEntrar={carregarSessao} />}

      {usuario && (
        <div className="mx-auto max-w-4xl px-4 py-6">
          <header className="flex items-center justify-between gap-4 border-b border-zinc-800 pb-4">
            <Marca />
            <div className="flex items-center gap-3 text-sm">
              <span className="text-zinc-400">
                Logado como <strong className="text-zinc-100">{usuario.username}</strong>
              </span>
              {usuario.admin && (
                <span className="rounded-md bg-violet-950 px-2 py-0.5 text-xs text-violet-300">admin</span>
              )}
              <button
                onClick={aoSair}
                className="rounded-lg border border-zinc-700 px-3 py-1.5 hover:bg-zinc-800"
              >
                Sair
              </button>
            </div>
          </header>

          <PainelServidor admin={usuario.admin} />

          <div className="mt-4 grid items-start gap-4 md:grid-cols-3">
            <Jogadores />
            <div className="md:col-span-2">
              <Estatisticas />
            </div>
          </div>
        </div>
      )}
    </main>
  )
}

export default App
