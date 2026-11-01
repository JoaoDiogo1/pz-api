import { useCallback, useEffect, useState } from 'react'
import { ErroAPI, buscarRanking, listarTemporadas, novaHonra, novaTemporada } from './api'
import type { Conquista, JogadorRanking, Ranking as DadosRanking, RespostaRanking, Temporada, Trilha } from './api'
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

      {admin && dados && <DarHonra jogadores={dados.jogadores.map((j) => j.nome)} aoDar={atualizar} />}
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

      {ranking.desafio && <DesafioDaSemana ranking={ranking} meu={meu} />}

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
                <th className="py-2 pr-2 text-right font-normal">Medalhas</th>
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
                  <td className="py-2 pr-2 text-right" title={resumoMedalhas(j)}>
                    {iconesMedalhas(j) || <span className="text-zinc-600">—</span>}
                  </td>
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

      {ranking.jogadores.length > 0 && <Fichas ranking={ranking} eu={eu} />}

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
                🪦 <strong>{m.jogador}</strong> morreu{m.cidade && ` em ${m.cidade}`} depois de {m.horas}h <span className="text-zinc-500">({dataHora(m.quando)})</span>
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="grid gap-4 lg:grid-cols-2">
        {(ranking.recordes?.length ?? 0) > 0 && <Recordes ranking={ranking} />}
        {(ranking.linha_do_tempo?.length ?? 0) > 0 && <LinhaDoTempo ranking={ranking} />}
      </div>

      {(ranking.hall_da_fama?.length ?? 0) > 0 && <HallDaFama ranking={ranking} />}

      <ComoFunciona ranking={ranking} />
    </div>
  )
}

// Cores dos níveis das trilhas: bronze, prata, ouro e diamante.
const corNivel = ['text-zinc-600', 'text-amber-600', 'text-zinc-200', 'text-yellow-300', 'text-cyan-300']
const fundoNivel = ['bg-zinc-900/60', 'bg-amber-950/50', 'bg-zinc-700/40', 'bg-yellow-950/50', 'bg-cyan-950/50']
const barraProximo = ['bg-amber-600', 'bg-zinc-300', 'bg-yellow-400', 'bg-cyan-300', 'bg-cyan-300']
const simboloNivel = ['', '🥉', '🥈', '🥇', '💎']
const nomeNivel = ['Bronze', 'Prata', 'Ouro', 'Diamante']

// iconesMedalhas: as 4 melhores trilhas do jogador, para a tabela.
function iconesMedalhas(j: JogadorRanking): string {
  const melhores = [...(j.trilhas ?? [])].filter((t) => t.nivel > 0).sort((a, b) => b.nivel - a.nivel)
  return melhores
    .slice(0, 4)
    .map((t) => t.icone)
    .join('')
}

function resumoMedalhas(j: JogadorRanking): string {
  const trilhas = (j.trilhas ?? []).filter((t) => t.nivel > 0).map((t) => `${t.nome}: ${t.nome_nivel}`)
  const especiais = (j.especiais ?? []).filter((c) => c.obtida).map((c) => c.nome)
  const honras = (j.honras ?? []).map((h) => `Honra: ${h.motivo}`)
  return [...trilhas, ...especiais, ...honras].join('\n') || 'Nenhuma medalha ainda'
}

function raridade(r?: number): string {
  if (!r) return ''
  return r >= 100 ? 'todos têm' : `${r}% têm`
}

