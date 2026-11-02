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
import DadosRanking from './ranking/DadosRanking'
import Classificacao from './ranking/Classificacao'
import Fichas from './ranking/Fichas'
import Condecoracoes from './ranking/Condecoracoes'
import Medalhas from './ranking/Medalhas'
import { ComoFunciona, Especialistas, FaixaDestaques, HallDaFama, LinhaDoTempo, Recordes } from './ranking/Telas'
import { Condecorar, Personalizar, Temporadas } from './ranking/Admin'
import { quemSouEu, sair } from './api'
import type { Usuario } from './api'

// undefined = ainda verificando a sessão; null = ninguém logado.
type EstadoSessao = Usuario | null | undefined

// Seções do painel, na ordem do menu, em grupos. As do grupo Admin só
// aparecem para o admin. Cada assunto tem a sua tela, curta, sem rolar muito.
const SECOES = [
  { id: 'servidor', nome: 'Servidor', icone: '🖥️', grupo: 'Servidor' },
  { id: 'tempo', nome: 'Tempo jogado', icone: '⏱️', grupo: 'Servidor' },
  { id: 'mundo', nome: 'Antes de entrar', icone: '🗺️', grupo: 'Servidor' },
  { id: 'classificacao', nome: 'Classificação', icone: '🏆', grupo: 'Ranking' },
  { id: 'fichas', nome: 'Fichas', icone: '📜', grupo: 'Ranking' },
  { id: 'condecoracoes', nome: 'Condecorações', icone: '🎖️', grupo: 'Ranking' },
  { id: 'medalhas', nome: 'Medalhas', icone: '🏅', grupo: 'Ranking' },
  { id: 'especialistas', nome: 'Especialistas', icone: '🎓', grupo: 'Ranking' },
  { id: 'recordes', nome: 'Recordes', icone: '📈', grupo: 'Ranking' },
  { id: 'linha', nome: 'Linha do tempo', icone: '📰', grupo: 'Ranking' },
  { id: 'hall', nome: 'Hall da fama', icone: '🏛️', grupo: 'Ranking' },
  { id: 'como', nome: 'Como funciona', icone: '❓', grupo: 'Ranking' },
  { id: 'condecorar', nome: 'Condecorar', icone: '🎖️', grupo: 'Admin' },
  { id: 'personalizar', nome: 'Personalizar', icone: '🎨', grupo: 'Admin' },
  { id: 'temporadas', nome: 'Temporadas', icone: '📅', grupo: 'Admin' },
  { id: 'historico', nome: 'Histórico', icone: '📜', grupo: 'Admin' },
  { id: 'diagnostico', nome: 'Diagnóstico', icone: '🔧', grupo: 'Admin' },
] as const
type Secao = (typeof SECOES)[number]['id']
const GRUPOS = ['Servidor', 'Ranking', 'Admin'] as const

// Endereços antigos continuam funcionando (#ranking era uma tela só).
const APELIDOS: Record<string, Secao> = { ranking: 'classificacao' }

// A seção fica no endereço (#fichas): sobrevive ao recarregar e dá para mandar o link.
function secaoDoEndereco(): Secao {
  const id = window.location.hash.replace('#', '')
  if (APELIDOS[id]) return APELIDOS[id]
  return SECOES.some((s) => s.id === id) ? (id as Secao) : 'servidor'
}

function App() {
  const [usuario, setUsuario] = useState<EstadoSessao>(undefined)
  const [erro, setErro] = useState('')
  const [secao, setSecao] = useState<Secao>(secaoDoEndereco)

  useEffect(() => {
    const aoMudar = () => setSecao(secaoDoEndereco())
    window.addEventListener('hashchange', aoMudar)
    return () => window.removeEventListener('hashchange', aoMudar)
  }, [])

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

  function escolherSecao(nova: Secao) {
    setSecao(nova)
    window.history.replaceState(null, '', '#' + nova)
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
          <DadosRanking>
          <div className="mx-auto max-w-6xl px-4 py-6">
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

            {/* Espaço para a cena aparecer entre o topo e o conteúdo. */}
            <div aria-hidden="true" className="h-16 md:h-28" />

            <div className="md:grid md:grid-cols-[14rem_1fr] md:items-start md:gap-6">
              <Menu admin={usuario.admin} atual={secaoVisivel(secao, usuario.admin)} aoEscolher={escolherSecao} />
              <div className="mt-4 min-w-0 md:mt-0">
                <FaixaDestaques />
                <Conteudo secao={secaoVisivel(secao, usuario.admin)} admin={usuario.admin} />
              </div>
            </div>
          </div>
          </DadosRanking>
        )}
      </Fundo>
    </main>
  )
}

