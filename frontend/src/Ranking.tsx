import { useCallback, useEffect, useState } from 'react'
import { ErroAPI, buscarRanking, listarTemporadas, novaTemporada } from './api'
import type { JogadorRanking, Ranking as DadosRanking, RespostaRanking, Temporada } from './api'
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
      {dados && <Quadro ranking={dados} eu={dados.eu} />}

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

function Quadro({ ranking, eu }: { ranking: DadosRanking; eu?: string }) {
  const meu = ranking.jogadores.find((j) => j.nome === eu)
  return (
    <div className="mt-3 space-y-5">
      {meu ? (
        <MeuProgresso jogador={meu} posicao={ranking.jogadores.indexOf(meu) + 1} total={ranking.jogadores.length} />
      ) : (
        <p className="rounded-lg bg-zinc-800/60 px-4 py-3 text-sm text-zinc-400">
          Seu progresso aparece aqui quando você entrar no mundo com o mesmo nome do painel (maiúsculas não importam).
        </p>
      )}

      <div className="grid gap-3 sm:grid-cols-2">
        <p className="rounded-lg border border-amber-700/50 bg-amber-950/40 px-4 py-3 text-center font-semibold text-amber-200">
          🪧 Estamos há {ranking.dias_sem_mortes} {ranking.dias_sem_mortes === 1 ? 'dia' : 'dias'} sem mortes
        </p>
        <p className="rounded-lg border border-emerald-700/50 bg-emerald-950/30 px-4 py-3 text-center text-sm text-emerald-200">
          {ranking.destaque_semana ? (
            <>
              ⭐ Destaque da semana: <strong>{ranking.destaque_semana.jogadores.join(', ')}</strong> (+{ranking.destaque_semana.niveis} {ranking.destaque_semana.niveis === 1 ? 'nível' : 'níveis'})
            </>
          ) : (
            'Ninguém subiu de nível nos últimos 7 dias. Que tal ser o primeiro?'
          )}
        </p>
      </div>

      {ranking.jogadores.length === 0 ? (
        <p className="text-sm text-zinc-400">Ninguém entrou nesta temporada ainda.</p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="text-xs text-zinc-500">
              <tr>
                <th className="py-2 pr-2 font-normal">#</th>
                <th className="py-2 pr-2 font-normal">Sobrevivente</th>
                <th className="py-2 pr-2 text-right font-normal">Pontos</th>
                <th className="py-2 pr-2 text-right font-normal">Vida atual</th>
                <th className="py-2 pr-2 text-right font-normal">Maior vida</th>
                <th className="py-2 pr-2 text-right font-normal">Mortes</th>
                <th className="py-2 text-right font-normal">Conquistas</th>
              </tr>
            </thead>
            <tbody>
              {ranking.jogadores.map((j, i) => (
                <tr key={j.nome} className={`border-t border-zinc-800 ${j.nome === eu ? 'bg-violet-950/30' : ''}`}>
                  <td className="py-2 pr-2 text-zinc-500 tabular-nums">{medalha(i)}</td>
                  <td className="py-2 pr-2">
                    <span title={`Patente ${j.patente.nivel}: ${j.patente.nome}`}>{j.patente.icone}</span> {j.nome} {!j.vivo && <span title="Morreu e ainda não voltou">🪦</span>}
                    <span className="block text-xs text-zinc-500">{j.patente.nome}</span>
                  </td>
                  <td className="py-2 pr-2 text-right font-semibold tabular-nums" title={j.conta.map((p) => `${p.rotulo}: ${p.pontos > 0 ? '+' : ''}${p.pontos}`).join('\n')}>
                    {j.pontos}
                  </td>
                  <td className="py-2 pr-2 text-right tabular-nums">{j.vivo ? `${j.horas_vivo}h` : '—'}</td>
                  <td className="py-2 pr-2 text-right tabular-nums">{j.maior_vida}h</td>
                  <td className="py-2 pr-2 text-right tabular-nums">{j.mortes}</td>
                  <td className="py-2 text-right tabular-nums">
                    {j.total_conquistas}/{j.conquistas.length}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <p className="mt-1 text-xs text-zinc-500">Passe o mouse nos pontos para ver a conta.</p>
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

      <ComoFunciona ranking={ranking} />
    </div>
  )
}

function medalha(i: number): string {
  return ['🥇', '🥈', '🥉'][i] ?? String(i + 1)
}

// MeuProgresso: a patente do usuário logado, o que falta para a próxima e as medalhas.
function MeuProgresso({ jogador, posicao, total }: { jogador: JogadorRanking; posicao: number; total: number }) {
  const prox = jogador.proxima
  const meta = prox?.requisitos?.[0]
  const fracao = meta ? Math.min(1, jogador.pontos / (meta.precisa || 1)) : 1
  return (
    <div className="rounded-xl border border-violet-800/60 bg-violet-950/30 p-4">
      <div className="flex flex-wrap items-center gap-4">
        <span className="text-4xl" aria-hidden="true">
          {jogador.patente.icone}
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-xs text-violet-300">Seu progresso · {posicao}º de {total}</p>
          <p className="text-lg font-semibold">
            {jogador.patente.nome} <span className="text-sm font-normal text-zinc-400">· patente {jogador.patente.nivel}</span>
          </p>
          <p className="text-sm text-zinc-300">
            <strong className="tabular-nums">{jogador.pontos}</strong> pontos
            {jogador.niveis_semana > 0 && <span className="text-emerald-300"> · +{jogador.niveis_semana} {jogador.niveis_semana === 1 ? 'nível' : 'níveis'} nesta semana</span>}
          </p>
        </div>
      </div>

      {prox ? (
        <div className="mt-4">
          <div className="flex items-baseline justify-between text-xs text-zinc-400">
            <span>
              Próxima: {prox.icone} <strong className="text-zinc-200">{prox.nome}</strong>
            </span>
            {meta && <span className="tabular-nums">{Math.min(jogador.pontos, meta.precisa)} / {meta.precisa} pontos</span>}
          </div>
          <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-zinc-800" role="meter" aria-label="Pontos para a próxima patente" aria-valuenow={Math.round(fracao * 100)} aria-valuemin={0} aria-valuemax={100}>
            <div className="h-full rounded-full bg-violet-500" style={{ width: `${Math.round(fracao * 100)}%` }} />
          </div>
          <ul className="mt-3 space-y-1 text-sm">
            {prox.requisitos?.map((r) => (
              <li key={r.texto} className={r.feito ? 'text-emerald-300' : 'text-zinc-300'}>
                {r.feito ? '✅' : '⬜'} {r.texto}
                {!r.feito && <span className="text-zinc-500"> (falta {r.precisa - r.atual})</span>}
              </li>
            ))}
          </ul>
        </div>
      ) : (
        <p className="mt-3 text-sm text-amber-200">Você chegou à patente máxima. Agora é defender o trono!</p>
      )}

      <h3 className="mt-4 mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">
        Conquistas ({jogador.total_conquistas}/{jogador.conquistas.length})
      </h3>
      <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
        {jogador.conquistas.map((c) => (
          <li
            key={c.id}
            title={c.descricao}
            className={`rounded-lg px-2 py-1.5 text-xs ${c.obtida ? 'bg-zinc-800 text-zinc-100' : 'bg-zinc-900/60 text-zinc-500 grayscale'}`}
          >
            <span aria-hidden="true">{c.icone}</span> {c.nome}
            {!c.obtida && <span className="block text-[11px] text-zinc-500">{c.descricao}</span>}
          </li>
        ))}
      </ul>
    </div>
  )
}

function ComoFunciona({ ranking }: { ranking: DadosRanking }) {
  return (
    <details className="rounded-lg bg-zinc-800/50 p-3">
      <summary className="cursor-pointer text-sm font-medium text-zinc-200">Como funciona a pontuação e as patentes</summary>
      <div className="mt-3 grid gap-4 md:grid-cols-2">
        <div>
          <h4 className="mb-1 text-xs font-semibold text-zinc-400 uppercase">Pontos</h4>
          <ul className="space-y-1 text-sm text-zinc-300">
            {ranking.regras.map((r) => (
              <li key={r}>• {r}</li>
            ))}
          </ul>
        </div>
        <div>
          <h4 className="mb-1 text-xs font-semibold text-zinc-400 uppercase">Patentes</h4>
          <ol className="space-y-1.5 text-sm">
            {ranking.patentes.map((p) => (
              <li key={p.nivel}>
                {p.icone} <strong>{p.nome}</strong>
                <span className="block text-xs text-zinc-500">{p.requisitos?.length ? p.requisitos.map((r) => r.texto).join(' + ') : 'onde todo mundo começa'}</span>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </details>
  )
}

function TemporadaAnterior({ temporada }: { temporada: Temporada }) {
  const foto = temporada.foto
  const campeao = foto?.jogadores.reduce<typeof foto.jogadores[number] | null>((m, j) => (!m || (j.pontos ?? 0) > (m.pontos ?? 0) ? j : m), null)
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
          🏆 Campeão: <strong>{campeao.nome}</strong> ({campeao.pontos ?? 0} pontos, maior vida {campeao.maior_vida}h)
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
