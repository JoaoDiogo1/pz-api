import { useState } from 'react'
import type { Acontecimento, Ranking, Temporada } from '../api'
import Cartao from '../Cartao'
import NomeJogador from '../NomeJogador'
import { dataHora } from '../formatar'
import { useRanking } from './contexto'
import { estiloRaridade, nomeRaridade } from './estilos'
import { Carregando, Paginacao, Titulo } from './pecas'

const POR_PAGINA = 10

// Especialistas: o melhor do grupo em cada habilidade.
export function Especialistas() {
  const { dados, aviso } = useRanking()
  return (
    <Cartao titulo="🎓 Especialistas">
      {!dados ? (
        <Carregando aviso={aviso} />
      ) : dados.especialistas.length === 0 ? (
        <p className="mt-3 text-sm text-zinc-400">Ninguém se destacou numa habilidade ainda.</p>
      ) : (
        <ul className="mt-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          {dados.especialistas.map((e) => (
            <li key={e.habilidade} className="rounded-lg bg-zinc-800/70 px-3 py-2 text-sm">
              <p className="text-zinc-400">
                {e.rotulo} <strong className="text-zinc-100">nível {e.nivel}</strong>
              </p>
              <p className="flex flex-wrap gap-x-2">
                {e.jogadores.map((n) => (
                  <NomeJogador key={n} nome={n} />
                ))}
              </p>
            </li>
          ))}
        </ul>
      )}
    </Cartao>
  )
}

