import type { Aparencia } from './api'
import { useRanking } from './ranking/contexto'

const tamanhos = { p: 'text-sm', m: 'text-base', g: 'text-2xl' }

// NomeVisual desenha um nome com a cor, o efeito, os emojis e o título dados.
export function NomeVisual({
  nome,
  aparencia,
  tamanho,
  titulo = false,
  className = '',
}: {
  nome: string
  aparencia?: Aparencia
  tamanho?: keyof typeof tamanhos
  titulo?: boolean
  className?: string
}) {
  const classes = [
    'font-semibold',
    tamanho ? tamanhos[tamanho] : '',
    aparencia?.cor ? `nome-cor-${aparencia.cor}` : '',
    aparencia?.efeito ? `nome-efeito-${aparencia.efeito}` : '',
  ]
    .filter(Boolean)
    .join(' ')
  const emojis = aparencia?.emojis ?? []
  return (
    <span className={`inline-flex min-w-0 flex-col ${className}`}>
      <span className="inline-flex min-w-0 items-center gap-1">
        <span className={classes}>{nome}</span>
        {emojis.length > 0 && (
          <span className="shrink-0" title="Condecorações">
            {emojis.join('')}
          </span>
        )}
      </span>
      {titulo && aparencia?.titulo && <span className="text-xs font-normal text-amber-300 italic">“{aparencia.titulo}”</span>}
    </span>
  )
}

// NomeJogador acha o visual do jogador no ranking (sem diferenciar maiúsculas).
function NomeJogador({ nome, tamanho, titulo, className }: { nome: string; tamanho?: keyof typeof tamanhos; titulo?: boolean; className?: string }) {
  const { aparencias } = useRanking()
  return <NomeVisual nome={nome} aparencia={aparencias.get(nome.toLowerCase())} tamanho={tamanho} titulo={titulo} className={className} />
}

export default NomeJogador
