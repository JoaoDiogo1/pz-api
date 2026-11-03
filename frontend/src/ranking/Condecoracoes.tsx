import { useState } from 'react'
import type { ItemCatalogo, Ranking } from '../api'
import Cartao from '../Cartao'
import NomeJogador from '../NomeJogador'
import { useRanking } from './contexto'
import { Abas, Carregando, CartaoCondecoracao } from './pecas'

// quemTem: para cada condecoração, os jogadores que têm e quantas vezes.
function quemTem(ranking: Ranking): Map<string, { nome: string; vezes: number }[]> {
  const m = new Map<string, { nome: string; vezes: number }[]>()
  for (const j of ranking.jogadores) {
    const contagem = new Map<string, number>()
    for (const c of j.condecoracoes ?? []) contagem.set(c.medalha, (contagem.get(c.medalha) ?? 0) + 1)
    for (const [medalha, vezes] of contagem) m.set(medalha, [...(m.get(medalha) ?? []), { nome: j.nome, vezes }])
  }
  return m
}

// Condecorações: o catálogo de heroicas e sombrias e quem tem cada uma.
function Condecoracoes() {
  const { dados, aviso } = useRanking()
  const [lado, setLado] = useState<'heroico' | 'sombrio'>('heroico')
  if (!dados) {
    return (
      <Cartao titulo="🎖️ Condecorações">
        <Carregando aviso={aviso} />
      </Cartao>
    )
  }
  const donos = quemTem(dados)
  const itens = (dados.catalogo ?? []).filter((i) => i.grupo === lado)
  return (
    <Cartao titulo="🎖️ Condecorações">
      <p className="mt-1 text-sm text-zinc-400">
        Dadas pelo admin por feitos que o jogo não registra. Heroicas para quem ajuda o grupo; sombrias para quem é perigoso, se arrisca ou apronta. Podem ser ganhas mais de uma vez.
      </p>
      <div className="mt-3">
        <Abas
          atual={lado}
          aoEscolher={setLado}
          abas={[
            { id: 'heroico', nome: '🛡️ Heroicas' },
            { id: 'sombrio', nome: '💀 Sombrias' },
          ]}
        />
      </div>
      <ul className="mt-3 grid auto-rows-fr gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {itens.map((item: ItemCatalogo) => {
          const lista = donos.get(item.id) ?? []
          return (
            <li key={item.id} className="h-full">
              <CartaoCondecoracao item={item}>
                <div className="mt-2 border-t border-white/10 pt-2 text-xs">
                  {lista.length === 0 ? (
                    <span className="text-zinc-500">Ninguém ainda</span>
                  ) : (
                    <span className="flex flex-wrap gap-x-2 gap-y-1">
                      {lista.map((d) => (
                        <span key={d.nome}>
                          <NomeJogador nome={d.nome} />
                          {d.vezes > 1 && <span className="text-amber-300"> ×{d.vezes}</span>}
                        </span>
                      ))}
                    </span>
                  )}
                </div>
              </CartaoCondecoracao>
            </li>
          )
        })}
      </ul>
    </Cartao>
  )
}

export default Condecoracoes
