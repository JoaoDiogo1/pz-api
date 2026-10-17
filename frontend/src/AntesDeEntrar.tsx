import { useEffect, useMemo, useState } from 'react'
import { ErroAPI, buscarMundo } from './api'
import type { InfoMundo, RegraMundo } from './api'
import Cartao from './Cartao'
import { motivoIndisponivel } from './formatar'

// AntesDeEntrar mostra o que um amigo precisa conferir antes de abrir o jogo:
// versão, mapa, mods da Workshop (com link para se inscrever) e as regras do
// mundo. Os dados mudam pouco, então lê uma vez ao abrir o painel.
function AntesDeEntrar() {
  const [mundo, setMundo] = useState<InfoMundo | null>(null)
  const [aviso, setAviso] = useState('')

  useEffect(() => {
    buscarMundo()
      .then(setMundo)
      .catch((e) => setAviso(e instanceof ErroAPI && e.status === 503 ? motivoIndisponivel(e.message) : 'Não foi possível ler as informações do mundo.'))
  }, [])

  return (
    <Cartao titulo="Antes de entrar">
      {aviso && <p className="mt-3 text-sm text-zinc-400">{aviso}</p>}
      {!aviso && !mundo && <p className="mt-3 text-sm text-zinc-400">Consultando...</p>}
      {mundo && <Conteudo mundo={mundo} />}
    </Cartao>
  )
}

function Conteudo({ mundo }: { mundo: InfoMundo }) {
  const temZombieBuddy = mundo.workshop.some((i) => i.mods.includes('ZombieBuddy')) || mundo.mods_soltos.includes('ZombieBuddy')
  return (
    <div className="mt-3 space-y-5">
      <dl className="grid gap-3 sm:grid-cols-3">
        <Dado rotulo="Versão do jogo" valor={mundo.versao ? `${mundo.versao} (pública, sem beta)` : 'pública, sem beta'} />
        <Dado rotulo="Mapa" valor={mundo.mapa.join(' · ') || '—'} />
        <Dado rotulo="Mods" valor={`${mundo.workshop.length} da Workshop`} />
      </dl>

      {temZombieBuddy && (
        <p className="rounded-lg border border-amber-700/60 bg-amber-950/40 p-3 text-sm text-amber-200">
          Este mundo usa o <strong>ZombieBuddy</strong>: além de se inscrever no item da Workshop, siga as instruções de instalação dele no seu jogo, senão a
          conexão é recusada.
        </p>
      )}

      <ListaMods mundo={mundo} />
      {mundo.regras.length > 0 && <Regras regras={mundo.regras} />}
      {mundo.todas.length > 0 && <TodasAsOpcoes mundo={mundo} />}
    </div>
  )
}

function Dado({ rotulo, valor }: { rotulo: string; valor: string }) {
  return (
    <div className="rounded-lg bg-zinc-800/80 p-3">
      <dt className="text-xs text-zinc-400">{rotulo}</dt>
      <dd className="mt-1 text-sm font-semibold">{valor}</dd>
    </div>
  )
}

function ListaMods({ mundo }: { mundo: InfoMundo }) {
  if (mundo.workshop.length === 0 && mundo.mods_soltos.length === 0) return null
  return (
    <details className="group rounded-lg bg-zinc-800/50 p-3">
      <summary className="cursor-pointer text-sm font-medium text-zinc-200">
        Mods para se inscrever na Workshop ({mundo.workshop.length})
      </summary>
      <p className="mt-2 text-xs text-zinc-500">Cada link abre a página do mod na Steam. Inscreva-se em todos antes de entrar.</p>
      <ul className="mt-2 grid gap-1 sm:grid-cols-2">
        {mundo.workshop.map((item) => (
          <li key={item.id} className="truncate text-sm">
            <a href={item.link} target="_blank" rel="noreferrer" className="text-violet-300 underline-offset-2 hover:underline">
              {item.nome || `Item ${item.id}`}
            </a>
          </li>
        ))}
      </ul>
      {/* Só faz sentido quando a pasta da Workshop foi lida (algum item com mods achados). */}
      {mundo.mods_soltos.length > 0 && mundo.workshop.some((i) => i.mods.length > 0) && (
        <p className="mt-3 text-xs text-zinc-500">
          Ativos sem item da Workshop encontrado no servidor: {mundo.mods_soltos.join(', ')}
        </p>
      )}
    </details>
  )
}

function Regras({ regras }: { regras: RegraMundo[] }) {
  const grupos = useMemo(() => {
    const mapa = new Map<string, RegraMundo[]>()
    for (const r of regras) mapa.set(r.grupo, [...(mapa.get(r.grupo) ?? []), r])
    return [...mapa.entries()]
  }, [regras])
  return (
    <div className="grid gap-4 md:grid-cols-3">
      {grupos.map(([grupo, lista]) => (
        <div key={grupo}>
          <h3 className="mb-2 text-xs font-semibold tracking-wide text-zinc-400 uppercase">{grupo}</h3>
          <dl className="space-y-1.5">
            {lista.map((r) => (
              <div key={r.rotulo} className="flex items-baseline justify-between gap-3 text-sm" title={r.descricao}>
                <dt className="text-zinc-400">{r.rotulo}</dt>
                <dd className="text-right font-medium">{r.texto}</dd>
              </div>
            ))}
          </dl>
        </div>
      ))}
    </div>
  )
}

function TodasAsOpcoes({ mundo }: { mundo: InfoMundo }) {
  const [filtro, setFiltro] = useState('')
  const termo = filtro.trim().toLowerCase()
  const lista = termo
    ? mundo.todas.filter((o) => `${o.chave} ${o.texto} ${o.descricao ?? ''}`.toLowerCase().includes(termo))
    : mundo.todas
  return (
    <details className="rounded-lg bg-zinc-800/50 p-3">
      <summary className="cursor-pointer text-sm font-medium text-zinc-200">Todas as configurações do mundo ({mundo.todas.length})</summary>
      <input
        type="search"
        value={filtro}
        onChange={(e) => setFiltro(e.target.value)}
        placeholder="Filtrar (ex.: loot, zombie, carro)"
        aria-label="Filtrar configurações"
        className="mt-3 w-full rounded-lg border border-zinc-700 bg-zinc-950/60 px-3 py-2 text-sm"
      />
      <ul className="mt-3 max-h-96 space-y-2 overflow-y-auto pr-1">
        {lista.slice(0, 300).map((o) => (
          <li key={o.chave} className="text-sm">
            <div className="flex items-baseline justify-between gap-3">
              <code className="truncate text-xs text-zinc-400">{o.chave}</code>
              <span className="shrink-0 text-right font-medium">{o.texto || '—'}</span>
            </div>
            {o.descricao && <p className="text-xs text-zinc-500">{o.descricao}</p>}
          </li>
        ))}
      </ul>
      {lista.length > 300 && <p className="mt-2 text-xs text-zinc-500">Mostrando 300 de {lista.length}. Use o filtro para achar o resto.</p>}
    </details>
  )
}

export default AntesDeEntrar
