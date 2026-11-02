import { useState } from 'react'
import Cartao from '../Cartao'
import NomeJogador from '../NomeJogador'
import { useRanking } from './contexto'
import { corNivel, fundoNivel, nomeNivel, raridadePct, simboloNivel } from './estilos'
import { Abas, Carregando } from './pecas'

type Aba = 'trilhas' | 'especiais' | 'conquistas'

// Medalhas: cada medalha do jogo e quem já tem (o detalhe de cada um fica na ficha).
function Medalhas() {
  const { dados, aviso } = useRanking()
  const [aba, setAba] = useState<Aba>('trilhas')
  if (!dados) {
    return (
      <Cartao titulo="🏅 Medalhas">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const jogadores = dados.jogadores
  const modelo = jogadores[0]
  return (
    <Cartao titulo="🏅 Medalhas">
      <div className="mt-2">
        <Abas
          atual={aba}
          aoEscolher={setAba}
          abas={[
            { id: 'trilhas', nome: 'Em níveis' },
            { id: 'especiais', nome: 'Especiais' },
            { id: 'conquistas', nome: 'Conquistas' },
          ]}
        />
      </div>
      {!modelo && <p className="mt-3 text-sm text-zinc-400">Ninguém entrou nesta temporada ainda.</p>}

      {modelo && aba === 'trilhas' && (
        <ul className="mt-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          {(modelo.trilhas ?? []).map((t) => {
            const donos = jogadores
              .map((j) => ({ nome: j.nome, nivel: j.trilhas?.find((x) => x.id === t.id)?.nivel ?? 0 }))
              .filter((d) => d.nivel > 0)
              .sort((a, b) => b.nivel - a.nivel)
            const melhor = donos[0]?.nivel ?? 0
            return (
              <li key={t.id} className={`rounded-lg px-3 py-2 ${fundoNivel[melhor]}`} title={`${t.descricao}\n${t.metas.map((m, i) => `${nomeNivel[i]} ${m}`).join(' · ')} (${t.unidade})`}>
                <p className="text-sm">
                  <span aria-hidden="true">{t.icone}</span> <strong>{t.nome}</strong> <span className="text-xs text-zinc-500">· {t.descricao}</span>
                </p>
                <p className="mt-1 text-xs">
                  {donos.length === 0 ? (
                    <span className="text-zinc-500">Ninguém ainda · bronze com {t.metas[0]} {t.unidade}</span>
                  ) : (
                    <span className="flex flex-wrap gap-x-2 gap-y-0.5">
                      {donos.slice(0, 5).map((d) => (
                        <span key={d.nome} className={corNivel[d.nivel]}>
                          {simboloNivel[d.nivel]} <NomeJogador nome={d.nome} />
                        </span>
                      ))}
                      {donos.length > 5 && <span className="text-zinc-500">+{donos.length - 5}</span>}
                    </span>
                  )}
                </p>
              </li>
            )
          })}
        </ul>
      )}

      {modelo && aba === 'especiais' && (
        <ul className="mt-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          {(modelo.especiais ?? []).map((e) => {
            const donos = jogadores.filter((j) => j.especiais?.find((x) => x.id === e.id)?.obtida)
            return (
              <li key={e.id} className={`rounded-lg px-3 py-2 text-sm ${donos.length ? 'bg-zinc-800' : 'bg-zinc-900/60'}`}>
                <p className={donos.length ? '' : 'text-zinc-400'}>
                  <span aria-hidden="true">{e.icone}</span> <strong>{e.nome}</strong> <span className="text-xs text-zinc-500">· {e.pontos ? `+${e.pontos}` : 'só pela glória'}</span>
                </p>
                <p className="text-xs text-zinc-500">{e.descricao}</p>
                {donos.length > 0 && (
                  <p className="mt-1 flex flex-wrap gap-x-2 text-xs">
                    {donos.map((j) => (
                      <NomeJogador key={j.nome} nome={j.nome} />
                    ))}
                  </p>
                )}
              </li>
            )
          })}
        </ul>
      )}

      {modelo && aba === 'conquistas' && (
        <ul className="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
          {modelo.conquistas.map((c) => {
            const total = jogadores.filter((j) => j.conquistas.find((x) => x.id === c.id)?.obtida).length
            const pct = Math.round((total * 100) / jogadores.length)
            return (
              <li key={c.id} title={c.descricao} className={`rounded-lg px-2 py-1.5 text-xs ${total ? 'bg-zinc-800 text-zinc-100' : 'bg-zinc-900/60 text-zinc-500'}`}>
                <span aria-hidden="true">{c.icone}</span> {c.nome}
                <span className="block text-[11px] text-zinc-500">
                  {c.descricao} · {total ? raridadePct(pct) : 'ninguém ainda'}
                </span>
              </li>
            )
          })}
        </ul>
      )}
    </Cartao>
  )
}

export default Medalhas
