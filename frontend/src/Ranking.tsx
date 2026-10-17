import { useCallback, useEffect, useState } from 'react'
import { ErroAPI, buscarRanking, listarTemporadas, novaTemporada } from './api'
import type { Ranking as DadosRanking, RespostaRanking, Temporada } from './api'
import Cartao from './Cartao'
import { dataHora, motivoIndisponivel } from './formatar'

// O servidor guarda o ranking por 1 min; consultar a cada 2 min basta.
const INTERVALO_RANKING = 120000

// Ranking mostra quem está sobrevivendo há mais tempo, os especialistas de
// cada habilidade, o mural dos mortos e as temporadas anteriores.
function Ranking({ admin }: { admin: boolean }) {
  const [dados, setDados] = useState<RespostaRanking | null>(null)
  const [temporadas, setTemporadas] = useState<Temporada[]>([])
  const [aviso, setAviso] = useState('')

  const atualizar = useCallback(async () => {
    try {
      setDados(await buscarRanking())
      setAviso('')
    } catch (e) {
      setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Não foi possível montar o ranking.')
    }
    try {
      setTemporadas(await listarTemporadas())
    } catch {
      // sem temporadas: o ranking ainda funciona
    }
  }, [])

  useEffect(() => {
    atualizar()
    const id = setInterval(atualizar, INTERVALO_RANKING)
    return () => clearInterval(id)
  }, [atualizar])

  const titulo = dados?.temporada ? `Ranking · ${dados.temporada.nome}` : 'Ranking'
  const extra = dados?.temporada && <span className="text-xs text-zinc-500">desde {new Date(dados.temporada.inicio).toLocaleDateString('pt-BR', { timeZone: 'UTC' })}</span>
  const anteriores = temporadas.filter((t) => t.fim)

  return (
    <Cartao titulo={titulo} extra={extra}>
      {aviso && !dados && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !dados && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}
      {dados && <Quadro ranking={dados} />}

      {anteriores.length > 0 && (
        <details className="mt-5 rounded-lg bg-zinc-800/50 p-3">
          <summary className="cursor-pointer text-sm font-medium text-zinc-200">Temporadas anteriores ({anteriores.length})</summary>
          <ul className="mt-3 space-y-3">
            {anteriores.map((t) => (
              <TemporadaAnterior key={t.id} temporada={t} />
            ))}
          </ul>
        </details>
      )}

      {admin && <NovaTemporada temAtual={Boolean(dados?.temporada)} aoCriar={atualizar} />}
    </Cartao>
  )
}

