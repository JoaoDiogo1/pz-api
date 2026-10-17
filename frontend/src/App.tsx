import { useEffect, useState } from 'react'
import Login from './Login'
import Marca from './Marca'
import Fundo from './Fundo'
import PainelServidor from './PainelServidor'
import Jogadores from './Jogadores'
import Estatisticas from './Estatisticas'
import SaudeMaquina from './SaudeMaquina'
import GastoMes from './GastoMes'
import Eventos from './Eventos'
import Diagnostico from './Diagnostico'
import AntesDeEntrar from './AntesDeEntrar'
import Ranking from './Ranking'
import { quemSouEu, sair } from './api'
import type { Usuario } from './api'

// undefined = ainda verificando a sessão; null = ninguém logado.
type EstadoSessao = Usuario | null | undefined
type Aba = 'geral' | 'diagnostico'

const CHAVE_ABA = 'pz-api:aba-admin'

// A aba escolhida fica lembrada só neste navegador (conveniência; pode falhar).
function lerAba(): Aba {
  try {
    return localStorage.getItem(CHAVE_ABA) === 'diagnostico' ? 'diagnostico' : 'geral'
  } catch {
    return 'geral'
  }
}

function App() {
  const [usuario, setUsuario] = useState<EstadoSessao>(undefined)
  const [erro, setErro] = useState('')
  const [aba, setAba] = useState<Aba>(lerAba)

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

  function escolherAba(nova: Aba) {
    setAba(nova)
    try {
      localStorage.setItem(CHAVE_ABA, nova)
    } catch {
      // sem armazenamento: só não lembra a aba
    }
  }

  const cena = usuario && !usuario.admin ? 'mata' : 'cidade'

  return (
    <main className="min-h-screen bg-zinc-950 text-zinc-100">
      <Fundo cena={cena}>
        {erro && <p className="mx-auto max-w-sm px-4 pt-6 text-center text-sm text-red-300">{erro}</p>}

        {usuario === undefined && (
          <p className="flex min-h-screen items-center justify-center text-zinc-400">Verificando sessão...</p>
        )}

        {usuario === null && <Login aoEntrar={carregarSessao} />}

        {usuario && (
          <div className="mx-auto max-w-5xl px-4 py-6">
            <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-800/80 pb-4">
              <Marca />
              <div className="flex items-center gap-3 text-sm">
                <span className="text-zinc-300">
                  Logado como <strong className="text-zinc-100">{usuario.username}</strong>
                </span>
                {usuario.admin && (
                  <span className="rounded-md bg-violet-950 px-2 py-0.5 text-xs text-violet-300">admin</span>
                )}
                <button
                  onClick={aoSair}
                  className="rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-1.5 hover:bg-zinc-800"
                >
                  Sair
                </button>
              </div>
            </header>

            {usuario.admin && (
              <nav className="mt-4 flex gap-2" aria-label="Abas do admin">
                {(['geral', 'diagnostico'] as const).map((a) => (
                  <button
                    key={a}
                    onClick={() => escolherAba(a)}
                    aria-current={aba === a ? 'page' : undefined}
                    className={`rounded-lg px-4 py-2 text-sm font-medium ${
                      aba === a ? 'bg-violet-600 text-white' : 'border border-zinc-700 bg-zinc-950/60 text-zinc-300 hover:bg-zinc-800'
                    }`}
                  >
                    {a === 'geral' ? 'Visão geral' : 'Diagnóstico'}
                  </button>
                ))}
              </nav>
            )}

            {/* Espaço para a cena aparecer entre o topo e os cartões. */}
            <div aria-hidden="true" className="h-24 md:h-40" />

            {usuario.admin && aba === 'diagnostico' ? (
              <Diagnostico />
            ) : (
              <>
                <PainelServidor admin={usuario.admin} />

                {usuario.admin ? (
                  <div className="mt-4 grid items-start gap-4 md:grid-cols-3">
                    <div className="md:col-span-2">
                      <SaudeMaquina />
                    </div>
                    <GastoMes />
                  </div>
                ) : (
                  <div className="mt-4">
                    <SaudeMaquina />
                  </div>
                )}

                <div className="mt-4 grid items-start gap-4 md:grid-cols-3">
                  <Jogadores />
                  <div className="md:col-span-2">{usuario.admin ? <Eventos /> : <Estatisticas />}</div>
                </div>

                {usuario.admin && (
                  <div className="mt-4">
                    <Estatisticas />
                  </div>
                )}

                <div className="mt-4">
                  <Ranking admin={usuario.admin} />
                </div>

                <div className="mt-4">
                  <AntesDeEntrar />
                </div>
              </>
            )}
          </div>
        )}
      </Fundo>
    </main>
  )
}

export default App
