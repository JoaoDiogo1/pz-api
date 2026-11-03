import type { ReactNode } from 'react'
import type { Conquista, ItemCatalogo, Trilha } from '../api'
import { barraProximo, corNivel, estiloRaridade, fundoNivel, nomeNivel, nomeRaridade, raridadePct, simboloNivel } from './estilos'

export function Numero({ rotulo, valor }: { rotulo: string; valor: ReactNode }) {
  return (
    <div className="rounded-lg bg-zinc-800/60 px-3 py-2">
      <dt className="text-xs text-zinc-500">{rotulo}</dt>
      <dd className="font-semibold">{valor}</dd>
    </div>
  )
}

export function Titulo({ children }: { children: ReactNode }) {
  return <h3 className="mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">{children}</h3>
}

// Abas: botões pequenos para trocar de assunto dentro de uma tela.
export function Abas<T extends string>({ abas, atual, aoEscolher }: { abas: { id: T; nome: string }[]; atual: T; aoEscolher: (id: T) => void }) {
  return (
    <div role="tablist" className="flex flex-wrap gap-1.5">
      {abas.map((a) => (
        <button
          key={a.id}
          role="tab"
          aria-selected={atual === a.id}
          onClick={() => aoEscolher(a.id)}
          className={`rounded-lg px-3 py-1.5 text-sm ${atual === a.id ? 'bg-violet-600 font-medium text-white' : 'bg-zinc-800 text-zinc-300 hover:bg-zinc-700'}`}
        >
          {a.nome}
        </button>
      ))}
    </div>
  )
}

export function MedalhaTrilha({ trilha: t }: { trilha: Trilha }) {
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
        {t.admin ? `🎖️ Dada pelo admin · ${t.valor} ${t.unidade} no jogo` : proxima === undefined ? `Máximo: ${t.valor} ${t.unidade}` : `${t.valor} / ${proxima} ${t.unidade} para ${nomeNivel[t.nivel]}`}
        {raridadePct(t.raridade) && ` · ${raridadePct(t.raridade)}`}
      </p>
    </li>
  )
}

export function MedalhaEspecial({ medalha: c }: { medalha: Conquista }) {
  const vezes = (c.vezes ?? 0) > 1 ? ` ×${c.vezes}` : ''
  return (
    <li title={c.descricao} className={`rounded-lg px-2 py-1.5 text-xs ${c.obtida ? 'bg-zinc-800 text-zinc-100' : 'bg-zinc-900/60 text-zinc-500 grayscale'}`}>
      <span aria-hidden="true">{c.icone}</span> {c.nome}
      {vezes && <strong className="text-amber-300">{vezes}</strong>}
      <span className="block text-[11px] text-zinc-500">
        {c.obtida ? (c.pontos ? `+${c.pontos * Math.max(1, c.vezes ?? 1)} pontos` : 'só pela glória') : c.descricao}
        {c.obtida && c.admin && ' · dada pelo admin'}
        {c.obtida && raridadePct(c.raridade) && ` · ${raridadePct(c.raridade)}`}
      </span>
    </li>
  )
}

// CartaoCondecoracao: uma condecoração heroica ou sombria do catálogo.
export function CartaoCondecoracao({ item, children, compacto = false }: { item: ItemCatalogo; children?: ReactNode; compacto?: boolean }) {
  const r = item.raridade ?? 'comum'
  const e = estiloRaridade[r]
  return (
    <div className={`relative flex h-full flex-col rounded-xl border-[1.5px] p-3 ${e.cartao}`}>
      {item.pontos > 0 && <span className={`absolute top-2.5 right-3 text-xs font-bold ${e.titulo}`}>+{item.pontos}</span>}
      <span className={compacto ? 'text-2xl' : 'text-3xl'} aria-hidden="true">
        {item.icone}
      </span>
      <p className={`mt-1 font-semibold ${e.titulo}`}>{item.nome}</p>
      {!compacto && <p className="mt-0.5 min-h-[2.5rem] text-xs leading-snug text-zinc-400">{item.descricao}</p>}
      <span className={`mt-1.5 inline-block self-start rounded-full px-2 py-0.5 text-[10px] font-bold tracking-wider uppercase ${e.etiqueta}`}>
        {nomeRaridade[r]}
        {item.motivo && !item.automatica && ' · motivo obrigatório'}
      </span>
      {!compacto && (
        <p className="mt-1.5 text-[11px] leading-snug text-zinc-400">{item.automatica ? `⚙️ Automática: ${item.automatica}` : '🎖️ Só o admin dá'}</p>
      )}
      {children && <div className="mt-auto">{children}</div>}
    </div>
  )
}

// Paginacao: "anteriores / próximos" para listas longas.
export function Paginacao({ pagina, total, aoMudar }: { pagina: number; total: number; aoMudar: (p: number) => void }) {
  if (total <= 1) return null
  const botao = 'rounded-lg bg-zinc-800 px-3 py-1.5 text-zinc-200 hover:bg-zinc-700 disabled:opacity-40'
  return (
    <div className="mt-3 flex items-center justify-between text-sm text-zinc-400">
      <span>
        Página {pagina + 1} de {total}
      </span>
      <span className="flex gap-2">
        <button className={botao} disabled={pagina === 0} onClick={() => aoMudar(pagina - 1)}>
          ◀ Anteriores
        </button>
        <button className={botao} disabled={pagina >= total - 1} onClick={() => aoMudar(pagina + 1)}>
          Próximos ▶
        </button>
      </span>
    </div>
  )
}

// Carregando: o que as telas do ranking mostram antes do primeiro dado.
export function Carregando({ aviso }: { aviso: string }) {
  return <p className="mt-3 text-sm text-zinc-400">{aviso || 'Consultando...'}</p>
}
