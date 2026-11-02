import { useState } from 'react'
import type { JogadorRanking, Ranking } from '../api'
import Cartao from '../Cartao'
import NomeJogador from '../NomeJogador'
import { useRanking } from './contexto'
import { posicaoEmoji } from './estilos'
import { Carregando } from './pecas'

const PRIMEIROS = 10

// Classificação: seu progresso, o desafio da semana e os 10 primeiros (com o
// seu lugar fixo no fim, se você estiver mais para baixo).
function Classificacao() {
  const { dados, aviso } = useRanking()
  const [todos, setTodos] = useState(false)
  const titulo = dados?.temporada ? `Classificação · ${dados.temporada.nome}` : 'Classificação'
  const extra = dados?.temporada && <span className="text-xs text-zinc-500">desde {new Date(dados.temporada.inicio).toLocaleDateString('pt-BR', { timeZone: 'UTC' })}</span>
  if (!dados) {
    return (
      <Cartao titulo={titulo}>
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const eu = dados.eu
  const meu = dados.jogadores.find((j) => j.nome === eu)
  const posicao = meu ? dados.jogadores.indexOf(meu) : -1
  const visiveis = todos ? dados.jogadores : dados.jogadores.slice(0, PRIMEIROS)
  return (
    <div className="space-y-4">
      {meu ? (
        <MeuProgresso jogador={meu} posicao={posicao + 1} total={dados.jogadores.length} />
      ) : (
        <p className="rounded-xl border border-zinc-800 bg-zinc-900/85 px-4 py-3 text-sm text-zinc-400 backdrop-blur-sm">
          Seu progresso aparece aqui quando você entrar no mundo com o mesmo nome do painel (maiúsculas não importam).
        </p>
      )}

      <div className="grid gap-3 sm:grid-cols-2">
        <p className="rounded-xl border border-amber-700/50 bg-amber-950/60 px-4 py-3 text-center font-semibold text-amber-200 backdrop-blur-sm">
          🪧 Estamos há {dados.dias_sem_mortes} {dados.dias_sem_mortes === 1 ? 'dia' : 'dias'} sem mortes
        </p>
        <p className="rounded-xl border border-emerald-700/50 bg-emerald-950/60 px-4 py-3 text-center text-sm text-emerald-200 backdrop-blur-sm">
          {dados.destaque_semana ? (
            <>
              ⭐ Destaque da semana: <strong>{dados.destaque_semana.jogadores.join(', ')}</strong> (+{dados.destaque_semana.niveis} {dados.destaque_semana.niveis === 1 ? 'nível' : 'níveis'})
            </>
          ) : (
            'Ninguém subiu de nível nos últimos 7 dias. Que tal ser o primeiro?'
          )}
        </p>
      </div>

      {dados.desafio && <DesafioDaSemana ranking={dados} meu={meu} />}

      <Cartao titulo={titulo} extra={extra}>
        {dados.jogadores.length === 0 ? (
          <p className="mt-3 text-sm text-zinc-400">Ninguém entrou nesta temporada ainda.</p>
        ) : (
          <div className="mt-2 overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-xs text-zinc-500">
                <tr>
                  <th className="py-2 pr-2 font-normal">#</th>
                  <th className="py-2 pr-2 font-normal">Sobrevivente</th>
                  <th className="py-2 pr-2 text-right font-normal">Pontos</th>
                  <th className="py-2 pr-2 text-right font-normal">Vida atual</th>
                  <th className="hidden py-2 pr-2 text-right font-normal sm:table-cell">Maior vida</th>
                  <th className="hidden py-2 pr-2 text-right font-normal sm:table-cell">Mortes</th>
                  <th className="py-2 text-right font-normal">Medalhas</th>
                </tr>
              </thead>
              <tbody>
                {visiveis.map((j, i) => (
                  <Linha key={j.nome} jogador={j} posicao={i} eu={j.nome === eu} />
                ))}
                {!todos && meu && posicao >= PRIMEIROS && (
                  <>
                    <tr aria-hidden="true">
                      <td colSpan={7} className="py-1 text-center text-zinc-600">
                        ⋯
                      </td>
                    </tr>
                    <Linha jogador={meu} posicao={posicao} eu />
                  </>
                )}
              </tbody>
            </table>
            <div className="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs text-zinc-500">
              <span>Passe o mouse nos pontos para ver a conta.</span>
              {dados.jogadores.length > PRIMEIROS && (
                <button onClick={() => setTodos(!todos)} className="rounded-lg bg-zinc-800 px-3 py-1.5 text-zinc-200 hover:bg-zinc-700">
                  {todos ? `Só os ${PRIMEIROS} primeiros` : `Ver todos (${dados.jogadores.length})`}
                </button>
              )}
            </div>
          </div>
        )}
      </Cartao>
    </div>
  )
}

function Linha({ jogador: j, posicao, eu }: { jogador: JogadorRanking; posicao: number; eu: boolean }) {
  return (
    <tr className={`border-t border-zinc-800 ${eu ? 'bg-violet-950/40' : ''}`}>
      <td className="py-2 pr-2 text-zinc-500 tabular-nums">{posicaoEmoji(posicao)}</td>
      <td className="py-2 pr-2">
        <div className="flex items-start gap-1.5">
          <span title={`Patente ${j.patente.nivel}: ${j.patente.nome}`}>{j.patente.icone}</span>
          <div className="min-w-0">
            <NomeJogador nome={j.nome} titulo /> {!j.vivo && <span title="Morreu e ainda não voltou">🪦</span>}
            <span className="block text-xs text-zinc-500">{j.patente.nome}</span>
          </div>
        </div>
      </td>
      <td className="py-2 pr-2 text-right font-semibold tabular-nums" title={j.conta.map((p) => `${p.rotulo}: ${p.pontos > 0 ? '+' : ''}${p.pontos}`).join('\n')}>
        {j.pontos}
      </td>
      <td className="py-2 pr-2 text-right tabular-nums">{j.vivo ? `${j.horas_vivo}h` : '—'}</td>
      <td className="hidden py-2 pr-2 text-right tabular-nums sm:table-cell">{j.maior_vida}h</td>
      <td className="hidden py-2 pr-2 text-right tabular-nums sm:table-cell">{j.mortes}</td>
      <td className="py-2 text-right" title={resumoMedalhas(j)}>
        {iconesMedalhas(j) || <span className="text-zinc-600">—</span>}
      </td>
    </tr>
  )
}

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
  const condecoracoes = (j.condecoracoes ?? []).map((c) => `${c.icone} ${c.nome}`)
  return [...condecoracoes, ...trilhas, ...especiais].join('\n') || 'Nenhuma medalha ainda'
}

// DesafioDaSemana: a meta que vale pontos extras, com o progresso de quem está logado.
function DesafioDaSemana({ ranking, meu }: { ranking: Ranking; meu?: JogadorRanking }) {
  const d = ranking.desafio!
  const [agora] = useState(() => Date.now())
  const dias = Math.max(0, Math.ceil((new Date(d.fim).getTime() - agora) / 86400000))
  const progresso = meu?.desafio
  const cumpriram = ranking.jogadores.filter((j) => j.desafio?.feito).map((j) => j.nome)
  return (
    <div className="rounded-xl border border-sky-800/60 bg-sky-950/60 p-4 backdrop-blur-sm">
      <div className="flex flex-wrap items-center gap-3">
        <span className="text-3xl" aria-hidden="true">
          {d.icone}
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-xs text-sky-300">
            Desafio da semana · +{d.pontos} pontos · {dias === 0 ? 'termina hoje' : `termina em ${dias} ${dias === 1 ? 'dia' : 'dias'}`}
          </p>
          <p className="font-semibold">
            {d.titulo} <span className="text-sm font-normal text-zinc-300">· {d.descricao}</span>
          </p>
        </div>
        {progresso && (
          <div className="w-full sm:w-56">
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
      </div>
      {cumpriram.length > 0 && <p className="mt-2 text-xs text-emerald-300">Já cumpriram: {cumpriram.join(', ')}</p>}
    </div>
  )
}

// MeuProgresso: a patente do usuário logado e o que falta para a próxima.
function MeuProgresso({ jogador, posicao, total }: { jogador: JogadorRanking; posicao: number; total: number }) {
  const prox = jogador.proxima
  const meta = prox?.requisitos?.[0]
  const fracao = meta ? Math.min(1, jogador.pontos / (meta.precisa || 1)) : 1
  return (
    <div className="rounded-xl border border-violet-800/60 bg-violet-950/60 p-4 backdrop-blur-sm">
      <div className="flex flex-wrap items-center gap-4">
        <span className="text-4xl" aria-hidden="true">
          {jogador.patente.icone}
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-xs text-violet-300">
            Seu progresso · {posicao}º de {total}
          </p>
          <p className="text-lg">
            <NomeJogador nome={jogador.nome} /> <span className="text-sm text-zinc-400">· {jogador.patente.nome} · </span>
            <strong className="tabular-nums">{jogador.pontos}</strong> <span className="text-sm text-zinc-400">pontos</span>
            {jogador.niveis_semana > 0 && <span className="text-sm text-emerald-300"> · +{jogador.niveis_semana} {jogador.niveis_semana === 1 ? 'nível' : 'níveis'} nesta semana</span>}
          </p>
        </div>
      </div>

      {prox ? (
        <div className="mt-3">
          <div className="flex items-baseline justify-between text-xs text-zinc-400">
            <span>
              Próxima patente: {prox.icone} <strong className="text-zinc-200">{prox.nome}</strong>
            </span>
            {meta && (
              <span className="tabular-nums">
                {Math.min(jogador.pontos, meta.precisa)} / {meta.precisa} pontos
              </span>
            )}
          </div>
          <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-zinc-800" role="meter" aria-label="Pontos para a próxima patente" aria-valuenow={Math.round(fracao * 100)} aria-valuemin={0} aria-valuemax={100}>
            <div className="h-full rounded-full bg-violet-500" style={{ width: `${Math.round(fracao * 100)}%` }} />
          </div>
          <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-sm">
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
    </div>
  )
}

export default Classificacao