// Recordes: os maiores números da temporada e o mural dos mortos.
export function Recordes() {
  const { dados, aviso } = useRanking()
  const [pagina, setPagina] = useState(0)
  if (!dados) {
    return (
      <Cartao titulo="📈 Recordes da temporada">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const mortes = dados.mortes
  const paginas = Math.ceil(mortes.length / POR_PAGINA)
  return (
    <div className="grid items-start gap-4 lg:grid-cols-2">
      <Cartao titulo="📈 Recordes da temporada">
        {(dados.recordes?.length ?? 0) === 0 ? (
          <p className="mt-3 text-sm text-zinc-400">Sem recordes ainda.</p>
        ) : (
          <ul className="mt-3 space-y-1.5 text-sm">
            {dados.recordes!.map((r) => (
              <li key={r.titulo} className="flex justify-between gap-3 rounded-lg bg-zinc-800/60 px-3 py-2">
                <span>
                  {r.icone} {r.titulo}:{' '}
                  {r.jogadores.map((n, i) => (
                    <span key={n}>
                      {i > 0 && ', '}
                      <NomeJogador nome={n} />
                    </span>
                  ))}
                </span>
                <span className="text-zinc-300 tabular-nums">{r.valor}</span>
              </li>
            ))}
          </ul>
        )}
      </Cartao>
      <Cartao titulo="🪦 Mural dos mortos">
        {mortes.length === 0 ? (
          <p className="mt-3 text-sm text-zinc-400">Ninguém morreu nesta temporada. Ainda.</p>
        ) : (
          <>
            <ul className="mt-3 space-y-1 text-sm">
              {mortes.slice(pagina * POR_PAGINA, (pagina + 1) * POR_PAGINA).map((m) => (
                <li key={m.jogador + m.quando} className="text-zinc-300">
                  🪦 <NomeJogador nome={m.jogador} /> morreu{m.cidade && ` em ${m.cidade}`} depois de {m.horas}h <span className="text-xs text-zinc-500">· {dataHora(m.quando)}</span>
                </li>
              ))}
            </ul>
            <Paginacao pagina={Math.min(pagina, paginas - 1)} total={paginas} aoMudar={setPagina} />
          </>
        )}
      </Cartao>
    </div>
  )
}

// TextoAcontecimento: o texto com o nome do jogador colorido.
export function TextoAcontecimento({ a }: { a: Acontecimento }) {
  if (a.jogador && a.texto.startsWith(a.jogador)) {
    return (
      <>
        <NomeJogador nome={a.jogador} />
        {a.texto.slice(a.jogador.length)}
      </>
    )
  }
  return <>{a.texto}</>
}

// LinhaDoTempo: 10 acontecimentos por página.
export function LinhaDoTempo() {
  const { dados, aviso } = useRanking()
  const [pagina, setPagina] = useState(0)
  const lista = dados?.linha_do_tempo ?? []
  const paginas = Math.ceil(lista.length / POR_PAGINA)
  const atual = Math.min(pagina, Math.max(0, paginas - 1))
  return (
    <Cartao titulo="📰 Linha do tempo">
      {!dados ? (
        <Carregando aviso={aviso} />
      ) : lista.length === 0 ? (
        <p className="mt-3 text-sm text-zinc-400">Nada aconteceu ainda nesta temporada.</p>
      ) : (
        <>
          <ol className="mt-3 space-y-1.5 text-sm">
            {lista.slice(atual * POR_PAGINA, (atual + 1) * POR_PAGINA).map((a) => (
              <li key={a.quando + a.texto} className="rounded-lg bg-zinc-800/40 px-3 py-1.5 text-zinc-300">
                {a.icone} <TextoAcontecimento a={a} /> <span className="text-xs text-zinc-500">· {dataHora(a.quando)}</span>
              </li>
            ))}
          </ol>
          <Paginacao pagina={atual} total={paginas} aoMudar={setPagina} />
        </>
      )}
    </Cartao>
  )
}

// HallDaFama: pódios e lendárias das temporadas encerradas, as lendárias da
// atual e o resumo de cada temporada anterior.
export function HallDaFama() {
  const { dados, temporadas, aviso } = useRanking()
  if (!dados) {
    return (
      <Cartao titulo="🏛️ Hall da fama">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const hall = dados.hall_da_fama ?? []
  const anteriores = temporadas.filter((t) => t.fim)
  const lendariasAgora = lendariasDaTemporada(dados)
  return (
    <div className="space-y-4">
      <section className="rounded-xl border border-yellow-800/60 bg-yellow-950/60 p-5 backdrop-blur-sm">
        <h2 className="text-sm font-semibold text-yellow-300">🏛️ Hall da fama</h2>
        {hall.length === 0 && <p className="mt-2 text-sm text-zinc-400">Quando uma temporada acabar, os 3 primeiros e as condecorações lendárias ficam guardados aqui.</p>}
        <ul className="mt-3 space-y-3 text-sm">
          {hall.map((p) => (
            <li key={p.temporada + p.fim} className="rounded-lg bg-zinc-950/40 p-3">
              <p className="font-medium text-zinc-100">{p.temporada}</p>
              <p className="mt-1 flex flex-wrap gap-x-4 gap-y-1">
                {p.jogadores.map((nome, i) => (
                  <span key={nome}>
                    {['🥇', '🥈', '🥉'][i]} <NomeJogador nome={nome} />
                  </span>
                ))}
              </p>
              {(p.lendarios?.length ?? 0) > 0 && (
                <ul className="mt-2 space-y-1 border-t border-yellow-900/50 pt-2 text-xs text-zinc-300">
                  {p.lendarios!.map((l, i) => (
                    <li key={i}>
                      {l.icone} <strong>{l.nome}</strong> · <NomeJogador nome={l.jogador} />
                      {l.motivo && <span className="text-zinc-400"> · “{l.motivo}”</span>}
                    </li>
                  ))}
                </ul>
              )}
            </li>
          ))}
        </ul>
      </section>

      <Cartao titulo="🎖️ Condecorados com honra nesta temporada">
        {lendariasAgora.length === 0 ? (
          <p className="mt-2 text-sm text-zinc-400">Ninguém recebeu a Medalha de Honra nem a Marca do Ceifador ainda.</p>
        ) : (
          <ul className="mt-3 grid gap-2 sm:grid-cols-2">
            {lendariasAgora.map(({ jogador, c }) => (
              <li key={c.id} className={`rounded-xl border-[1.5px] p-3 text-sm ${estiloRaridade[c.raridade].cartao}`}>
                <p>
                  <span className="text-xl">{c.icone}</span> <strong className={estiloRaridade[c.raridade].titulo}>{c.nome}</strong> · <NomeJogador nome={jogador} />
                </p>
                {c.motivo && <p className="mt-1 text-xs text-zinc-300">“{c.motivo}” <span className="text-zinc-500">· {dataHora(c.quando)}</span></p>}
              </li>
            ))}
          </ul>
        )}
      </Cartao>

      {anteriores.length > 0 && (
        <Cartao titulo={`Temporadas anteriores (${anteriores.length})`}>
          <ul className="mt-3 space-y-3">
            {anteriores.map((t) => (
              <TemporadaAnterior key={t.id} temporada={t} />
            ))}
          </ul>
        </Cartao>
      )}
    </div>
  )
}

function lendariasDaTemporada(r: Ranking) {
  return r.jogadores
    .flatMap((j) => (j.condecoracoes ?? []).map((c) => ({ jogador: j.nome, c })))
    .filter(({ c }) => c.raridade === 'lendaria' || c.raridade === 'lendaria-sombria')
    .sort((a, b) => b.c.quando.localeCompare(a.c.quando))
}

export function TemporadaAnterior({ temporada }: { temporada: Temporada }) {
  const foto = temporada.foto
  const campeao = foto?.jogadores.reduce<(typeof foto.jogadores)[number] | null>((m, j) => (!m || (j.pontos ?? 0) > (m.pontos ?? 0) ? j : m), null)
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

const ordemRaridades = ['comum', 'rara', 'epica', 'lendaria', 'zoeira', 'sombria', 'sombria-rara', 'sombria-epica', 'lendaria-sombria', 'sombria-zoeira'] as const

// ComoFunciona: pontos, patentes e o valor de cada condecoração.
export function ComoFunciona() {
  const { dados, aviso } = useRanking()
  if (!dados) {
    return (
      <Cartao titulo="❓ Como funciona">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  // Faixa de pontos de cada raridade ("+10 a +18"), tirada do catálogo.
  const faixa = (r: string) => {
    const valores = (dados.catalogo ?? []).filter((i) => i.raridade === r).map((i) => i.pontos)
    if (valores.length === 0 || Math.max(...valores) === 0) return '0'
    const [menor, maior] = [Math.min(...valores), Math.max(...valores)]
    return menor === maior ? `+${maior}` : `+${menor} a +${maior}`
  }
  return (
    <Cartao titulo="❓ Como funciona a pontuação e as patentes">
      <div className="mt-3 grid gap-5 md:grid-cols-2">
        <div>
          <Titulo>Pontos</Titulo>
          <ul className="space-y-1 text-sm text-zinc-300">
            {dados.regras.map((r) => (
              <li key={r}>• {r}</li>
            ))}
          </ul>
          <div className="mt-4">
            <Titulo>Condecorações do admin</Titulo>
            <ul className="flex flex-wrap gap-1.5">
              {ordemRaridades.map((r) => (
                <li key={r} className={`rounded-full px-2.5 py-1 text-xs font-semibold ${estiloRaridade[r].etiqueta}`}>
                  {nomeRaridade[r]} · {faixa(r)}
                </li>
              ))}
            </ul>
            <p className="mt-2 text-xs text-zinc-500">
              Cada condecoração tem o seu valor, pelo tamanho do feito. A cor do nome segue a mais alta (comum verde, rara azul, épica roxo, sombria épica vermelho, Medalha de Honra dourado, Marca do Ceifador vermelho-sangue); sombrias comuns e raras ficam só nos emojis. Épicas e lendárias aparecem numa faixa no topo do painel por 24 h.
            </p>
          </div>
        </div>
        <div>
          <Titulo>Patentes</Titulo>
          <ol className="space-y-1.5 text-sm">
            {dados.patentes.map((p) => (
              <li key={p.nivel}>
                {p.icone} <strong>{p.nome}</strong>
                <span className="block text-xs text-zinc-500">{p.requisitos?.length ? p.requisitos.map((r) => r.texto).join(' + ') : 'onde todo mundo começa'}</span>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </Cartao>
  )
}

// FaixaDestaques: condecorações épicas e lendárias das últimas 24 h, no topo.
export function FaixaDestaques() {
  const { dados } = useRanking()
  const lista = dados?.destaques ?? []
  if (lista.length === 0) return null
  return (
    <ul className="mb-4 space-y-2">
      {lista.map((a) => (
        <li
          key={a.quando + a.texto}
          className="flex items-center gap-3 rounded-xl border border-amber-500/60 bg-gradient-to-r from-amber-950/90 via-zinc-950/90 to-red-950/80 px-4 py-2.5 text-sm shadow-[0_0_18px_rgba(251,191,36,0.2)] backdrop-blur-sm"
        >
          <span className="text-2xl" aria-hidden="true">
            {a.icone}
          </span>
          <span className="min-w-0 text-zinc-200">
            <TextoAcontecimento a={a} />
          </span>
        </li>
      ))}
    </ul>
  )
}
