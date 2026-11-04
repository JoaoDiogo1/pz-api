import { useState } from 'react'
import type { Caminho, Condecoracao, JogadorRanking } from '../api'
import Cartao from '../Cartao'
import NomeJogador from '../NomeJogador'
import { dataHora } from '../formatar'
import { useRanking } from './contexto'
import { estiloRaridade, forcaRaridade, nomeRaridade } from './estilos'
import { Abas, Carregando, MedalhaEspecial, MedalhaTrilha, Numero, Titulo } from './pecas'
import Personagem from './Personagem'
import TagNoJogo from './TagNoJogo'

type Aba = 'resumo' | 'personagem' | 'medalhas' | 'vitrine' | 'vidas'

// Fichas: escolhe o jogador (começa no seu) e mostra uma parte por vez.
function Fichas() {
  const { dados, aviso } = useRanking()
  const [nome, setNome] = useState('')
  const [aba, setAba] = useState<Aba>('resumo')
  if (!dados) {
    return (
      <Cartao titulo="📜 Fichas dos sobreviventes">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const jogadores = dados.jogadores
  const jogador = jogadores.find((j) => j.nome === (nome || dados.eu)) ?? jogadores[0]
  // A aba Personagem (saúde, roupas, arma) é só do dono da ficha.
  const ehDono = Boolean(dados.eu && jogador && jogador.nome === dados.eu)
  const abaAtual: Aba = aba === 'personagem' && !ehDono ? 'resumo' : aba
  const seletor = jogador && (
    <select value={jogador.nome} onChange={(e) => setNome(e.target.value)} aria-label="Escolher jogador" className="rounded-lg border border-zinc-700 bg-zinc-950/60 px-2 py-1 text-sm text-zinc-100">
      {jogadores.map((j) => (
        <option key={j.nome} value={j.nome}>
          {j.nome === dados.eu ? `${j.nome} (você)` : j.nome}
        </option>
      ))}
    </select>
  )
  return (
    <Cartao titulo="📜 Fichas dos sobreviventes" extra={seletor}>
      {!jogador ? (
        <p className="mt-3 text-sm text-zinc-400">Ninguém entrou nesta temporada ainda.</p>
      ) : (
        <div className="mt-3 space-y-4">
          <div className="flex flex-wrap items-center gap-3">
            <span className="text-3xl" aria-hidden="true">
              {jogador.patente.icone}
            </span>
            <div className="min-w-0">
              <NomeJogador nome={jogador.nome} tamanho="g" titulo />
              <p className="text-sm text-zinc-400">
                {jogador.patente.nome} · {jogador.pontos} pontos · {jogadores.indexOf(jogador) + 1}º lugar
              </p>
            </div>
          </div>
          <Abas
            atual={abaAtual}
            aoEscolher={setAba}
            abas={[
              { id: 'resumo', nome: 'Resumo' },
              ...(ehDono && dados.tem_mod ? [{ id: 'personagem' as Aba, nome: '🔒 Personagem' }] : []),
              { id: 'medalhas', nome: 'Medalhas' },
              { id: 'vitrine', nome: `Vitrine (${jogador.condecoracoes?.length ?? 0})` },
              { id: 'vidas', nome: 'Vidas' },
            ]}
          />
          {abaAtual === 'resumo' && dados.tem_mod && <TagNoJogo key={jogador.nome} jogador={jogador.nome} />}
          {abaAtual === 'resumo' && <Resumo jogador={jogador} temPresenca={Boolean(dados.tem_presenca)} />}
          {abaAtual === 'personagem' && <Personagem />}
          {abaAtual === 'medalhas' && <Medalhas jogador={jogador} />}
          {abaAtual === 'vitrine' && <Vitrine condecoracoes={jogador.condecoracoes ?? []} />}
          {abaAtual === 'vidas' && <Vidas jogador={jogador} />}
        </div>
      )}
    </Cartao>
  )
}

function Resumo({ jogador, temPresenca }: { jogador: JogadorRanking; temPresenca: boolean }) {
  return (
    <div className="space-y-4">
      <dl className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
        <Numero rotulo="Vida atual" valor={jogador.vivo ? `${jogador.horas_vivo}h` : 'morto 🪦'} />
        <Numero rotulo="Maior vida" valor={`${jogador.maior_vida}h`} />
        <Numero rotulo="Mortes" valor={jogador.mortes} />
        <Numero rotulo="Conquistas" valor={`${jogador.total_conquistas}/${jogador.conquistas.length}`} />
        <Numero rotulo="Horas online" valor={temPresenca ? `${(jogador.horas_online ?? 0).toLocaleString('pt-BR')}h` : '—'} />
        <Numero rotulo="Dias seguidos" valor={temPresenca ? (jogador.dias_seguidos ?? 0) : '—'} />
        <Numero rotulo="Desafios cumpridos" valor={jogador.desafios_cumpridos ?? 0} />
        <Numero rotulo="Cidades" valor={jogador.cidades?.length ? jogador.cidades.join(', ') : '—'} />
      </dl>
      {jogador.abates && (
        <div>
          <Titulo>Abates na temporada (contados pelo servidor)</Titulo>
          <dl className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
            <Numero rotulo="🧟 Zumbis" valor={jogador.abates.zumbis} />
            <Numero rotulo="😈 Corredores" valor={jogador.abates.corredores} />
            <Numero rotulo="🎯 NPCs" valor={jogador.abates.npcs} />
            <Numero rotulo="☠️ Jogadores" valor={jogador.abates.jogadores} />
            <Numero rotulo="🥊 Corpo a corpo" valor={jogador.abates.corpo_a_corpo} />
            <Numero rotulo="🔫 Arma de fogo" valor={jogador.abates.fogo} />
            <Numero rotulo="🚗 Atropelados" valor={jogador.abates.atropelados} />
          </dl>
        </div>
      )}
      {jogador.caminho && <BarraCaminho caminho={jogador.caminho} />}
      <div>
        <Titulo>De onde vêm os pontos</Titulo>
        <ul className="grid gap-1 text-sm sm:grid-cols-2">
          {jogador.conta.map((p) => (
            <li key={p.rotulo} className="flex justify-between gap-3 rounded-lg bg-zinc-800/50 px-3 py-1.5">
              <span className="text-zinc-300">{p.rotulo}</span>
              <span className={`tabular-nums ${p.pontos < 0 ? 'text-red-300' : 'text-zinc-100'}`}>
                {p.pontos > 0 ? '+' : ''}
                {p.pontos}
              </span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

// BarraCaminho: para que lado o jogador pende, herói ou sombrio.
export function BarraCaminho({ caminho }: { caminho: Caminho }) {
  const tem = caminho.heroico + caminho.sombrio > 0
  return (
    <div className="rounded-lg bg-zinc-800/50 p-3">
      <div className="flex items-baseline justify-between text-xs">
        <span className="font-semibold text-sky-300">🛡️ Herói</span>
        <span className="text-zinc-300">{tem ? <strong>{caminho.titulo}</strong> : 'Ainda sem condecorações'}</span>
        <span className="font-semibold text-red-300">Sombrio 💀</span>
      </div>
      <div className="relative mt-2 h-2.5 rounded-full bg-gradient-to-r from-sky-500 via-zinc-500 to-red-600">
        {tem && (
          <span
            className="absolute top-1/2 h-4 w-4 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-zinc-950 bg-white shadow"
            style={{ left: `${caminho.posicao}%` }}
            title={`${caminho.heroico} pontos heroicos · ${caminho.sombrio} pontos sombrios`}
          />
        )}
      </div>
      {tem && (
        <p className="mt-1.5 text-center text-[11px] text-zinc-500">
          {caminho.heroico} pontos heroicos · {caminho.sombrio} pontos sombrios
        </p>
      )}
    </div>
  )
}

function Medalhas({ jogador }: { jogador: JogadorRanking }) {
  const trilhas = jogador.trilhas ?? []
  const especiais = jogador.especiais ?? []
  return (
    <div className="space-y-4">
      {trilhas.length > 0 && (
        <div>
          <Titulo>Medalhas em níveis</Titulo>
          <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {trilhas.map((t) => (
              <MedalhaTrilha key={t.id} trilha={t} />
            ))}
          </ul>
        </div>
      )}
      {especiais.length > 0 && (
        <div>
          <Titulo>
            Especiais ({especiais.filter((c) => c.obtida).length}/{especiais.length})
          </Titulo>
          <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
            {especiais.map((c) => (
              <MedalhaEspecial key={c.id} medalha={c} />
            ))}
          </ul>
        </div>
      )}
      <div>
        <Titulo>
          Conquistas ({jogador.total_conquistas}/{jogador.conquistas.length})
        </Titulo>
        <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {jogador.conquistas.map((c) => (
            <li key={c.id} title={c.descricao} className={`rounded-lg px-2 py-1.5 text-xs ${c.obtida ? 'bg-zinc-800 text-zinc-100' : 'bg-zinc-900/60 text-zinc-500 grayscale'}`}>
              <span aria-hidden="true">{c.icone}</span> {c.nome}
              {(!c.obtida || c.admin) && <span className="block text-[11px] text-zinc-500">{c.obtida ? 'dada pelo admin' : c.descricao}</span>}
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

// Vitrine: as condecorações agrupadas (×2, ×3), da mais alta para a mais baixa.
export function Vitrine({ condecoracoes }: { condecoracoes: Condecoracao[] }) {
  if (condecoracoes.length === 0) {
    return <p className="text-sm text-zinc-400">Nenhuma condecoração ainda. Elas são dadas pelo admin por feitos no jogo (heroicos ou sombrios).</p>
  }
  const grupos = new Map<string, Condecoracao[]>()
  for (const c of condecoracoes) grupos.set(c.medalha, [...(grupos.get(c.medalha) ?? []), c])
  const lista = [...grupos.values()].sort((a, b) => forcaRaridade[b[0].raridade] - forcaRaridade[a[0].raridade])
  return (
    <ul className="grid gap-3 sm:grid-cols-2">
      {lista.map((g) => {
        const c = g[0]
        const e = estiloRaridade[c.raridade]
        return (
          <li key={c.medalha} className={`rounded-xl border-[1.5px] p-3 ${e.cartao}`}>
            <div className="flex items-start gap-3">
              <span className="text-3xl" aria-hidden="true">
                {c.icone}
              </span>
              <div className="min-w-0 flex-1">
                <p className={`font-semibold ${e.titulo}`}>
                  {c.nome} {g.length > 1 && <span className="text-amber-300">×{g.length}</span>}
                </p>
                <p className="text-xs text-zinc-400">
                  {nomeRaridade[c.raridade]}
                  {c.pontos > 0 && ` · +${c.pontos * g.length} pontos`}
                </p>
              </div>
            </div>
            <ul className="mt-2 space-y-1 text-xs text-zinc-300">
              {g.map((x) => (
                <li key={x.id}>
                  {x.motivo ? `“${x.motivo}”` : c.descricao} <span className="text-zinc-500">· {dataHora(x.quando)}</span>
                </li>
              ))}
            </ul>
          </li>
        )
      })}
    </ul>
  )
}

function Vidas({ jogador }: { jogador: JogadorRanking }) {
  const vidas = jogador.vidas ?? []
  if (vidas.length === 0) return <p className="text-sm text-zinc-400">Sem histórico de vidas ainda.</p>
  return (
    <ol className="space-y-1 text-sm">
      {vidas.map((v) => (
        <li key={v.numero} className="rounded-lg bg-zinc-800/50 px-3 py-1.5 text-zinc-300">
          {v.viva ? '❤️' : '🪦'} <strong>Vida {v.numero}</strong>: {v.horas}h{v.viva ? ' e contando' : v.cidade_morte ? `, morreu em ${v.cidade_morte}` : ', morreu'}
          {v.cidade_inicio && <span className="text-zinc-500"> · começou em {v.cidade_inicio}</span>}
        </li>
      ))}
    </ol>
  )
}

export default Fichas