function Quadro({ ranking }: { ranking: DadosRanking }) {
  return (
    <div className="mt-3 space-y-5">
      <p className="rounded-lg border border-amber-700/50 bg-amber-950/40 px-4 py-3 text-center font-semibold text-amber-200">
        🪧 Estamos há {ranking.dias_sem_mortes} {ranking.dias_sem_mortes === 1 ? 'dia' : 'dias'} sem mortes
      </p>

      {ranking.jogadores.length === 0 ? (
        <p className="text-sm text-zinc-400">Ninguém entrou nesta temporada ainda.</p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="text-xs text-zinc-500">
              <tr>
                <th className="py-2 pr-2 font-normal">#</th>
                <th className="py-2 pr-2 font-normal">Sobrevivente</th>
                <th className="py-2 pr-2 text-right font-normal">Vida atual</th>
                <th className="py-2 pr-2 text-right font-normal">Maior vida</th>
                <th className="py-2 pr-2 text-right font-normal">Mortes</th>
                <th className="py-2 text-right font-normal" title="Soma dos níveis de habilidade, sem Condição Física e Força">Níveis</th>
              </tr>
            </thead>
            <tbody>
              {ranking.jogadores.map((j, i) => (
                <tr key={j.nome} className="border-t border-zinc-800">
                  <td className="py-2 pr-2 text-zinc-500 tabular-nums">{i + 1}</td>
                  <td className="py-2 pr-2">
                    {j.nome} {!j.vivo && <span title="Morreu e ainda não voltou">🪦</span>}
                  </td>
                  <td className="py-2 pr-2 text-right tabular-nums">{j.vivo ? `${j.horas_vivo}h` : '—'}</td>
                  <td className="py-2 pr-2 text-right tabular-nums">{j.maior_vida}h</td>
                  <td className="py-2 pr-2 text-right tabular-nums">{j.mortes}</td>
                  <td className="py-2 text-right tabular-nums">{j.soma_niveis}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {ranking.especialistas.length > 0 && (
        <div>
          <h3 className="mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">Especialistas</h3>
          <ul className="flex flex-wrap gap-2">
            {ranking.especialistas.map((e) => (
              <li key={e.habilidade} className="rounded-lg bg-zinc-800/80 px-3 py-1.5 text-sm">
                <span className="text-zinc-400">{e.rotulo}</span> <strong>{e.nivel}</strong> · {e.jogadores.join(', ')}
              </li>
            ))}
          </ul>
        </div>
      )}

      {ranking.mortes.length > 0 && (
        <div>
          <h3 className="mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">Mural dos mortos</h3>
          <ul className="space-y-1 text-sm">
            {ranking.mortes.map((m) => (
              <li key={m.jogador + m.quando} className="text-zinc-300">
                🪦 <strong>{m.jogador}</strong> morreu depois de {m.horas}h <span className="text-zinc-500">({dataHora(m.quando)})</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}

function TemporadaAnterior({ temporada }: { temporada: Temporada }) {
  const foto = temporada.foto
  const campeao = foto?.jogadores.reduce<typeof foto.jogadores[number] | null>((m, j) => (!m || j.maior_vida > m.maior_vida ? j : m), null)
  const dia = (iso: string) => new Date(iso).toLocaleDateString('pt-BR', { timeZone: 'UTC' })
  return (
    <li className="text-sm">
      <p className="font-medium">{temporada.nome}</p>
      <p className="text-xs text-zinc-500">
        {dia(temporada.inicio)} a {temporada.fim ? dia(temporada.fim) : 'hoje'}
        {foto && ` · ${foto.jogadores.length} sobreviventes · ${foto.jogadores.reduce((s, j) => s + j.mortes, 0)} mortes`}
      </p>
      {campeao && (
        <p className="mt-1 text-zinc-300">
          🏆 Maior sobrevivência: <strong>{campeao.nome}</strong> ({campeao.maior_vida}h)
        </p>
      )}
    </li>
  )
}

// NovaTemporada (só admin): encerra a atual guardando o ranking final.
function NovaTemporada({ temAtual, aoCriar }: { temAtual: boolean; aoCriar: () => void }) {
  const [nome, setNome] = useState('')
  const [inicio, setInicio] = useState('')
  const [estado, setEstado] = useState<'parado' | 'enviando'>('parado')
  const [mensagem, setMensagem] = useState('')

  async function enviar(e: React.FormEvent) {
    e.preventDefault()
    if (temAtual && !window.confirm('Encerrar a temporada atual? O ranking dela fica guardado em "Temporadas anteriores" e o novo começa do zero.')) return
    setEstado('enviando')
    setMensagem('')
    try {
      await novaTemporada(nome.trim(), inicio)
      setNome('')
      setInicio('')
      setMensagem('Temporada aberta.')
      aoCriar()
    } catch (erro) {
      setMensagem(erro instanceof ErroAPI ? motivoIndisponivel(erro.message) : 'Não foi possível abrir a temporada.')
    } finally {
      setEstado('parado')
    }
  }

  return (
    <details className="mt-5 rounded-lg border border-violet-900/60 bg-violet-950/20 p-3">
      <summary className="cursor-pointer text-sm font-medium text-violet-200">{temAtual ? 'Encerrar temporada e abrir outra' : 'Abrir a primeira temporada'} (admin)</summary>
      <form onSubmit={enviar} className="mt-3 grid gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end">
        <label className="text-xs text-zinc-400">
          Nome
          <input value={nome} onChange={(e) => setNome(e.target.value)} maxLength={60} required placeholder="Temporada 1 · mundo do Draxter" className="mt-1 block w-full rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-2 text-sm text-zinc-100" />
        </label>
        <label className="text-xs text-zinc-400">
          Começou em (opcional)
          <input type="date" value={inicio} onChange={(e) => setInicio(e.target.value)} className="mt-1 block rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-2 text-sm text-zinc-100" />
        </label>
        <button type="submit" disabled={estado === 'enviando' || !nome.trim()} className="rounded-lg bg-violet-600 px-4 py-2 text-sm font-medium text-white hover:bg-violet-500 disabled:opacity-50">
          {estado === 'enviando' ? 'Abrindo...' : 'Abrir temporada'}
        </button>
      </form>
      <p className="mt-2 text-xs text-zinc-500">Sem data, começa agora. O ranking só conta o que aconteceu a partir do início.</p>
      {mensagem && <p className="mt-2 text-sm text-zinc-300">{mensagem}</p>}
    </details>
  )
}

export default Ranking