// Um amigo que abrir um link de seção do admin cai em Servidor.
function secaoVisivel(secao: Secao, admin: boolean): Secao {
  return SECOES.find((s) => s.id === secao)?.grupo === 'Admin' && !admin ? 'servidor' : secao
}

// Menu: barra lateral em grupos no computador; no celular, uma faixa que rola
// de lado, com o nome de cada grupo antes dos botões dele.
function Menu({ admin, atual, aoEscolher }: { admin: boolean; atual: Secao; aoEscolher: (s: Secao) => void }) {
  return (
    <nav aria-label="Seções do painel" className="md:sticky md:top-4">
      <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 md:mx-0 md:block md:overflow-visible md:rounded-xl md:border md:border-zinc-800 md:bg-zinc-900/85 md:p-2 md:backdrop-blur-sm">
        {GRUPOS.filter((g) => admin || g !== 'Admin').map((g) => (
          <div key={g} className="flex shrink-0 items-center gap-2 md:block">
            <p className="shrink-0 text-[10px] font-bold tracking-widest text-zinc-500 uppercase md:mx-3 md:mt-3 md:mb-1.5 md:first:mt-1">{g}</p>
            <ul className="flex gap-2 md:flex-col md:gap-0.5">
              {SECOES.filter((s) => s.grupo === g).map((s) => (
                <li key={s.id} className="shrink-0">
                  <button
                    onClick={() => aoEscolher(s.id)}
                    aria-current={atual === s.id ? 'page' : undefined}
                    className={`flex w-full items-center gap-2 rounded-lg px-3 py-1.5 text-left text-sm font-medium whitespace-nowrap ${
                      atual === s.id ? 'bg-violet-600 text-white' : 'border border-zinc-700 bg-zinc-950/60 text-zinc-300 hover:bg-zinc-800 md:border-transparent md:bg-transparent'
                    }`}
                  >
                    <span aria-hidden="true">{s.icone}</span>
                    {s.nome}
                    {s.grupo === 'Admin' && <span className="ml-auto hidden rounded bg-violet-950 px-1.5 text-[10px] text-violet-300 md:inline">admin</span>}
                  </button>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </nav>
  )
}

function Conteudo({ secao, admin }: { secao: Secao; admin: boolean }) {
  switch (secao) {
    case 'classificacao':
      return <Classificacao />
    case 'fichas':
      return <Fichas />
    case 'condecoracoes':
      return <Condecoracoes />
    case 'medalhas':
      return <Medalhas />
    case 'especialistas':
      return <Especialistas />
    case 'recordes':
      return <Recordes />
    case 'linha':
      return <LinhaDoTempo />
    case 'hall':
      return <HallDaFama />
    case 'como':
      return <ComoFunciona />
    case 'condecorar':
      return <Condecorar />
    case 'personalizar':
      return <Personalizar />
    case 'temporadas':
      return <Temporadas />
    case 'tempo':
      return <Estatisticas />
    case 'mundo':
      return <AntesDeEntrar />
    case 'historico':
      return <Eventos />
    case 'diagnostico':
      return <Diagnostico />
    default:
      return (
        <div className="space-y-4">
          <PainelServidor admin={admin} />
          {admin ? (
            <div className="grid items-start gap-4 lg:grid-cols-3">
              <div className="lg:col-span-2">
                <SaudeMaquina />
              </div>
              <GastoMes />
            </div>
          ) : (
            <SaudeMaquina />
          )}
          <Jogadores />
        </div>
      )
  }
}

export default App
