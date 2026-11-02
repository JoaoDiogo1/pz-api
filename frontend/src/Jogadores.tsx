import { useEffect, useState } from 'react'
import { ErroAPI, buscarJogadores } from './api'
import type { FotoJogadores } from './api'
import { motivoIndisponivel } from './formatar'
import NomeJogador from './NomeJogador'

const INTERVALO_JOGADORES = 15000

// Jogadores mostra quem está online agora, consultando a API a cada 15 s.
function Jogadores() {
  const [foto, setFoto] = useState<FotoJogadores | null>(null)
  const [aviso, setAviso] = useState('')

  useEffect(() => {
    async function atualizar() {
      try {
        setFoto(await buscarJogadores())
        setAviso('')
      } catch (e) {
        setFoto(null)
        if (e instanceof ErroAPI && e.status === 503) {
          setAviso(motivoIndisponivel(e.message))
        } else {
          setAviso('Não foi possível consultar os jogadores.')
        }
      }
    }
    atualizar()
    const id = setInterval(atualizar, INTERVALO_JOGADORES)
    return () => clearInterval(id)
  }, [])

  const nomes = foto?.jogadores ?? []

  return (
    <div className="rounded-xl border border-zinc-800 bg-zinc-900/85 p-5 backdrop-blur-sm" data-jogadores={foto ? nomes.length : ''}>
      <div className="flex items-center justify-between gap-4">
        <p className="text-sm text-zinc-400">Jogadores online</p>
        {foto?.disponivel && (
          <span className="rounded-md bg-emerald-950 px-2 py-0.5 text-xs text-emerald-300">{nomes.length}</span>
        )}
      </div>

      {aviso && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !foto && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}
      {foto && !foto.disponivel && (
        <p className="mt-3 text-sm text-zinc-400">O jogo não está respondendo agora (desligado ou carregando).</p>
      )}
      {foto?.disponivel && nomes.length === 0 && <p className="mt-3 text-sm text-zinc-400">Ninguém online agora.</p>}

      {foto?.disponivel && nomes.length > 0 && (
        <ul className="mt-3 flex flex-wrap gap-2">
          {nomes.map((nome) => (
            <li key={nome} className="flex items-center gap-2 rounded-lg bg-zinc-800 px-3 py-1.5 text-sm">
              <span className="h-2 w-2 shrink-0 rounded-full bg-emerald-400" aria-hidden="true" />
              <NomeJogador nome={nome} />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

export default Jogadores