// DesafioDaSemana: a meta que vale pontos extras, com o progresso de quem está logado.
function DesafioDaSemana({ ranking, meu }: { ranking: DadosRanking; meu?: JogadorRanking }) {
  const d = ranking.desafio!
  const [agora] = useState(() => Date.now())
  const dias = Math.max(0, Math.ceil((new Date(d.fim).getTime() - agora) / 86400000))
  const progresso = meu?.desafio
  const cumpriram = ranking.jogadores.filter((j) => j.desafio?.feito).map((j) => j.nome)
  return (
    <div className="rounded-xl border border-sky-800/60 bg-sky-950/30 p-4">
      <div className="flex flex-wrap items-start gap-3">
        <span className="text-3xl" aria-hidden="true">
          {d.icone}
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-xs text-sky-300">
            Desafio da semana · +{d.pontos} pontos · {dias === 0 ? 'termina hoje' : `termina em ${dias} ${dias === 1 ? 'dia' : 'dias'}`}
          </p>
          <p className="font-semibold">{d.titulo}</p>
          <p className="text-sm text-zinc-300">{d.descricao}</p>
        </div>
      </div>
      {progresso && (
        <div className="mt-3">
          <div className="flex justify-between text-xs text-zinc-400">
            <span>{progresso.feito ? '✅ Você cumpriu!' : 'Seu progresso'}</span>
            <span className="tabular-nums">
              {Math.min(progresso.atual, progresso.meta)} / {progresso.meta} {d.unidade}
            </span>
          </div>
          <div className="mt-1 h-2 overflow-hidden rounded-full bg-zinc-800">
            <div className={`h-full rounded-full ${progresso.feito ? 'bg-emerald-400' : 'bg-sky-400'}`} style={{ width: `${Math.round(Math.min(1, progresso.atual / (progresso.meta || 1)) * 100)}%` }} />
          </div>
        </div>
      )}
      {cumpriram.length > 0 && <p className="mt-2 text-xs text-emerald-300">Já cumpriram: {cumpriram.join(', ')}</p>}
    </div>
  )
}

// Fichas: medalhas, honras e histórico de vidas de qualquer jogador (começa no seu).
function Fichas({ ranking, eu }: { ranking: DadosRanking; eu?: string }) {
  const [nome, setNome] = useState(eu ?? '')
  const jogador = ranking.jogadores.find((j) => j.nome === nome) ?? ranking.jogadores[0]
  if (!jogador) return null
  return (
    <div className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-xs font-semibold tracking-wide text-zinc-400 uppercase">📜 Ficha do sobrevivente</h3>
        <select value={jogador.nome} onChange={(e) => setNome(e.target.value)} aria-label="Escolher jogador" className="rounded-lg border border-zinc-700 bg-zinc-950/60 px-2 py-1 text-sm text-zinc-100">
          {ranking.jogadores.map((j) => (
            <option key={j.nome} value={j.nome}>
              {j.nome === eu ? `${j.nome} (você)` : j.nome}
            </option>
          ))}
        </select>
      </div>
      <Ficha jogador={jogador} temPresenca={Boolean(ranking.tem_presenca)} />
    </div>
  )
}

function Ficha({ jogador, temPresenca }: { jogador: JogadorRanking; temPresenca: boolean }) {
  const especiais = jogador.especiais ?? []
  const trilhas = jogador.trilhas ?? []
  const honras = jogador.honras ?? []
  const vidas = jogador.vidas ?? []
  return (
    <div className="mt-3 space-y-4">
      <dl className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
        <Numero rotulo="Horas online" valor={temPresenca ? `${(jogador.horas_online ?? 0).toLocaleString('pt-BR')}h` : '—'} />
        <Numero rotulo="Dias seguidos" valor={temPresenca ? String(jogador.dias_seguidos ?? 0) : '—'} />
        <Numero rotulo="Desafios cumpridos" valor={String(jogador.desafios_cumpridos ?? 0)} />
        <Numero rotulo="Cidades" valor={jogador.cidades?.length ? jogador.cidades.join(', ') : '—'} />
      </dl>

      {trilhas.length > 0 && (
        <div>
          <h4 className="mb-2 text-xs font-semibold text-zinc-400 uppercase">Medalhas em níveis</h4>
          <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {trilhas.map((t) => (
              <MedalhaTrilha key={t.id} trilha={t} />
            ))}
          </ul>
        </div>
      )}

      {especiais.length > 0 && (
        <div>
          <h4 className="mb-2 text-xs font-semibold text-zinc-400 uppercase">
            Medalhas especiais ({especiais.filter((c) => c.obtida).length}/{especiais.length})
          </h4>
          <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
            {especiais.map((c) => (
              <MedalhaEspecial key={c.id} medalha={c} />
            ))}
          </ul>
        </div>
      )}

      {honras.length > 0 && (
        <div>
          <h4 className="mb-2 text-xs font-semibold text-zinc-400 uppercase">🎖️ Medalhas de honra</h4>
          <ul className="space-y-1 text-sm">
            {honras.map((h) => (
              <li key={h.quando + h.motivo} className="rounded-lg border border-yellow-800/50 bg-yellow-950/30 px-3 py-2 text-yellow-100">
                🎖️ {h.motivo} <span className="text-xs text-yellow-200/60">· dada por {h.por} em {dataHora(h.quando)}</span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {vidas.length > 0 && (
        <div>
          <h4 className="mb-2 text-xs font-semibold text-zinc-400 uppercase">Histórico de vidas</h4>
          <ol className="space-y-1 text-sm">
            {vidas.map((v) => (
              <li key={v.numero} className="text-zinc-300">
                {v.viva ? '❤️' : '🪦'} <strong>Vida {v.numero}</strong>: {v.horas}h{v.viva ? ' e contando' : v.cidade_morte ? `, morreu em ${v.cidade_morte}` : ', morreu'}
                {v.cidade_inicio && <span className="text-zinc-500"> · começou em {v.cidade_inicio}</span>}
              </li>
            ))}
          </ol>
        </div>
      )}
    </div>
  )
}

function Numero({ rotulo, valor }: { rotulo: string; valor: string }) {
  return (
    <div className="rounded-lg bg-zinc-800/60 px-3 py-2">
      <dt className="text-xs text-zinc-500">{rotulo}</dt>
      <dd className="font-semibold">{valor}</dd>
    </div>
  )
}

function MedalhaTrilha({ trilha: t }: { trilha: Trilha }) {
  const proxima = t.metas[t.nivel] // undefined depois do diamante
  const anterior = t.nivel > 0 ? t.metas[t.nivel - 1] : 0
  const fracao = proxima === undefined ? 1 : Math.min(1, Math.max(0, (t.valor - anterior) / (proxima - anterior || 1)))
  const metas = t.metas.map((m, i) => `${nomeNivel[i]} ${m}`).join(' · ')
  return (
    <li className={`rounded-lg px-3 py-2 ${fundoNivel[t.nivel]}`} title={`${t.descricao}\n${metas} (${t.unidade})`}>
      <div className="flex items-center justify-between gap-2 text-sm">
        <span className={t.nivel === 0 ? 'text-zinc-500 grayscale' : ''}>
          <span aria-hidden="true">{t.icone}</span> {t.nome}
        </span>
        <span className={`text-xs font-semibold ${corNivel[t.nivel]}`}>{t.nivel > 0 ? `${simboloNivel[t.nivel]} ${t.nome_nivel}` : 'sem medalha'}</span>
      </div>
      <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-zinc-800">
        <div className={`h-full rounded-full ${barraProximo[t.nivel]}`} style={{ width: `${Math.round(fracao * 100)}%` }} />
      </div>
      <p className="mt-1 text-[11px] text-zinc-500">
        {proxima === undefined ? `Máximo: ${t.valor} ${t.unidade}` : `${t.valor} / ${proxima} ${t.unidade} para ${nomeNivel[t.nivel]}`}
        {raridade(t.raridade) && ` · ${raridade(t.raridade)}`}
      </p>
    </li>
  )
}

function MedalhaEspecial({ medalha: c }: { medalha: Conquista }) {
  return (
    <li title={c.descricao} className={`rounded-lg px-2 py-1.5 text-xs ${c.obtida ? 'bg-zinc-800 text-zinc-100' : 'bg-zinc-900/60 text-zinc-500 grayscale'}`}>
      <span aria-hidden="true">{c.icone}</span> {c.nome}
      <span className="block text-[11px] text-zinc-500">
        {c.obtida ? (c.pontos ? `+${c.pontos} pontos` : 'só pela glória') : c.descricao}
        {c.obtida && raridade(c.raridade) && ` · ${raridade(c.raridade)}`}
      </span>
    </li>
  )
}

function Recordes({ ranking }: { ranking: DadosRanking }) {
  return (
    <div>
      <h3 className="mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">📈 Recordes da temporada</h3>
      <ul className="space-y-1.5 text-sm">
        {ranking.recordes!.map((r) => (
          <li key={r.titulo} className="flex justify-between gap-3 rounded-lg bg-zinc-800/60 px-3 py-2">
            <span>
              {r.icone} {r.titulo}: <strong>{r.jogadores.join(', ')}</strong>
            </span>
            <span className="text-zinc-300 tabular-nums">{r.valor}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

function LinhaDoTempo({ ranking }: { ranking: DadosRanking }) {
  return (
    <div>
      <h3 className="mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">📰 Linha do tempo</h3>
      <ol className="max-h-72 space-y-1 overflow-y-auto pr-1 text-sm">
        {ranking.linha_do_tempo!.map((a) => (
          <li key={a.quando + a.texto} className="text-zinc-300">
            {a.icone} {a.texto} <span className="text-xs text-zinc-500">· {dataHora(a.quando)}</span>
          </li>
        ))}
      </ol>
    </div>
  )
}

function HallDaFama({ ranking }: { ranking: DadosRanking }) {
  return (
    <div className="rounded-xl border border-yellow-800/50 bg-yellow-950/20 p-4">
      <h3 className="mb-2 text-xs font-semibold tracking-wide text-yellow-300 uppercase">🏛️ Hall da fama</h3>
      <ul className="space-y-2 text-sm">
        {ranking.hall_da_fama!.map((p) => (
          <li key={p.temporada + p.fim}>
            <p className="font-medium text-zinc-200">{p.temporada}</p>
            <p className="text-zinc-300">
              {p.jogadores.map((nome, i) => (
                <span key={nome} className="mr-3">
                  {['🥇', '🥈', '🥉'][i]} {nome}
                </span>
              ))}
            </p>
          </li>
        ))}
      </ul>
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

// DarHonra (só admin): medalha de honra com motivo, por um feito que o log
// não vê (ex.: "Defendeu a base contra 40 NPCs"). Vale pontos no ranking.
function DarHonra({ jogadores, aoDar }: { jogadores: string[]; aoDar: () => void }) {
  const [jogador, setJogador] = useState('')
  const [motivo, setMotivo] = useState('')
  const [estado, setEstado] = useState<'parado' | 'enviando'>('parado')
  const [mensagem, setMensagem] = useState('')

  async function enviar(e: React.FormEvent) {
    e.preventDefault()
    if (!window.confirm(`Dar a medalha de honra para ${jogador}? Não dá para desfazer pelo painel.`)) return
    setEstado('enviando')
    setMensagem('')
    try {
      await novaHonra(jogador, motivo.trim())
      setMotivo('')
      setMensagem(`Medalha de honra dada para ${jogador}.`)
      aoDar()
    } catch (erro) {
      setMensagem(erro instanceof ErroAPI ? motivoIndisponivel(erro.message) : 'Não foi possível dar a medalha.')
    } finally {
      setEstado('parado')
    }
  }

  return (
    <details className="mt-5 rounded-lg border border-yellow-900/60 bg-yellow-950/20 p-3">
      <summary className="cursor-pointer text-sm font-medium text-yellow-200">🎖️ Dar medalha de honra (admin)</summary>
      <form onSubmit={enviar} className="mt-3 grid gap-3 sm:grid-cols-[auto_1fr_auto] sm:items-end">
        <label className="text-xs text-zinc-400">
          Jogador
          <select value={jogador} onChange={(e) => setJogador(e.target.value)} required className="mt-1 block w-full rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-2 text-sm text-zinc-100">
            <option value="">Escolha...</option>
            {jogadores.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </label>
        <label className="text-xs text-zinc-400">
          Motivo
          <input value={motivo} onChange={(e) => setMotivo(e.target.value)} maxLength={120} required placeholder="Defendeu a base contra 40 NPCs" className="mt-1 block w-full rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-2 text-sm text-zinc-100" />
        </label>
        <button type="submit" disabled={estado === 'enviando' || !jogador || !motivo.trim()} className="rounded-lg bg-yellow-600 px-4 py-2 text-sm font-medium text-zinc-950 hover:bg-yellow-500 disabled:opacity-50">
          {estado === 'enviando' ? 'Dando...' : 'Dar medalha'}
        </button>
      </form>
      <p className="mt-2 text-xs text-zinc-500">Vale +50 pontos e aparece na linha do tempo.</p>
      {mensagem && <p className="mt-2 text-sm text-zinc-300">{mensagem}</p>}
    </details>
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
